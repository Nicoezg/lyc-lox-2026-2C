package main

import "fmt"

// uantas llamadas puede haber abiertas a la vez
const maxFrames = 100000

type VirtualMachine struct {
	stack   []any
	frames  []*callFrame
	globals map[string]any
}

// llamada en curso. que bytecode esta corriendo, por donde va
// y donde empiezan sus slots en la pila. En base esta la funcion que se llamo,
// y despues sus argumentos y sus locales
type callFrame struct {
	bytecode *Bytecode
	ip       int
	base     int
}

func NewVirtualMachine() *VirtualMachine {
	return &VirtualMachine{globals: map[string]any{}}
}

func (m *VirtualMachine) Run(bytecode *Bytecode) error {
	m.frames = append(m.frames, &callFrame{bytecode: bytecode})
	err := m.run()
	m.stack = m.stack[:0]
	m.frames = m.frames[:0]
	return err
}

func (m *VirtualMachine) run() error {
	frame := m.frames[len(m.frames)-1]
	for {
		b := frame.bytecode
		if frame.ip >= len(b.code) {
			return nil
		}
		op := opcode(b.code[frame.ip])
		line := b.lines[frame.ip]
		frame.ip++

		var operand int
		if instructions[op].operand != noOperand {
			operand = b.operand(frame.ip)
			frame.ip += 2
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
			m.push(m.stack[frame.base+operand])

		case opSetLocal:
			m.stack[frame.base+operand] = m.peek()

		case opPop:
			m.pop()

		case opPrint:
			fmt.Println(Stringify(m.pop()))

		case opJump:
			frame.ip = operand

		case opJumpIfFalse:
			if !isTruthy(m.pop()) {
				frame.ip = operand
			}

		case opJumpIfFalseOrPop:
			if isTruthy(m.peek()) {
				m.pop()
			} else {
				frame.ip = operand
			}

		case opJumpIfTrueOrPop:
			if isTruthy(m.peek()) {
				frame.ip = operand
			} else {
				m.pop()
			}

		case opCall:
			base := len(m.stack) - 1 - operand
			function, ok := m.stack[base].(*bytecodeFunction)
			if !ok {
				return &RuntimeError{Line: line, Msg: "solo se pueden llamar funciones y clases: " + describe(m.stack[base])}
			}
			if operand != function.arity {
				return &RuntimeError{Line: line, Msg: fmt.Sprintf("%v espera %s y recibió %d",
					function, pluralArguments(function.arity), operand)}
			}
			if len(m.frames) == maxFrames {
				return &RuntimeError{Line: line, Msg: "demasiadas llamadas anidadas"}
			}
			frame = &callFrame{bytecode: function.bytecode, base: base}
			m.frames = append(m.frames, frame)

		case opReturn:
			result := m.pop()
			m.stack = m.stack[:frame.base]
			m.frames = m.frames[:len(m.frames)-1]
			frame = m.frames[len(m.frames)-1]
			m.push(result)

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
