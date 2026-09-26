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
	if p.match(VAR) {
		return p.varDeclaration()
	}
	return p.statement()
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

	expr, err := p.expression()
	if err != nil {
		return nil, err
	}
	if err := p.expectSemicolon("la expresión"); err != nil {
		return nil, err
	}
	return &ExpressionStmt{Expression: expr}, nil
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
//	assignment → IDENTIFIER "=" assignment | equality
//	equality   → comparison ( ( "!=" | "==" ) comparison )*
//	comparison → term ( ( ">" | ">=" | "<" | "<=" ) term )*
//	term       → factor ( ( "-" | "+" ) factor )*
//	factor     → unary ( ( "/" | "*" | "%" ) unary )*
//	unary      → ( "!" | "-" ) unary | primary
//	primary    → NUMBER | STRING | "true" | "false" | "nil" | "(" expression ")"
//	           | IDENTIFIER
func (p *Parser) expression() (Expr, error) {
	return p.assignment()
}

// Assignment tiene un problema que las demas reglas no. Al leer la a todavia
// no se sabe si viene "a + 1" o "a = 1". En vez de mirar para adelante, se
// parsea el lado izquierdo como cualquier expresion y, si despues aparece un
// =, se revisa que lo que quedo sea una variable, que es lo unico a lo que se
// le puede asignar.
func (p *Parser) assignment() (Expr, error) {
	target, err := p.equality()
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

	variable, ok := target.(*VariableExpr)
	if !ok {
		return nil, &ParseError{Line: equals.Line, Msg: "objetivo de asignación inválido"}
	}

	return &AssignExpr{Name: variable.Name, Value: value}, nil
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

	return p.primary()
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
