package main

import (
	"fmt"
	"math"
	"strconv"
)

// RuntimeError es un fallo que recien apareec al evaluar
type RuntimeError struct {
	Line int
	Msg  string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("[línea %d] %s", e.Line, e.Msg)
}

// Interpreter recorre el arbol y lo ejecuta. Guarda el entorno, asi que las
// variables duran lo que dura el Interpreter. globals es el entorno de más afuera
// (padre de padres)
//
// locals guarda, para cada uso de una variable local, a cuantos entornos
// de distancia esta su declaracion. Lo llena el resolver antes de
// ejecutar.
//
// deferred son las llamadas que dejo defer en la funcion que se esta
// ejecutando. Cada llamada que se hace de una funcion arranca con la
// lista vacia y la devuelve como estaba al terminar.
type Interpreter struct {
	globals     *Environment
	environment *Environment
	locals      map[Expr]int
	deferred    []func() error
}

func NewInterpreter() *Interpreter {
	globals := NewEnvironment(nil)
	return &Interpreter{globals: globals, environment: globals, locals: map[Expr]int{}}
}

// resolve es como el resolver le anota al interprete la distancia de una
// variable local.
func (i *Interpreter) resolve(expr Expr, depth int) {
	i.locals[expr] = depth
}

// lookUpVariable busca una variable donde dijo el resolver. Si es local, va
// directo a ese entorno. Si no, es global y se busca por nombre.
func (i *Interpreter) lookUpVariable(name Token, expr Expr) (any, error) {
	if distance, ok := i.locals[expr]; ok {
		return i.environment.GetAt(distance, name.Lexeme), nil
	}
	return i.globals.Get(name)
}

