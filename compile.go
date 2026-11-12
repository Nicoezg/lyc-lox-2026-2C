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
//
// locals son las variables locales visibles, en el orden en que se declararon.
// La posicion de cada una en la lista es su slot en la pila de la VM. depth
// es la cantidad de bloques abiertos. depth 0 una variable es global.
type compiler struct {
	bytecode *Bytecode
	line     int
	err      error
	locals   []local
	depth    int
}

type local struct {
	name  string
	depth int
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
		if c.depth > 0 {
			c.locals = append(c.locals, local{name: node.Name.Lexeme, depth: c.depth})
		} else {
			c.emitOperand(opDefineGlobal, c.constant(node.Name.Lexeme))
		}

	case *BlockStmt:
		c.depth++
		for _, inner := range node.Statements {
			c.statement(inner)
		}
		c.depth--
		for len(c.locals) > 0 && c.locals[len(c.locals)-1].depth > c.depth {
			c.locals = c.locals[:len(c.locals)-1]
			c.emit(opPop)
		}

	case *IfStmt:
		c.expression(node.Condition)
		skipThen := c.emitJump(opJumpIfFalse)
		c.statement(node.Then)
		if node.Else == nil {
			c.patchJump(skipThen)
			break
		}
		skipElse := c.emitJump(opJump)
		c.patchJump(skipThen)
		c.statement(node.Else)
		c.patchJump(skipElse)

	case *WhileStmt:
		start := len(c.bytecode.code)
		c.expression(node.Condition)
		exit := c.emitJump(opJumpIfFalse)
		c.statement(node.Body)
		c.emitOperand(opJump, start)
		c.patchJump(exit)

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
		if slot, ok := c.slot(node.Name.Lexeme); ok {
			c.emitOperand(opGetLocal, slot)
		} else {
			c.emitOperand(opGetGlobal, c.constant(node.Name.Lexeme))
		}

	case *AssignExpr:
		c.expression(node.Value)
		c.line = node.Name.Line
		if slot, ok := c.slot(node.Name.Lexeme); ok {
			c.emitOperand(opSetLocal, slot)
		} else {
			c.emitOperand(opSetGlobal, c.constant(node.Name.Lexeme))
		}

	case *LogicalExpr:
		c.expression(node.Left)
		c.line = node.Operator.Line
		op := opJumpIfTrueOrPop
		if node.Operator.Type == AND {
			op = opJumpIfFalseOrPop
		}
		end := c.emitJump(op)
		c.expression(node.Right)
		c.patchJump(end)

	default:
		c.fail("%s %T", notYetCompiled, expr)
	}
}

// slot busca la local mas cercana con ese nombre. Si no hay ninguna, la
// variable es global.
func (c *compiler) slot(name string) (int, bool) {
	for i := len(c.locals) - 1; i >= 0; i-- {
		if c.locals[i].name == name {
			return i, true
		}
	}
	return 0, false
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

// emitJump escribe un salto hacia adelante, todavia sin destino, y devuelve
// donde esta su operando.
func (c *compiler) emitJump(op opcode) int {
	c.emitOperand(op, 0)
	return len(c.bytecode.code) - 2
}

// patchJump hace que el salto en at vaya a la proxima instruccion que se
// escriba.
func (c *compiler) patchJump(at int) {
	target := len(c.bytecode.code)
	if target > math.MaxUint16 {
		c.fail("el programa es demasiado grande: un salto no entra en dos bytes")
		return
	}
	c.bytecode.code[at] = byte(target >> 8)
	c.bytecode.code[at+1] = byte(target)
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
