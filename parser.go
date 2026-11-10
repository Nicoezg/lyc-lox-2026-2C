package main

import "fmt"

// ParseError es una secuencia de tokens que no forma una expresion valida.
type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("[línea %d] %s", e.Line, e.Msg)
}

// Parser arma el arbol sintactico a partir de los tokens del scanner.
type Parser struct {
	tokens  []Token
	current int // posicion de lectura sobre tokens
}

// NewParser arma un Parser sobre la salida del scanner.
func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

// Parse devuelve las instrucciones del programa, en orden. Ante el primer
// error corta y lo devuelve, sin instrucciones.
func (p *Parser) Parse() ([]Stmt, error) {
	var statements []Stmt

	for len(p.tokens) > 0 && !p.isAtEnd() {
		statement, err := p.declaration()
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}

	return statements, nil
}

// Las declaraciones van aparte de las instrucciones comunes porque no pueden
// aparecer en cualquier lado.
func (p *Parser) declaration() (Stmt, error) {
	if p.match(CLASS) {
		return p.classDeclaration()
	}
	if p.match(FUN) {
		function, err := p.function("la función")
		if err != nil {
			return nil, err
		}
		return function, nil
	}
	if p.match(VAR) {
		return p.varDeclaration()
	}
	return p.statement()
}

// classDeclaration → "class" IDENTIFIER ( "<" IDENTIFIER )? "{" function* "}"
func (p *Parser) classDeclaration() (Stmt, error) {
	if !p.match(IDENTIFIER) {
		return nil, p.errorf("se esperaba el nombre de la clase, llegó %v", p.peek())
	}
	name := p.previous()

	var superclass *VariableExpr
	if p.match(LESS) {
		if !p.match(IDENTIFIER) {
			return nil, p.errorf("se esperaba el nombre de la superclase, llegó %v", p.peek())
		}
		superclass = &VariableExpr{Name: p.previous()}
	}

	if !p.match(LEFT_BRACE) {
		return nil, p.errorf("se esperaba `{` antes del cuerpo de la clase, llegó %v", p.peek())
	}

	var methods []*FunctionStmt
	for p.peek().Type != RIGHT_BRACE && !p.isAtEnd() {
		method, err := p.function("el método")
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}

	if !p.match(RIGHT_BRACE) {
		return nil, p.errorf("se esperaba `}` para cerrar la clase, llegó %v", p.peek())
	}

	return &ClassStmt{Name: name, Superclass: superclass, Methods: methods}, nil
}

// Es una declaracion y no un statement, igual que var. Una función no puede
// declararse como rama de un if sin llaves.
//
// La usan tanto las funciones como los metodos, que se escriben igual pero
// sin el fun adelante. kind es lo que se esta leyendo ("la función" o "el
// método"), y solo sirve para que los errores digan cual de los dos fallo.
func (p *Parser) function(kind string) (*FunctionStmt, error) {
	if !p.match(IDENTIFIER) {
		return nil, p.errorf("se esperaba el nombre de %s, llegó %v", kind, p.peek())
	}
	name := p.previous()

	if !p.match(LEFT_PAREN) {
		return nil, p.errorf("se esperaba `(` despues del nombre de %s, llegó %v", kind, p.peek())
	}

	var params []Token
	if p.peek().Type != RIGHT_PAREN {
		for {
			if !p.match(IDENTIFIER) {
				return nil, p.errorf("se esperaba el nombre de un parámetro, llegó %v", p.peek())
			}
			params = append(params, p.previous())

			if !p.match(COMMA) {
				break
			}
		}
	}

	if !p.match(RIGHT_PAREN) {
		return nil, p.errorf("se esperaba `)` despues de los parámetros, llegó %v", p.peek())
	}

	// el cuerpo es obligatoriamente un bloque.
	if !p.match(LEFT_BRACE) {
		return nil, p.errorf("se esperaba `{` antes del cuerpo de %s, llegó %v", kind, p.peek())
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}

	return &FunctionStmt{Name: name, Params: params, Body: body}, nil
}

