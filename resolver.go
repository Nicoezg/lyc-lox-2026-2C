package main

import "fmt"

// ResolveError es un error que el resolver encuentra antes de ejecutar. El
// programa esta bien escrito, pero usa las variables de una forma que no tiene
// sentido, como leer una variable en su propia inicializacion.
type ResolveError struct {
	Line int
	Msg  string
}

func (e *ResolveError) Error() string {
	return fmt.Sprintf("[línea %d] %s", e.Line, e.Msg)
}

// functionType dice si el resolver esta recorriendo el cuerpo de una funcion,
// para saber si un return es valido.
type functionType int

const (
	noFunction functionType = iota
	inFunction
	inMethod
	inInitializer
)

// classType dice si el resolver esta adentro de una clase, para saber si un
// this es valido, y si esa clase hereda de otra, para saber si un super lo es.
type classType int

const (
	noClass classType = iota
	inClass
	inSubclass
)

// Resolver recorre el arbol una sola vez, antes de ejecutar, y decide para
// cada uso de una variable local a que declaracion se refiere. No ejecuta
// nada, no evalua expresiones, no entra dos veces a un while, no llama
// funciones. Solo mira como esta escrito el codigo.
//
// Lo que decide se lo anota al Interpreter como una distancia: cuantos
// entornos hay que subir desde donde se usa la variable hasta donde esta
// declarada.
//
// scopes es una pila con un mapa por cada scope local abierto. El valor
// dice si la variable ya esta lista para usarse: false mientras se esta
// resolviendo su inicializacion, true despues. Las variables globales
// no se anotan. Con la pila vacía una variable queno esté se asume
// global y se busca por nombre al ejecutar.
type Resolver struct {
	interpreter     *Interpreter
	scopes          []map[string]bool
	currentFunction functionType
	currentClass    classType
}

func NewResolver(interpreter *Interpreter) *Resolver {
	return &Resolver{interpreter: interpreter}
}

// Resolve resuelve un programa entero. Ante el primer error corta y lo
// devuelve.
func (r *Resolver) Resolve(statements []Stmt) error {
	return r.resolveStatements(statements)
}

func (r *Resolver) resolveStatements(statements []Stmt) error {
	for _, statement := range statements {
		if err := r.resolveStatement(statement); err != nil {
			return err
		}
	}
	return nil
}

func (r *Resolver) resolveStatement(statement Stmt) error {
	switch node := statement.(type) {
	case *BlockStmt:
		r.beginScope()
		defer r.endScope()
		return r.resolveStatements(node.Statements)

	case *VarStmt:
		// se declara antes de resolver la inicializacion y se define despues:
		// en el medio, la variable existe pero no se puede leer.
		if err := r.declare(node.Name); err != nil {
			return err
		}
		if node.Initializer != nil {
			if err := r.resolveExpression(node.Initializer); err != nil {
				return err
			}
		}
		r.define(node.Name)
		return nil

	case *FunctionStmt:
		if err := r.declare(node.Name); err != nil {
			return err
		}
		r.define(node.Name)
		return r.resolveFunction(node, inFunction)

	case *ClassStmt:
		// una clase es una variable mas, con la clase como valor
		if err := r.declare(node.Name); err != nil {
			return err
		}
		r.define(node.Name)

		enclosingClass := r.currentClass
		r.currentClass = inClass
		defer func() { r.currentClass = enclosingClass }()

		if node.Superclass != nil {
			if node.Superclass.Name.Lexeme == node.Name.Lexeme {
				return &ResolveError{Line: node.Superclass.Name.Line, Msg: "una clase no puede heredar de si misma"}
			}
			r.currentClass = inSubclass
			if err := r.resolveExpression(node.Superclass); err != nil {
				return err
			}

			// super vive en un scope propio, padre del de this
			r.beginScope()
			defer r.endScope()
			r.scopes[len(r.scopes)-1]["super"] = true
		}

		r.beginScope()
		defer r.endScope()
		r.scopes[len(r.scopes)-1]["this"] = true

		for _, method := range node.Methods {
			kind := inMethod
			if method.Name.Lexeme == "init" {
				kind = inInitializer
			}
			if err := r.resolveFunction(method, kind); err != nil {
				return err
			}
		}
		return nil

	case *ExpressionStmt:
		return r.resolveExpression(node.Expression)

	case *PrintStmt:
		return r.resolveExpression(node.Expression)

	case *IfStmt:
		// pasa por las dos ramas
		if err := r.resolveExpression(node.Condition); err != nil {
			return err
		}
		if err := r.resolveStatement(node.Then); err != nil {
			return err
		}
		if node.Else != nil {
			return r.resolveStatement(node.Else)
		}
		return nil

	case *WhileStmt:
		if err := r.resolveExpression(node.Condition); err != nil {
			return err
		}
		return r.resolveStatement(node.Body)

	case *ReturnStmt:
		if r.currentFunction == noFunction {
			return &ResolveError{Line: node.Keyword.Line, Msg: "return afuera de una función"}
		}
		if node.Value != nil && r.currentFunction == inInitializer {
			return &ResolveError{Line: node.Keyword.Line, Msg: "init no puede devolver un valor"}
		}
		if node.Value != nil {
			return r.resolveExpression(node.Value)
		}
		return nil

	case *DeferStmt:
		if r.currentFunction == noFunction {
			return &ResolveError{Line: node.Keyword.Line, Msg: "defer afuera de una función"}
		}
		return r.resolveExpression(node.Call)
	}

	return fmt.Errorf("instrucción desconocida: %T", statement)
}

