package main

import (
	"fmt"
	"math"
)

type CompileError struct {
	Line int
	Msg  string
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("[línea %d] %s", e.Line, e.Msg)
}

const notYetCompiled = "la VM todavía no soporta"

var binaryOpcodes = func() map[TokenType]opcode {
	opcodes := map[TokenType]opcode{}
	for op := opAdd; op <= opLe; op++ {
		opcodes[operators[op].Type] = op
	}
	return opcodes
}()

// compiler recorre el arbol, igual que el Interpreter, pero en vez de
// ejecutar cada nodo escribe las instrucciones que lo ejecutan. Recorre cada
// nodo una sola vez.
//
// line es la linea del ultimo nodo con token que se visito. Cada instruccion
// se escribe con esa linea.
//
// err es el primer error. No corta el recorrido, se compila todo igual y al
// final se devuelve el primero.
type compiler struct {
	bytecode *Bytecode
	line     int
	err      error
}

// Compile pasa un programa ya resuelto a bytecode.
func Compile(statements []Stmt) (*Bytecode, error) {
	c := &compiler{bytecode: &Bytecode{}}
	for _, statement := range statements {
		c.statement(statement)
	}
	return c.bytecode, c.err
}

func (c *compiler) statement(statement Stmt) {
	switch node := statement.(type) {
	case *ExpressionStmt:
		c.expression(node.Expression)
		c.emit(opPop)

	case *PrintStmt:
		c.expression(node.Expression)
		c.emit(opPrint)

	case *VarStmt:
		if node.Initializer != nil {
			c.expression(node.Initializer)
		} else {
			c.emitConstant(nil)
		}
		c.line = node.Name.Line
		c.emitOperand(opDefineGlobal, c.constant(node.Name.Lexeme))

	default:
		c.fail("%s %T", notYetCompiled, statement)
	}
}

func (c *compiler) expression(expr Expr) {
	switch node := expr.(type) {
	case *LiteralExpr:
		c.emitConstant(node.Value)

	case *GroupingExpr:
		c.expression(node.Inner)

	case *UnaryExpr:
		c.expression(node.Right)
		c.line = node.Operator.Line
		if node.Operator.Type == MINUS {
			c.emit(opNeg)
		} else {
			c.emit(opNot)
		}

	case *BinaryExpr:
		c.expression(node.Left)
		c.expression(node.Right)
		c.line = node.Operator.Line
		c.emit(binaryOpcodes[node.Operator.Type])

	case *VariableExpr:
		c.line = node.Name.Line
		c.emitOperand(opGetGlobal, c.constant(node.Name.Lexeme))

	case *AssignExpr:
		c.expression(node.Value)
		c.line = node.Name.Line
		c.emitOperand(opSetGlobal, c.constant(node.Name.Lexeme))

	default:
		c.fail("%s %T", notYetCompiled, expr)
	}
}

func (c *compiler) emit(op opcode) {
	c.bytecode.write(c.line, byte(op))
}

func (c *compiler) emitOperand(op opcode, operand int) {
	if operand > math.MaxUint16 {
		c.fail("el programa es demasiado grande: un operando no entra en dos bytes")
		return
	}
	c.bytecode.write(c.line, byte(op), byte(operand>>8), byte(operand))
}

func (c *compiler) emitConstant(value any) {
	c.emitOperand(opConst, c.constant(value))
}

func (c *compiler) constant(value any) int {
	c.bytecode.constants = append(c.bytecode.constants, value)
	return len(c.bytecode.constants) - 1
}

func (c *compiler) fail(format string, args ...any) {
	if c.err == nil {
		c.err = &CompileError{Line: c.line, Msg: fmt.Sprintf(format, args...)}
	}
}