func (p *Parser) varDeclaration() (Stmt, error) {
	if !p.match(IDENTIFIER) {
		return nil, p.errorf("se esperaba el nombre de la variable, llegó %v", p.peek())
	}
	name := p.previous()

	// la variable arranca valiendo nil
	var initializer Expr
	if p.match(EQUAL) {
		var err error
		initializer, err = p.expression()
		if err != nil {
			return nil, err
		}
	}

	if err := p.expectSemicolon("la declaración"); err != nil {
		return nil, err
	}
	return &VarStmt{Name: name, Initializer: initializer}, nil
}

// Una instruccion que no arranca con una palabra reservada conocida se
// intenta leer como expresion, por eso exprStmt va ultima.
func (p *Parser) statement() (Stmt, error) {
	if p.match(IF) {
		return p.ifStatement()
	}

	if p.match(WHILE) {
		return p.whileStatement()
	}

	if p.match(FOR) {
		return p.forStatement()
	}

	if p.match(RETURN) {
		return p.returnStatement()
	}

	if p.match(DEFER) {
		return p.deferStatement()
	}

	if p.match(LEFT_BRACE) {
		statements, err := p.block()
		if err != nil {
			return nil, err
		}
		return &BlockStmt{Statements: statements}, nil
	}

	if p.match(PRINT) {
		value, err := p.expression()
		if err != nil {
			return nil, err
		}
		if err := p.expectSemicolon("el valor a imprimir"); err != nil {
			return nil, err
		}
		return &PrintStmt{Expression: value}, nil
	}

	return p.expressionStatement()
}

// expressionStatement → expression ";"
//
// Va aparte de statement porque el for tambien la usa, para cuando su
// inicializacion es una expresion y no una declaracion.
func (p *Parser) expressionStatement() (Stmt, error) {
	expr, err := p.expression()
	if err != nil {
		return nil, err
	}
	if err := p.expectSemicolon("la expresión"); err != nil {
		return nil, err
	}
	return &ExpressionStmt{Expression: expr}, nil
}

// El else se engancha con el if mas cercano: en "if (a) if (b) x; else y;" es
// del if de adentro.
func (p *Parser) ifStatement() (Stmt, error) {
	condition, err := p.condition("if")
	if err != nil {
		return nil, err
	}

	thenBranch, err := p.statement()
	if err != nil {
		return nil, err
	}

	// un "else if" no es una construccion aparte, es un else cuya rama es
	// otro if
	var elseBranch Stmt
	if p.match(ELSE) {
		elseBranch, err = p.statement()
		if err != nil {
			return nil, err
		}
	}

	return &IfStmt{Condition: condition, Then: thenBranch, Else: elseBranch}, nil
}

// returnStatement → "return" expression? ";"
//
// El valor es opcional, y para saber si hay uno alcanza con mirar si lo que
// sigue es el ; que cierra la instruccion.
func (p *Parser) returnStatement() (Stmt, error) {
	keyword := p.previous()

	var value Expr
	if p.peek().Type != SEMICOLON {
		var err error
		value, err = p.expression()
		if err != nil {
			return nil, err
		}
	}

	if err := p.expectSemicolon("el valor a devolver"); err != nil {
		return nil, err
	}
	return &ReturnStmt{Keyword: keyword, Value: value}, nil
}

// deferStatement → "defer" call ";"
//
// Como en Go, lo que sigue al defer tiene que ser una llamada. Se parsea una
// expresion cualquiera y despues se revisa que haya quedado una.
func (p *Parser) deferStatement() (Stmt, error) {
	keyword := p.previous()

	expr, err := p.expression()
	if err != nil {
		return nil, err
	}
	call, ok := expr.(*CallExpr)
	if !ok {
		return nil, &ParseError{Line: keyword.Line, Msg: "defer tiene que ir seguido de una llamada"}
	}

	if err := p.expectSemicolon("la llamada diferida"); err != nil {
		return nil, err
	}
	return &DeferStmt{Keyword: keyword, Call: call}, nil
}

// Como en el if, el cuerpo es un statement, para repetir varias instrucciones
// se usa un bloque.
func (p *Parser) whileStatement() (Stmt, error) {
	condition, err := p.condition("while")
	if err != nil {
		return nil, err
	}

	body, err := p.statement()
	if err != nil {
		return nil, err
	}

	return &WhileStmt{Condition: condition, Body: body}, nil
}