// abre un scope para los parametros y resuelve el cuerpo
// adentro de ese mismo scope. kind dice si es una funcion o un metodo.
func (r *Resolver) resolveFunction(function *FunctionStmt, kind functionType) error {
	enclosing := r.currentFunction
	r.currentFunction = kind
	defer func() { r.currentFunction = enclosing }()

	r.beginScope()
	defer r.endScope()

	for _, param := range function.Params {
		if err := r.declare(param); err != nil {
			return err
		}
		r.define(param)
	}
	return r.resolveStatements(function.Body)
}

func (r *Resolver) resolveExpression(expr Expr) error {
	switch node := expr.(type) {
	case *VariableExpr:
		if len(r.scopes) > 0 {
			if ready, declared := r.scopes[len(r.scopes)-1][node.Name.Lexeme]; declared && !ready {
				return &ResolveError{
					Line: node.Name.Line,
					Msg:  fmt.Sprintf("no se puede leer la variable local %s en su propia inicialización", node.Name.Lexeme),
				}
			}
		}
		r.resolveLocal(node, node.Name)
		return nil

	case *ThisExpr:
		if r.currentClass == noClass {
			return &ResolveError{Line: node.Keyword.Line, Msg: "this afuera de una clase"}
		}
		r.resolveLocal(node, node.Keyword)
		return nil

	case *SuperExpr:
		switch r.currentClass {
		case noClass:
			return &ResolveError{Line: node.Keyword.Line, Msg: "super afuera de una clase"}
		case inClass:
			return &ResolveError{Line: node.Keyword.Line, Msg: "super en una clase que no hereda de ninguna"}
		}
		r.resolveLocal(node, node.Keyword)
		return nil

	case *AssignExpr:
		if err := r.resolveExpression(node.Value); err != nil {
			return err
		}
		r.resolveLocal(node, node.Name)
		return nil

	case *BinaryExpr:
		if err := r.resolveExpression(node.Left); err != nil {
			return err
		}
		return r.resolveExpression(node.Right)

	case *LogicalExpr:
		// sin cortocircuito
		if err := r.resolveExpression(node.Left); err != nil {
			return err
		}
		return r.resolveExpression(node.Right)

	case *CallExpr:
		if err := r.resolveExpression(node.Callee); err != nil {
			return err
		}
		for _, argument := range node.Arguments {
			if err := r.resolveExpression(argument); err != nil {
				return err
			}
		}
		return nil

	// el nombre de la propiedad no se resuelve, porque las propiedades se
	// buscan en la instancia al ejecutar y no en los scopes
	case *GetExpr:
		return r.resolveExpression(node.Object)

	case *SetExpr:
		if err := r.resolveExpression(node.Value); err != nil {
			return err
		}
		return r.resolveExpression(node.Object)

	case *UnaryExpr:
		return r.resolveExpression(node.Right)

	case *GroupingExpr:
		return r.resolveExpression(node.Inner)

	case *LiteralExpr:
		return nil
	}

	return fmt.Errorf("nodo desconocido: %T", expr)
}

// resolveLocal busca la variable desde el scope mas cercano hacia afuera, y le
// anota al interprete a cuantos scopes de distancia la encontro. Si no la
// encuentra en ningun scope local no anota nada (es global)
func (r *Resolver) resolveLocal(expr Expr, name Token) {
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if _, ok := r.scopes[i][name.Lexeme]; ok {
			r.interpreter.resolve(expr, len(r.scopes)-1-i)
			return
		}
	}
}

func (r *Resolver) beginScope() {
	r.scopes = append(r.scopes, map[string]bool{})
}

func (r *Resolver) endScope() {
	r.scopes = r.scopes[:len(r.scopes)-1]
}

// declare anota la variable en el scope actual, todavia sin estar lista para
// usarse. Redeclarar en un mismo scope local es error.
func (r *Resolver) declare(name Token) error {
	if len(r.scopes) == 0 {
		return nil
	}
	scope := r.scopes[len(r.scopes)-1]
	if _, exists := scope[name.Lexeme]; exists {
		return &ResolveError{
			Line: name.Line,
			Msg:  fmt.Sprintf("ya existe una variable %s en este scope", name.Lexeme),
		}
	}
	scope[name.Lexeme] = false
	return nil
}

// define marca la variable como lista para usarse.
func (r *Resolver) define(name Token) {
	if len(r.scopes) == 0 {
		return
	}
	r.scopes[len(r.scopes)-1][name.Lexeme] = true
}