// Interpret ejecuta las instruccions una por una
func (i *Interpreter) Interpret(statements []Stmt) error {
	for _, statement := range statements {
		err := i.execute(statement)

		// si un return llego hasta aca, no habia ninguna funcion que lo
		// atajara, estaba escrito afuera de toda funcion. Con el resolver no
		// deberia pasar, porque lo rechaza antes de ejecutar
		if ret, ok := err.(*returnSignal); ok {
			return runtimeErrorf(ret.keyword, "return afuera de una función")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// returnSignal es como viaja un return desde donde se ejecuta hasta la llamada
// de la funcion. Cumple la interfaz error para poder usar el mismo camino que
// los errores: cada execute que lo recibe lo devuelve sin mirarlo, y asi sale
// de cualquier profundidad de while, if y bloques sin que haya que tocarlos.
//
// Tambien pasa por el defer de executeBlock, asi que el entorno se restaura
// igual que cuando hay un error.
type returnSignal struct {
	keyword Token
	value   any
}

func (r *returnSignal) Error() string {
	return "return afuera de una función"
}

func (i *Interpreter) execute(statement Stmt) error {
	switch node := statement.(type) {
	case *ExpressionStmt:
		_, err := i.evaluate(node.Expression)
		return err

	case *PrintStmt:
		value, err := i.evaluate(node.Expression)
		if err != nil {
			return err
		}
		fmt.Println(Stringify(value))
		return nil

	case *VarStmt:
		// sin inicializador, value se queda en nil, que es lo que vale una
		// variable declarada sin =
		var value any
		if node.Initializer != nil {
			var err error
			value, err = i.evaluate(node.Initializer)
			if err != nil {
				return err
			}
		}
		i.environment.Define(node.Name.Lexeme, value)
		return nil

	case *BlockStmt:
		return i.executeBlock(node.Statements, NewEnvironment(i.environment))

	case *IfStmt:
		condition, err := i.evaluate(node.Condition)
		if err != nil {
			return err
		}
		if isTruthy(condition) {
			return i.execute(node.Then)
		}
		if node.Else != nil {
			return i.execute(node.Else)
		}
		return nil

	case *WhileStmt:
		for {
			condition, err := i.evaluate(node.Condition)
			if err != nil {
				return err
			}
			if !isTruthy(condition) {
				return nil
			}
			if err := i.execute(node.Body); err != nil {
				return err
			}
		}

	case *FunctionStmt:
		// la funcion se queda con el entorno de este momento: es su closure
		function := &LoxFunction{declaration: node, closure: i.environment}
		i.environment.Define(node.Name.Lexeme, function)
		return nil

	case *ClassStmt:
		var superclass *LoxClass
		if node.Superclass != nil {
			value, err := i.evaluate(node.Superclass)
			if err != nil {
				return err
			}
			class, ok := value.(*LoxClass)
			if !ok {
				return runtimeErrorf(node.Superclass.Name, "la superclase tiene que ser una clase: %s", node.Superclass.Name.Lexeme)
			}
			superclass = class
		}

		// los metodos se quedan con un entorno donde super es la superclase
		closure := i.environment
		if superclass != nil {
			closure = NewEnvironment(i.environment)
			closure.Define("super", superclass)
		}

		methods := map[string]*LoxFunction{}
		for _, method := range node.Methods {
			methods[method.Name.Lexeme] = &LoxFunction{
				declaration:   method,
				closure:       closure,
				isInitializer: method.Name.Lexeme == "init",
			}
		}
		i.environment.Define(node.Name.Lexeme, &LoxClass{name: node.Name.Lexeme, superclass: superclass, methods: methods})
		return nil

	case *DeferStmt:
		callee, arguments, err := i.evaluateCall(node.Call)
		if err != nil {
			return err
		}
		i.deferred = append(i.deferred, func() error {
			_, err := i.invoke(node.Call.Paren, callee, arguments)
			return err
		})
		return nil

	case *ReturnStmt:
		var value any
		if node.Value != nil {
			var err error
			value, err = i.evaluate(node.Value)
			if err != nil {
				return err
			}
		}
		return &returnSignal{keyword: node.Keyword, value: value}
	}

	return fmt.Errorf("instrucción desconocida: %T", statement)
}

// runDeferred corre las llamadas que dejo defer, de la ultima a la primera, y
// devuelve con que termina la funcion. nil, un return o un error.
func (i *Interpreter) runDeferred(err error) error {
	for index := len(i.deferred) - 1; index >= 0; index-- {
		if deferredErr := i.deferred[index](); deferredErr != nil {
			err = deferredErr
		}
	}
	return err
}

// executeBlock corre las instrucciones dentro de environment y despues vuelve
// al entorno que habia. La vuelta va en un defer para que pase siempre,
// tambien si una instruccion falla.
func (i *Interpreter) executeBlock(statements []Stmt, environment *Environment) error {
	previous := i.environment
	i.environment = environment
	defer func() { i.environment = previous }()

	for _, statement := range statements {
		if err := i.execute(statement); err != nil {
			return err
		}
	}
	return nil
}

// evaluate calcula el valor de una expresion. El resultado es siempre uno de
// los cuatro tipos de Lox: float64, string, bool o nil.
func (i *Interpreter) evaluate(expr Expr) (any, error) {
	switch node := expr.(type) {
	case *LiteralExpr:
		return node.Value, nil

	case *GroupingExpr:
		return i.evaluate(node.Inner)

	case *VariableExpr:
		return i.lookUpVariable(node.Name, node)

	case *ThisExpr:
		return i.lookUpVariable(node.Keyword, node)

	case *SuperExpr:
		// super esta a la distancia que anoto el resolver, y this justo un
		// entorno mas abajo.
		distance := i.locals[node]
		superclass := i.environment.GetAt(distance, "super").(*LoxClass)
		instance := i.environment.GetAt(distance-1, "this").(*LoxInstance)
		method, ok := superclass.findMethod(node.Method.Lexeme)
		if !ok {
			return nil, runtimeErrorf(node.Method, "propiedad no definida: %s", node.Method.Lexeme)
		}
		return method.bind(instance), nil

	case *AssignExpr:
		value, err := i.evaluate(node.Value)
		if err != nil {
			return nil, err
		}
		// si es local va directo a su entorno, si no es global
		if distance, ok := i.locals[node]; ok {
			i.environment.AssignAt(distance, node.Name.Lexeme, value)
		} else if err := i.globals.Assign(node.Name, value); err != nil {
			return nil, err
		}
		return value, nil

	case *UnaryExpr:
		return i.unary(node)

	case *BinaryExpr:
		return i.binary(node)

	case *LogicalExpr:
		return i.logical(node)

	case *CallExpr:
		return i.call(node)

	case *GetExpr:
		object, err := i.evaluate(node.Object)
		if err != nil {
			return nil, err
		}
		instance, ok := object.(*LoxInstance)
		if !ok {
			return nil, runtimeErrorf(node.Name, "solo las instancias tienen propiedades: %s", describe(object))
		}
		return instance.Get(node.Name)

	case *SetExpr:
		return i.set(node)
	}

	return nil, fmt.Errorf("nodo desconocido: %T", expr)
}

// set evalua primero el objeto y chequea que sea una instancia, y recien
// despues evalua el valor. Asi "hola".x = f() falla antes de llamar a f.
func (i *Interpreter) set(node *SetExpr) (any, error) {
	object, err := i.evaluate(node.Object)
	if err != nil {
		return nil, err
	}

	instance, ok := object.(*LoxInstance)
	if !ok {
		return nil, runtimeErrorf(node.Name, "solo las instancias tienen campos: %s", describe(object))
	}

	value, err := i.evaluate(node.Value)
	if err != nil {
		return nil, err
	}

	instance.Set(node.Name, value)
	return value, nil
}

func (i *Interpreter) unary(node *UnaryExpr) (any, error) {
	right, err := i.evaluate(node.Right)
	if err != nil {
		return nil, err
	}
	return unaryOperation(node.Operator, right)
}

// unaryOperation aplica un operador unario a un valor ya evaluado.
func unaryOperation(operator Token, right any) (any, error) {
	switch operator.Type {
	case MINUS:
		number, ok := right.(float64)
		if !ok {
			return nil, runtimeErrorf(operator, "el operando de - tiene que ser un número: %s", describe(right))
		}
		return -number, nil

	case BANG:
		return !isTruthy(right), nil
	}

	return nil, fmt.Errorf("operador unario desconocido: %v", operator)
}

// call evalua lo que se va a llamar, despues los argumentos de izquierda a
// derecha, y recien ahi chequea que se pueda llamar y que la cantidad de
// argumentos coincida.
func (i *Interpreter) call(node *CallExpr) (any, error) {
	callee, arguments, err := i.evaluateCall(node)
	if err != nil {
		return nil, err
	}
	return i.invoke(node.Paren, callee, arguments)
}

// evaluateCall evalua lo que se llama y los argumentos, sin llamar.
func (i *Interpreter) evaluateCall(node *CallExpr) (any, []any, error) {
	callee, err := i.evaluate(node.Callee)
	if err != nil {
		return nil, nil, err
	}

	arguments := make([]any, 0, len(node.Arguments))
	for _, argument := range node.Arguments {
		value, err := i.evaluate(argument)
		if err != nil {
			return nil, nil, err
		}
		arguments = append(arguments, value)
	}
	return callee, arguments, nil
}

// invoke chequea que callee se pueda llamar con esos argumentos y lo llama.
func (i *Interpreter) invoke(paren Token, callee any, arguments []any) (any, error) {
	function, ok := callee.(Callable)
	if !ok {
		return nil, runtimeErrorf(paren, "solo se pueden llamar funciones y clases: %s", describe(callee))
	}

	if len(arguments) != function.Arity() {
		return nil, runtimeErrorf(paren, "%v espera %s y recibió %d",
			function, pluralArguments(function.Arity()), len(arguments))
	}

	return function.Call(i, arguments)
}

// pluralArguments escribe "1 argumento" o "N argumentos".
func pluralArguments(n int) string {
	if n == 1 {
		return "1 argumento"
	}
	return fmt.Sprintf("%d argumentos", n)
}

// logical evalua primero el lado izquierdo, y si con eso ya se sabe el
// resultado, lo devuelve sin evaluar el derecho: en un or alcanza con que el
// izquierdo sea verdadero, y en un and con que sea falso.
//
// Devuelve el operando tal cual y no un bool, asi "nil or 2" da 2 y
// "hola" or 2 da "hola". En un if da lo mismo, porque la condicion igual pasa
// por isTruthy.
func (i *Interpreter) logical(node *LogicalExpr) (any, error) {
	left, err := i.evaluate(node.Left)
	if err != nil {
		return nil, err
	}

	if node.Operator.Type == OR {
		if isTruthy(left) {
			return left, nil
		}
	} else {
		if !isTruthy(left) {
			return left, nil
		}
	}

	return i.evaluate(node.Right)
}

func (i *Interpreter) binary(node *BinaryExpr) (any, error) {
	left, err := i.evaluate(node.Left)
	if err != nil {
		return nil, err
	}

	right, err := i.evaluate(node.Right)
	if err != nil {
		return nil, err
	}

	return binaryOperation(node.Operator, left, right)
}

// binaryOperation aplica un operador binario a dos valores ya evaluados.
func binaryOperation(operator Token, left, right any) (any, error) {
	// estos tres aceptan mas de un tipo, asi que se resuelven aparte
	switch operator.Type {
	case EQUAL_EQUAL:
		return isEqual(left, right), nil

	case BANG_EQUAL:
		return !isEqual(left, right), nil

	case PLUS:
		if l, r, ok := numbers(left, right); ok {
			return l + r, nil
		}
		if l, ok := left.(string); ok {
			if r, ok := right.(string); ok {
				return l + r, nil
			}
		}
		return nil, operandsError(operator, left, right, "dos números o dos cadenas")
	}

	// del resto para abajo, todo es aritmetica o comparacion entre numeros
	l, r, ok := numbers(left, right)
	if !ok {
		return nil, operandsError(operator, left, right, "números")
	}

	switch operator.Type {
	case MINUS:
		return l - r, nil

	case STAR:
		return l * r, nil

	case SLASH:
		// Detalle: go lo devolvería como +inf sin problema, plox tiraría un error
		if r == 0 {
			return nil, runtimeErrorf(operator, "división por cero")
		}
		return l / r, nil

	case PERCENT:
		if r == 0 {
			return nil, runtimeErrorf(operator, "módulo por cero")
		}
		// el libro no dice nada del operador '%'.
		// Por eso, decidimos que el resto lleva el signo del dividendo, como en Go: -7 % 3 da -1
		return math.Mod(l, r), nil

	case GREATER:
		return l > r, nil

	case GREATER_EQUAL:
		return l >= r, nil

	case LESS:
		return l < r, nil

	case LESS_EQUAL:
		return l <= r, nil
	}

	return nil, fmt.Errorf("operador binario desconocido: %v", operator)
}

// Stringify escribe un valor como lo muestra Lox, que no es como lo muestra
// Go: nil en vez de <nil>, y los numeros enteros sin decimales ni notacion
// exponecnial (1000000 y no 1e+06).
func Stringify(value any) string {
	switch v := value.(type) {

	case nil:
		return "nil"

	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)

	case bool:
		return strconv.FormatBool(v)

	case string:
		return v
	}

	return fmt.Sprintf("%v", value)
}

// describe es Stringify para los mensajes de error
func describe(value any) string {
	if s, ok := value.(string); ok {
		return `"` + s + `"`
	}
	return Stringify(value)
}

// isTruthy decide que cuenta como verdadero en una condicion. Solo false y nil
// son falsos
func isTruthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	}
	return true
}

// isEqual compara sin convertir tipos
func isEqual(left, right any) bool {
	return left == right
}

// numbers devuelve los dos valores como float64, si los dos lo son.
func numbers(left, right any) (float64, float64, bool) {
	l, leftOk := left.(float64)
	r, rightOk := right.(float64)
	return l, r, leftOk && rightOk
}

func operandsError(operator Token, left, right any, expected string) *RuntimeError {
	return runtimeErrorf(operator, "los operandos de %s tienen que ser %s: %s %s %s",
		operator.Lexeme, expected, describe(left), operator.Lexeme, describe(right))
}

// runtimeErrorf arma un RuntimeError ubicado en la linea del operador que fallo.
func runtimeErrorf(operator Token, format string, args ...any) *RuntimeError {
	return &RuntimeError{Line: operator.Line, Msg: fmt.Sprintf(format, args...)}
}