// El for no tiene nodo propio: se arma con lo que ya existe. Esto:
//
//	for (var i = 0; i < 3; i = i + 1) print i;
//
// queda como:
//
//	{ var i = 0; while (i < 3) { print i; i = i + 1; } }
//
// asi que el interprete nunca se entera de que hubo un for. El bloque de
// afuera es el que hace que la i deje de existir al terminar el ciclo.
func (p *Parser) forStatement() (Stmt, error) {
	if !p.match(LEFT_PAREN) {
		return nil, p.errorf("se esperaba `(` despues de for, llegó %v", p.peek())
	}

	var initializer Stmt
	var err error
	switch {
	case p.match(SEMICOLON):
	case p.match(VAR):
		initializer, err = p.varDeclaration()
	default:
		initializer, err = p.expressionStatement()
	}
	if err != nil {
		return nil, err
	}

	var condition Expr
	if p.peek().Type != SEMICOLON {
		condition, err = p.expression()
		if err != nil {
			return nil, err
		}
	}
	if err := p.expectSemicolon("la condición del for"); err != nil {
		return nil, err
	}

	var increment Expr
	if p.peek().Type != RIGHT_PAREN {
		increment, err = p.expression()
		if err != nil {
			return nil, err
		}
	}
	if !p.match(RIGHT_PAREN) {
		return nil, p.errorf("se esperaba `)` despues de las cláusulas del for, llegó %v", p.peek())
	}

	body, err := p.statement()
	if err != nil {
		return nil, err
	}

	// de adentro hacia afuera
	if increment != nil {
		body = &BlockStmt{Statements: []Stmt{body, &ExpressionStmt{Expression: increment}}}
	}

	// sin condicion el ciclo es infinito
	if condition == nil {
		condition = &LiteralExpr{Value: true}
	}
	body = &WhileStmt{Condition: condition, Body: body}

	// la inicializacion corre una sola vez, antes del while
	if initializer != nil {
		body = &BlockStmt{Statements: []Stmt{initializer, body}}
	}

	return body, nil
}

// condition lee la condicion entre parentesis que va despues de un if o un
// while.
func (p *Parser) condition(keyword string) (Expr, error) {
	if !p.match(LEFT_PAREN) {
		return nil, p.errorf("se esperaba `(` despues de %s, llegó %v", keyword, p.peek())
	}
	condition, err := p.expression()
	if err != nil {
		return nil, err
	}
	if !p.match(RIGHT_PAREN) {
		return nil, p.errorf("se esperaba `)` despues de la condición, llegó %v", p.peek())
	}
	return condition, nil
}

// La llave de apertura ya la consumio quien llama. Adentro va declaration y no
// statement, porque en un bloque si se pueden declarar variables.
func (p *Parser) block() ([]Stmt, error) {
	var statements []Stmt

	// el isAtEnd evita quedarse esperando para siempre si nunca se cierra
	for p.peek().Type != RIGHT_BRACE && !p.isAtEnd() {
		statement, err := p.declaration()
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}

	if !p.match(RIGHT_BRACE) {
		return nil, p.errorf("se esperaba `}` para cerrar el bloque, llegó %v", p.peek())
	}
	return statements, nil
}

// expectSemicolon exige el ; que cierra toda instruccion.
func (p *Parser) expectSemicolon(after string) error {
	if !p.match(SEMICOLON) {
		return p.errorf("se esperaba `;` despues de %s, llegó %v", after, p.peek())
	}
	return nil
}

// cada regla llama a la de abajo,
// asi qu lo que se parsea mas tarde queda mas profundo en el arbol y termina
// evaluandose primero:
//
//	expression → assignment
//	assignment → ( call "." )? IDENTIFIER "=" assignment | logic_or
//	logic_or   → logic_and ( "or" logic_and )*
//	logic_and  → equality ( "and" equality )*
//	equality   → comparison ( ( "!=" | "==" ) comparison )*
//	comparison → term ( ( ">" | ">=" | "<" | "<=" ) term )*
//	term       → factor ( ( "-" | "+" ) factor )*
//	factor     → unary ( ( "/" | "*" | "%" ) unary )*
//	unary      → ( "!" | "-" ) unary | call
//	call       → primary ( "(" arguments? ")" | "." IDENTIFIER )*
//	arguments  → expression ( "," expression )*
//	primary    → NUMBER | STRING | "true" | "false" | "nil" | "(" expression ")"
//	           | IDENTIFIER | "this" | "super" "." IDENTIFIER
func (p *Parser) expression() (Expr, error) {
	return p.assignment()
}

