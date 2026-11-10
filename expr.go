package main

import (
	"fmt"
	"strings"
)

// Expr es un nodo del arbol sintactico. El metodo expr() no hace nada: esta
// para que la interfaz no la termine cumpliendo cualquier tipo que ande dando
// vueltas
type Expr interface {
	expr()
}

// BinaryExpr es un operador con una expresion de cada lado: 1 + 2, a == b.
type BinaryExpr struct {
	Left     Expr
	Operator Token
	Right    Expr
}

func (e *BinaryExpr) expr() {}

func (e *BinaryExpr) String() string {
	return fmt.Sprintf("(%v %s %v)", e.Left, e.Operator.Lexeme, e.Right)
}

// LogicalExpr es un and o un or. Tiene los mismos campos que BinaryExpr, pero
// va en un nodo aparte porque cortocircuita, y el lado derecho puede no llegar a evaluarse nunca.
type LogicalExpr struct {
	Left     Expr
	Operator Token
	Right    Expr
}

func (e *LogicalExpr) expr() {}

func (e *LogicalExpr) String() string {
	return fmt.Sprintf("(%v %s %v)", e.Left, e.Operator.Lexeme, e.Right)
}

// UnaryExpr es un operador que va adelante de una sola expresion: -1, !listo.
type UnaryExpr struct {
	Operator Token
	Right    Expr
}

func (e *UnaryExpr) expr() {}

func (e *UnaryExpr) String() string {
	return fmt.Sprintf("(%s%v)", e.Operator.Lexeme, e.Right)
}

// GroupingExpr es una expresion que venia entre parentesis.
type GroupingExpr struct {
	Inner Expr
}

func (e *GroupingExpr) expr() {}

func (e *GroupingExpr) String() string {
	return fmt.Sprintf("%v", e.Inner)
}

// LiteralExpr es un valor escrit tal cual en el codigo. Value puede ser
// float64, string, bool o nil.
type LiteralExpr struct {
	Value any
}

func (e *LiteralExpr) expr() {}

func (e *LiteralExpr) String() string {
	switch value := e.Value.(type) {
	case string:
		// las comillas distinguen la cadena "1" del numero 1
		return fmt.Sprintf("<%q>", value)
	case bool:
		if value {
			return "<TRUE>"
		}
		return "<FALSE>"
	case nil:
		return "<NIL>"
	case float64:
		return "<" + Stringify(value) + ">"
	default:
		// no deberia pasar: el scanner solo produce float64, string, bool o nil
		return fmt.Sprintf("<%T %v>", value, value)
	}
}

// VariableExpr es el uso de una variable dentro de una expresion
type VariableExpr struct {
	Name Token
}

func (e *VariableExpr) expr() {}

// String muestra el nombre pelado, sin <> para distinguirlo en el árbol
func (e *VariableExpr) String() string {
	return e.Name.Lexeme
}

// AssignExpr le da un valor nuevo a una variable que ya existe
type AssignExpr struct {
	Name  Token
	Value Expr
}

func (e *AssignExpr) expr() {}

func (e *AssignExpr) String() string {
	return fmt.Sprintf("(%s = %v)", e.Name.Lexeme, e.Value)
}

// CallExpr es una llamada: f(1, 2). Callee es lo que se llama, que casi
// siempre es una variable pero puede ser cualquier expresion: en f(1)(2) el
// callee de la segunda llamada es f(1) (que devuelve una función)
//
// Paren es el ) de cierre, que se guarda solo para ubicar los errores de la
// llamada en su linea.
type CallExpr struct {
	Callee    Expr
	Paren     Token
	Arguments []Expr
}

func (e *CallExpr) expr() {}

func (e *CallExpr) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "(call %v", e.Callee)
	for _, argument := range e.Arguments {
		fmt.Fprintf(&b, " %v", argument)
	}
	b.WriteString(")")
	return b.String()
}

// GetExpr lee una propiedad de un objeto, como punto.x. Object puede ser
// cualquier expresion, no solo una variable. En a.b.c el objeto de .c es a.b
type GetExpr struct {
	Object Expr
	Name   Token
}

func (e *GetExpr) expr() {}

func (e *GetExpr) String() string {
	return fmt.Sprintf("(get %v %s)", e.Object, e.Name.Lexeme)
}

// ThisExpr es la instancia sobre la que se llamo el metodo actual.
type ThisExpr struct {
	Keyword Token
}

func (e *ThisExpr) expr() {}

func (e *ThisExpr) String() string {
	return "this"
}

// SuperExpr es un metodo de la superclase, como super.mover.
type SuperExpr struct {
	Keyword Token
	Method  Token
}

func (e *SuperExpr) expr() {}

func (e *SuperExpr) String() string {
	return fmt.Sprintf("(super %s)", e.Method.Lexeme)
}

// SetExpr le asigna un valor a una propiedad, como punto.x = 1. Igual que
// AssignExpr, es una expresion y devuelve el valor asignado.
type SetExpr struct {
	Object Expr
	Name   Token
	Value  Expr
}

func (e *SetExpr) expr() {}

func (e *SetExpr) String() string {
	return fmt.Sprintf("(set %v %s %v)", e.Object, e.Name.Lexeme, e.Value)
}
