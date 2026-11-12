package main

import "fmt"

type VirtualMachine struct {
	stack   []any
	globals map[string]any
}

func NewVirtualMachine() *VirtualMachine {
	return &VirtualMachine{globals: map[string]any{}}
}

func (m *VirtualMachine) Run(bytecode *Bytecode) error {
	err := m.run(bytecode)
	m.stack = m.stack[:0]
	return err
}

func (m *VirtualMachine) run(b *Bytecode) error {
	for ip := 0; ip < len(b.code); {
		op := opcode(b.code[ip])
		line := b.lines[ip]
		ip++

		var operand int
		if instructions[op].operand != noOperand {
			operand = b.operand(ip)
			ip += 2
		}

		switch op {
		case opConst:
			m.push(b.constants[operand])

		case opDefineGlobal:
			m.globals[b.constants[operand].(string)] = m.pop()

		case opGetGlobal:
			name := b.constants[operand].(string)
			value, ok := m.globals[name]
			if !ok {
				return undefinedVariable(line, name)
			}
			m.push(value)

		case opSetGlobal:
			name := b.constants[operand].(string)
			if _, ok := m.globals[name]; !ok {
				return undefinedVariable(line, name)
			}
			m.globals[name] = m.peek()

		case opGetLocal:
			m.push(m.stack[operand])

		case opSetLocal:
			m.stack[operand] = m.peek()

		case opPop:
			m.pop()

		case opPrint:
			fmt.Println(Stringify(m.pop()))

		case opJump:
			ip = operand

		case opJumpIfFalse:
			if !isTruthy(m.pop()) {
				ip = operand
			}

		case opJumpIfFalseOrPop:
			if isTruthy(m.peek()) {
				m.pop()
			} else {
				ip = operand
			}

		case opJumpIfTrueOrPop:
			if isTruthy(m.peek()) {
				ip = operand
			} else {
				m.pop()
			}

		case opNeg, opNot:
			operator := operators[op]
			operator.Line = line
			result, err := unaryOperation(operator, m.pop())
			if err != nil {
				return err
			}
			m.push(result)

		case opAdd, opSub, opMul, opDiv, opMod, opEq, opNe, opGt, opGe, opLt, opLe:
			operator := operators[op]
			operator.Line = line
			right := m.pop()
			left := m.pop()
			result, err := binaryOperation(operator, left, right)
			if err != nil {
				return err
			}
			m.push(result)

		default:
			return fmt.Errorf("instrucción desconocida: %d", op)
		}
	}
	return nil
}

func (m *VirtualMachine) push(value any) {
	m.stack = append(m.stack, value)
}

func (m *VirtualMachine) pop() any {
	value := m.stack[len(m.stack)-1]
	m.stack = m.stack[:len(m.stack)-1]
	return value
}

func (m *VirtualMachine) peek() any {
	return m.stack[len(m.stack)-1]
}

func undefinedVariable(line int, name string) *RuntimeError {
	return &RuntimeError{Line: line, Msg: "variable no definida: " + name}
}