// Assignment tiene un problema que las demas reglas no. Al leer la a todavia
// no se sabe si viene "a + 1" o "a = 1". En vez de mirar para adelante, se
// parsea el lado izquierdo como cualquier expresion y, si despues aparece un
// =, se revisa que lo que quedo sea una variable o una propiedad, que es lo
// unico a lo que se le puede asignar.
func (p *Parser) assignment() (Expr, error) {
	target, err := p.logicOr()
	if err != nil {
		return nil, err
	}

	if !p.match(EQUAL) {
		return target, nil
	}
	equals := p.previous()

	value, err := p.assignment()
	if err != nil {
		return nil, err
	}

	switch target := target.(type) {
	case *VariableExpr:
		return &AssignExpr{Name: target.Name, Value: value}, nil
	case *GetExpr:
		return &SetExpr{Object: target.Object, Name: target.Name, Value: value}, nil
	}

	return nil, &ParseError{Line: equals.Line, Msg: "objetivo de asignación inválido"}
}

// a or b and c queda a or (b and c).
func (p *Parser) logicOr() (Expr, error) {
	return p.logical(p.logicAnd, OR)
}

func (p *Parser) logicAnd() (Expr, error) {
	return p.logical(p.equality, AND)
}

// logical tiene la misma forma que binary, pero arma LogicalExpr en vez de
// BinaryExpr. El nodo distinto es lo que le avisa al interprete que tiene que
// cortocircuitar.
func (p *Parser) logical(operand func() (Expr, error), operator TokenType) (Expr, error) {
	expr, err := operand()
	if err != nil {
		return nil, err
	}

	for p.match(operator) {
		op := p.previous()

		right, err := operand()
		if err != nil {
			return nil, err
		}

		expr = &LogicalExpr{Left: expr, Operator: op, Right: right}
	}

	return expr, nil
}

func (p *Parser) equality() (Expr, error) {
	return p.binary(p.comparison, BANG_EQUAL, EQUAL_EQUAL)
}

func (p *Parser) comparison() (Expr, error) {
	return p.binary(p.term, GREATER, GREATER_EQUAL, LESS, LESS_EQUAL)
}

func (p *Parser) term() (Expr, error) {
	return p.binary(p.factor, MINUS, PLUS)
}

func (p *Parser) factor() (Expr, error) {
	return p.binary(p.unary, SLASH, STAR, PERCENT)
}

// binary es la forma que comparten los cuatro niveles de arriba: un operando,
// y despues cero o mas veces (operador, operando). Lo unico que cambia entre
// ellos es a que regla le piden los operandos y que operadores aceptan.
//
// El arbol se arma hacia la izquierda. Entonces 1-2-3 queda ((1-2)-3) y no (1-(2-3))
// -- porque cada vuelta del for mete lo acumulado como rama izquierda de un
// nodo nuevo.
func (p *Parser) binary(operand func() (Expr, error), operators ...TokenType) (Expr, error) {
	expr, err := operand()
	if err != nil {
		return nil, err
	}

	for p.match(operators...) {
		operator := p.previous()

		right, err := operand()
		if err != nil {
			return nil, err
		}

		expr = &BinaryExpr{Left: expr, Operator: operator, Right: right}
	}

	return expr, nil
}

// unary rompe el molde de los niveles binarios. No hay nada a la izquierda
// que consumir, el simbolo abre la expresion.
func (p *Parser) unary() (Expr, error) {
	if p.match(BANG, MINUS) {
		operator := p.previous()

		right, err := p.unary()
		if err != nil {
			return nil, err
		}

		return &UnaryExpr{Operator: operator, Right: right}, nil
	}

	return p.call()
}

