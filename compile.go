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
//
// enclosing es el compiler de la funcion (o el programa) donde esta declarada
//
// upvalues son las variables de funciones de afuera que usa esta funcion. La
// posicion de cada una es su indice en GET_UPVALUE y SET_UPVALUE.
type compiler struct {
	enclosing *compiler
	bytecode  *Bytecode
	line      int
	err       error
	locals    []local
	depth     int
	upvalues  []upvalueRef
	// en init, salir sin valor devuelve la instancia en vez de nil
	initializer bool
}

type local struct {
	name     string
	depth    int
	captured bool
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
		c.define(node.Name.Lexeme)

	case *FunctionStmt:
		c.line = node.Name.Line
		if c.depth == 0 {
			c.closure(node)
			c.define(node.Name.Lexeme)
			break
		}
		// se anota antes de compilar el cuerpo, asi la funcion se
		// puede llamar a si misma
		c.define(node.Name.Lexeme)
		c.closure(node)

	case *ReturnStmt:
		if node.Value == nil {
			c.line = node.Keyword.Line
			c.emitEmptyReturn()
			break
		}
		c.expression(node.Value)
		c.line = node.Keyword.Line
		c.emit(opReturn)

	case *DeferStmt:
		c.expression(node.Call.Callee)
		for _, argument := range node.Call.Arguments {
			c.expression(argument)
		}
		c.line = node.Call.Paren.Line
		c.emitOperand(opDefer, len(node.Call.Arguments))

	case *BlockStmt:
		c.depth++
		for _, inner := range node.Statements {
			c.statement(inner)
		}
		c.endScope()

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

	case *ClassStmt:
		c.line = node.Name.Line
		c.emitOperand(opClass, c.constant(node.Name.Lexeme))
		c.define(node.Name.Lexeme)
		if node.Superclass != nil {
			// la superclase queda como una local super en un scope propio,
			// asi cada metodo la captura y super no depende de quien herede
			c.expression(node.Superclass)
			c.depth++
			c.define("super")
			c.variable(node.Name.Lexeme, opGetLocal, opGetUpvalue, opGetGlobal)
			c.line = node.Superclass.Name.Line
			c.emitOperand(opInherit, c.constant(node.Superclass.Name.Lexeme))
		}
		if len(node.Methods) > 0 {
			// METHOD agrega cada metodo a la clase que esta arriba de la pila
			c.variable(node.Name.Lexeme, opGetLocal, opGetUpvalue, opGetGlobal)
			for _, method := range node.Methods {
				c.line = method.Name.Line
				c.emitOperand(opClosure, c.constant(c.function(method, "this")))
				c.emitOperand(opMethod, c.constant(method.Name.Lexeme))
			}
			c.emit(opPop)
		}
		if node.Superclass != nil {
			c.endScope()
		}

	default:
		c.fail("instrucción desconocida: %T", statement)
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
		c.variable(node.Name.Lexeme, opGetLocal, opGetUpvalue, opGetGlobal)

	case *AssignExpr:
		c.expression(node.Value)
		c.line = node.Name.Line
		c.variable(node.Name.Lexeme, opSetLocal, opSetUpvalue, opSetGlobal)

	case *CallExpr:
		c.expression(node.Callee)
		for _, argument := range node.Arguments {
			c.expression(argument)
		}
		c.line = node.Paren.Line
		c.emitOperand(opCall, len(node.Arguments))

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

	case *GetExpr:
		c.expression(node.Object)
		c.line = node.Name.Line
		c.emitOperand(opGetProperty, c.constant(node.Name.Lexeme))

	case *ThisExpr:
		c.line = node.Keyword.Line
		c.variable("this", opGetLocal, opGetUpvalue, opGetGlobal)

	case *SuperExpr:
		c.line = node.Keyword.Line
		c.variable("this", opGetLocal, opGetUpvalue, opGetGlobal)
		c.variable("super", opGetLocal, opGetUpvalue, opGetGlobal)
		c.line = node.Method.Line
		c.emitOperand(opGetSuper, c.constant(node.Method.Lexeme))

	case *SetExpr:
		c.expression(node.Object)
		c.expression(node.Value)
		c.line = node.Name.Line
		c.emitOperand(opSetProperty, c.constant(node.Name.Lexeme))

	default:
		c.fail("expresión desconocida: %T", expr)
	}
}

