package main

import (
	"fmt"
	"strings"
)

// Stmt es una instruccion. Algo que se ejecuta por lo que hace, no por el
// valor que da.
type Stmt interface {
	stmt()
}

// ExpressionStmt es una expresion usada como instruccion
type ExpressionStmt struct {
	Expression Expr
}

func (s *ExpressionStmt) stmt() {}

func (s *ExpressionStmt) String() string {
	return fmt.Sprintf("%v", s.Expression)
}

// PrintStmt evalua una expresion y muestra el resultado
type PrintStmt struct {
	Expression Expr
}

func (s *PrintStmt) stmt() {}

func (s *PrintStmt) String() string {
	return fmt.Sprintf("(print %v)", s.Expression)
}

// VarStmt declara una variable
type VarStmt struct {
	Name        Token
	Initializer Expr
}

func (s *VarStmt) stmt() {}

func (s *VarStmt) String() string {
	if s.Initializer == nil {
		return fmt.Sprintf("(var %s)", s.Name.Lexeme)
	}
	return fmt.Sprintf("(var %s %v)", s.Name.Lexeme, s.Initializer)
}

// BlockStmt es una lista de instrucciones entre llaves, con su propio scope.
// Lo que se declara adentro deja de existir al cerrar la llave.
type BlockStmt struct {
	Statements []Stmt
}

func (s *BlockStmt) stmt() {}

func (s *BlockStmt) String() string {
	var b strings.Builder
	b.WriteString("(block")
	for _, statement := range s.Statements {
		fmt.Fprintf(&b, " %v", statement)
	}
	b.WriteString(")")
	return b.String()
}

// IfStmt ejecuta Then si la condicion es verdadera, y Else si no. Else es nil
// cuando el if no tiene else.
type IfStmt struct {
	Condition Expr
	Then      Stmt
	Else      Stmt
}

func (s *IfStmt) stmt() {}

func (s *IfStmt) String() string {
	if s.Else == nil {
		return fmt.Sprintf("(if %v %v)", s.Condition, s.Then)
	}
	return fmt.Sprintf("(if %v %v %v)", s.Condition, s.Then, s.Else)
}

// WhileStmt repite Body mientras Condition sea verdadera. La condicion se
// vuelve a evaluar antes de cada vuelta, asi que si arranca falsa, Body no se
// ejecuta ni una vez.
type WhileStmt struct {
	Condition Expr
	Body      Stmt
}

func (s *WhileStmt) stmt() {}

func (s *WhileStmt) String() string {
	return fmt.Sprintf("(while %v %v)", s.Condition, s.Body)
}

// FunctionStmt declara una funcion: fun sumar(a, b) { ... }
// Body es la lista suelta de instrucciones del cuerpo, sin el BlockStmt, la
// llamada arma su propio entorno y ejecuta el cuerpo adentro.
type FunctionStmt struct {
	Name   Token
	Params []Token
	Body   []Stmt
}

func (s *FunctionStmt) stmt() {}

func (s *FunctionStmt) String() string {
	params := make([]string, 0, len(s.Params))
	for _, param := range s.Params {
		params = append(params, param.Lexeme)
	}
	body := &BlockStmt{Statements: s.Body}
	return fmt.Sprintf("(fun %s (%s) %v)", s.Name.Lexeme, strings.Join(params, " "), body)
}

// ClassStmt declara una clase, como class Punto { mover(x) { ... } }
// Superclass es la clase de la que hereda, en class B < A, o nil si no
// hereda de ninguna.
type ClassStmt struct {
	Name       Token
	Superclass *VariableExpr
	Methods    []*FunctionStmt
}

func (s *ClassStmt) stmt() {}

func (s *ClassStmt) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "(class %s", s.Name.Lexeme)
	if s.Superclass != nil {
		fmt.Fprintf(&b, " < %v", s.Superclass)
	}
	for _, method := range s.Methods {
		fmt.Fprintf(&b, " %v", method)
	}
	b.WriteString(")")
	return b.String()
}

// DeferStmt deja una llamada para cuando termine la funcion, como el defer de
// Go: defer cerrar(archivo);
type DeferStmt struct {
	Keyword Token
	Call    *CallExpr
}

func (s *DeferStmt) stmt() {}

func (s *DeferStmt) String() string {
	return fmt.Sprintf("(defer %v)", s.Call)
}

// ReturnStmt corta la funcion y devuelve Value. Value es nil en un return
// sin valor, y entonces la funcion devuelve nil.
//
// Keyword es el token return, que se guarda solo para ubicar el error cuando
// aparece afuera de una funcion.
type ReturnStmt struct {
	Keyword Token
	Value   Expr
}

func (s *ReturnStmt) stmt() {}

func (s *ReturnStmt) String() string {
	if s.Value == nil {
		return "(return)"
	}
	return fmt.Sprintf("(return %v)", s.Value)
}