// call lee lo que se va a llamar y despues todos los parentesis y puntos que
// le sigan, en el orden en que vengan. f(1)(2) se resuelve a
// llamada(llamada(f, 1), 2), y a.b(1).c a get(llamada(get(a, b), 1), c).
func (p *Parser) call() (Expr, error) {
	expr, err := p.primary()
	if err != nil {
		return nil, err
	}

	for {
		switch {
		case p.match(LEFT_PAREN):
			expr, err = p.finishCall(expr)
			if err != nil {
				return nil, err
			}

		case p.match(DOT):
			if !p.match(IDENTIFIER) {
				return nil, p.errorf("se esperaba el nombre de una propiedad despues de `.`, llegó %v", p.peek())
			}
			expr = &GetExpr{Object: expr, Name: p.previous()}

		default:
			return expr, nil
		}
	}
}

// finishCall lee los argumentos de una llamada, ya consumido el ( de apertura.
func (p *Parser) finishCall(callee Expr) (Expr, error) {
	var arguments []Expr
	if p.peek().Type != RIGHT_PAREN {
		for {
			argument, err := p.expression()
			if err != nil {
				return nil, err
			}
			arguments = append(arguments, argument)

			if !p.match(COMMA) {
				break
			}
		}
	}

	if !p.match(RIGHT_PAREN) {
		return nil, p.errorf("se esperaba `)` despues de los argumentos, llegó %v", p.peek())
	}

	return &CallExpr{Callee: callee, Paren: p.previous(), Arguments: arguments}, nil
}

// primary son las hojas del arbol, ya no se descompone en nada más
func (p *Parser) primary() (Expr, error) {
	switch {
	case p.match(FALSE):
		return &LiteralExpr{Value: false}, nil

	case p.match(TRUE):
		return &LiteralExpr{Value: true}, nil

	case p.match(NIL):
		return &LiteralExpr{Value: nil}, nil

	case p.match(NUMBER, STRING):
		// el scanner ya dejo el valor resuelto en el token
		return &LiteralExpr{Value: p.previous().Literal}, nil

	case p.match(THIS):
		return &ThisExpr{Keyword: p.previous()}, nil

	case p.match(SUPER):
		keyword := p.previous()
		if !p.match(DOT) {
			return nil, p.errorf("se esperaba `.` despues de super, llegó %v", p.peek())
		}
		if !p.match(IDENTIFIER) {
			return nil, p.errorf("se esperaba el nombre de un método de la superclase, llegó %v", p.peek())
		}
		return &SuperExpr{Keyword: keyword, Method: p.previous()}, nil

	case p.match(IDENTIFIER):
		// aca no se chequea que la variable exista. Eso recien se sabe al
		// ejecutar, cuando se busque en el entorno
		return &VariableExpr{Name: p.previous()}, nil

	case p.match(LEFT_PAREN):
		inner, err := p.expression()
		if err != nil {
			return nil, err
		}

		if !p.match(RIGHT_PAREN) {
			return nil, p.errorf("se esperaba `)` despues de la expresión, llegó %v", p.peek())
		}

		return &GroupingExpr{Inner: inner}, nil
	}

	// ninguna regla reconocio el token: no hay expresion que armar
	return nil, p.errorf("se esperaba una expresión, llegó %v", p.peek())
}

// errorf arma un ParseError ubicado en el token donde nos trabamos.
func (p *Parser) errorf(format string, args ...any) *ParseError {
	return &ParseError{Line: p.peek().Line, Msg: fmt.Sprintf(format, args...)}
}

// isAtEnd indica si ya no quedan tokens utiles.
func (p *Parser) isAtEnd() bool {
	return p.peek().Type == EOF
}

// peek mira el token que viene y deja el cursor donde estaba.
func (p *Parser) peek() Token {
	return p.tokens[p.current]
}

// previous es el ultimo token que entrego advance.
func (p *Parser) previous() Token {
	return p.tokens[p.current-1]
}

// advance entrega el token actual y pasa al siguiente, salvo que ya estemos
// en el EOF.
func (p *Parser) advance() Token {
	token := p.peek()
	if !p.isAtEnd() {
		p.current++
	}

	return token
}

// match compara el token que viene contra los tipos esperados y lo consume si
// alguno coincide
func (p *Parser) match(types ...TokenType) bool {
	for _, tokenType := range types {
		if p.peek().Type == tokenType {
			p.advance()
			return true
		}
	}

	return false
}