// deja como variable el valor que esta arriba de todo en la pila
func (c *compiler) define(name string) {
	if c.depth > 0 {
		c.locals = append(c.locals, local{name: name, depth: c.depth})
	} else {
		c.emitOperand(opDefineGlobal, c.constant(name))
	}
}

func (c *compiler) variable(name string, local, upvalue, global opcode) {
	if slot, ok := c.slot(name); ok {
		c.emitOperand(local, slot)
		return
	}
	if index, ok := c.upvalue(name); ok {
		c.emitOperand(upvalue, index)
		return
	}
	c.emitOperand(global, c.constant(name))
}

// busca la variable en las funciones de afuera
func (c *compiler) upvalue(name string) (int, bool) {
	if c.enclosing == nil {
		return 0, false
	}
	if slot, ok := c.enclosing.slot(name); ok {
		c.enclosing.locals[slot].captured = true
		return c.addUpvalue(upvalueRef{index: slot, isLocal: true}), true
	}
	if index, ok := c.enclosing.upvalue(name); ok {
		return c.addUpvalue(upvalueRef{index: index}), true
	}
	return 0, false
}

func (c *compiler) addUpvalue(ref upvalueRef) int {
	for i, existing := range c.upvalues {
		if existing == ref {
			return i
		}
	}
	c.upvalues = append(c.upvalues, ref)
	return len(c.upvalues) - 1
}

// closure deja en la pila la funcion junto con las variables que captura
func (c *compiler) closure(node *FunctionStmt) {
	c.emitOperand(opClosure, c.constant(c.function(node, "")))
}

// function compila el cuerpo aparte. receiver es el nombre del slot 0. En un
// metodo es "this", asi this se lee como cualquier local. En una funcion no
// tiene nombre y no se puede usar.
func (c *compiler) function(node *FunctionStmt, receiver string) *bytecodeFunction {
	inner := &compiler{
		enclosing:   c,
		bytecode:    &Bytecode{},
		line:        node.Name.Line,
		depth:       1,
		initializer: receiver == "this" && node.Name.Lexeme == "init",
	}
	inner.locals = append(inner.locals, local{name: receiver, depth: 1})
	for _, param := range node.Params {
		inner.locals = append(inner.locals, local{name: param.Lexeme, depth: 1})
	}
	for _, statement := range node.Body {
		inner.statement(statement)
	}
	inner.emitEmptyReturn()

	if c.err == nil {
		c.err = inner.err
	}
	return &bytecodeFunction{
		name:     node.Name.Lexeme,
		arity:    len(node.Params),
		bytecode: inner.bytecode,
		upvalues: inner.upvalues,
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

// endScope cierra el bloque abierto y saca sus locales de la pila. Las que
// capturo alguna closure se cierran en vez de sacarse.
func (c *compiler) endScope() {
	c.depth--
	for len(c.locals) > 0 && c.locals[len(c.locals)-1].depth > c.depth {
		if c.locals[len(c.locals)-1].captured {
			c.emit(opCloseUpvalue)
		} else {
			c.emit(opPop)
		}
		c.locals = c.locals[:len(c.locals)-1]
	}
}

// emitEmptyReturn es un return sin valor, o el final del cuerpo. Devuelve nil,
// salvo en init que devuelve this.
func (c *compiler) emitEmptyReturn() {
	if c.initializer {
		c.emitOperand(opGetLocal, 0)
	} else {
		c.emitConstant(nil)
	}
	c.emit(opReturn)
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
