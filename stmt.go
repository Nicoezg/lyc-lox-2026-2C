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
