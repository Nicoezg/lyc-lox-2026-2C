package main

import (
	"fmt"
	"strings"
)

type opcode byte

const (
	opConst opcode = iota
	opDefineGlobal
	opGetGlobal
	opSetGlobal
	opGetLocal
	opSetLocal
	opPop
	opPrint
	opJump
	opJumpIfFalse
	opJumpIfFalseOrPop
	opJumpIfTrueOrPop
	opCall
	opReturn
	opNeg
	opNot
	opAdd
	opSub
	opMul
	opDiv
	opMod
	opEq
	opNe
	opGt
	opGe
	opLt
	opLe
)

// operandKind dice que significa el operando de una instruccion, para
// mostrarlo en el listado de --bytecode.
type operandKind int

const (
	noOperand operandKind = iota
	constantOperand
	nameOperand
	numberOperand
	jumpOperand
)

// instructions tiene, para cada opcode, el nombre con el que aparece en el
// listado y que clase de operando lleva.
var instructions = [...]struct {
	name    string
	operand operandKind
}{
	opConst:            {"CONST", constantOperand},
	opDefineGlobal:     {"DEFINE_GLOBAL", nameOperand},
	opGetGlobal:        {"GET_GLOBAL", nameOperand},
	opSetGlobal:        {"SET_GLOBAL", nameOperand},
	opGetLocal:         {"GET_LOCAL", numberOperand},
	opSetLocal:         {"SET_LOCAL", numberOperand},
	opPop:              {"POP", noOperand},
	opPrint:            {"PRINT", noOperand},
	opJump:             {"JUMP", jumpOperand},
	opJumpIfFalse:      {"JUMP_IF_FALSE", jumpOperand},
	opJumpIfFalseOrPop: {"JUMP_IF_FALSE_OR_POP", jumpOperand},
	opJumpIfTrueOrPop:  {"JUMP_IF_TRUE_OR_POP", jumpOperand},
	opCall:             {"CALL", numberOperand},
	opReturn:           {"RETURN", noOperand},
	opNeg:              {"NEG", noOperand},
	opNot:              {"NOT", noOperand},
	opAdd:              {"ADD", noOperand},
	opSub:              {"SUB", noOperand},
	opMul:              {"MUL", noOperand},
	opDiv:              {"DIV", noOperand},
	opMod:              {"MOD", noOperand},
	opEq:               {"EQ", noOperand},
	opNe:               {"NE", noOperand},
	opGt:               {"GT", noOperand},
	opGe:               {"GE", noOperand},
	opLt:               {"LT", noOperand},
	opLe:               {"LE", noOperand},
}

// operators es el operador del arbol que hace cada instruccion de operador.
var operators = [...]Token{
	opNeg: {Type: MINUS, Lexeme: "-"},
	opNot: {Type: BANG, Lexeme: "!"},
	opAdd: {Type: PLUS, Lexeme: "+"},
	opSub: {Type: MINUS, Lexeme: "-"},
	opMul: {Type: STAR, Lexeme: "*"},
	opDiv: {Type: SLASH, Lexeme: "/"},
	opMod: {Type: PERCENT, Lexeme: "%"},
	opEq:  {Type: EQUAL_EQUAL, Lexeme: "=="},
	opNe:  {Type: BANG_EQUAL, Lexeme: "!="},
	opGt:  {Type: GREATER, Lexeme: ">"},
	opGe:  {Type: GREATER_EQUAL, Lexeme: ">="},
	opLt:  {Type: LESS, Lexeme: "<"},
	opLe:  {Type: LESS_EQUAL, Lexeme: "<="},
}

type Bytecode struct {
	code      []byte
	lines     []int
	constants []any
}

func (b *Bytecode) write(line int, bytes ...byte) {
	for _, value := range bytes {
		b.code = append(b.code, value)
		b.lines = append(b.lines, line)
	}
}

func (b *Bytecode) operand(offset int) int {
	return int(b.code[offset])<<8 | int(b.code[offset+1])
}

func (b *Bytecode) String() string {
	var out strings.Builder
	for offset := 0; offset < len(b.code); {
		instruction := instructions[b.code[offset]]
		fmt.Fprintf(&out, "%04d %s", offset, instruction.name)
		offset++

		if instruction.operand != noOperand {
			operand := b.operand(offset)
			offset += 2
			switch instruction.operand {
			case constantOperand:
				fmt.Fprintf(&out, " %s", describe(b.constants[operand]))
			case nameOperand:
				fmt.Fprintf(&out, " %s", b.constants[operand])
			case numberOperand:
				fmt.Fprintf(&out, " %d", operand)
			case jumpOperand:
				fmt.Fprintf(&out, " -> %04d", operand)
			}
		}
		out.WriteString("\n")
	}

	for _, constant := range b.constants {
		if function, ok := constant.(*bytecodeFunction); ok {
			fmt.Fprintf(&out, "\n%v\n%v", function, function.bytecode)
		}
	}
	return out.String()
}

type bytecodeFunction struct {
	name     string
	arity    int
	bytecode *Bytecode
}

func (f *bytecodeFunction) String() string {
	return fmt.Sprintf("<fn %s>", f.name)
}
