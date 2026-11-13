package main

import (
	"fmt"
	"maps"
	"slices"
)

// uantas llamadas puede haber abiertas a la vez
const maxFrames = 100000

// openUpvalues son los upvalues que todavia apuntan a la pila, ordenados por
// slot. Dos closures que capturan la misma variable comparten el upvalue.
type VirtualMachine struct {
	stack        []any
	frames       []*callFrame
	globals      map[string]any
	openUpvalues []*upvalue
}

// llamada en curso. que bytecode esta corriendo, por donde va
// y donde empiezan sus slots en la pila. En base esta la funcion que se llamo,
// y despues sus argumentos y sus locales. upvalues son los de la closure que
// se llamo.
type callFrame struct {
	bytecode *Bytecode
	upvalues []*upvalue
	ip       int
	base     int
}

func NewVirtualMachine() *VirtualMachine {
	return &VirtualMachine{globals: map[string]any{}}
}

func (m *VirtualMachine) Run(bytecode *Bytecode) error {
	m.frames = append(m.frames, &callFrame{bytecode: bytecode})
	err := m.run()
	// si corto por un error quedan locales capturadas en la pila. En el REPL
	// una closure guardada en una global las puede seguir usando
	m.closeUpvalues(0)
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

		case opGetUpvalue:
			captured := frame.upvalues[operand]
			if captured.closed {
				m.push(captured.value)
			} else {
				m.push(m.stack[captured.slot])
			}

		case opSetUpvalue:
			captured := frame.upvalues[operand]
			if captured.closed {
				captured.value = m.peek()
			} else {
				m.stack[captured.slot] = m.peek()
			}

		case opCloseUpvalue:
			m.closeUpvalues(len(m.stack) - 1)
			m.pop()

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

		case opClosure:
			function := b.constants[operand].(*bytecodeFunction)
			closure := &bytecodeClosure{function: function, upvalues: make([]*upvalue, len(function.upvalues))}
			for i, ref := range function.upvalues {
				if ref.isLocal {
					closure.upvalues[i] = m.captureUpvalue(frame.base + ref.index)
				} else {
					closure.upvalues[i] = frame.upvalues[ref.index]
				}
			}
			m.push(closure)

		case opCall:
			base := len(m.stack) - 1 - operand
			switch callee := m.stack[base].(type) {
			case *bytecodeClosure:
				if err := m.call(callee, base, operand, line); err != nil {
					return err
				}

			case *bytecodeBoundMethod:
				m.stack[base] = callee.receiver
				if err := m.call(callee.method, base, operand, line); err != nil {
					return err
				}

			case *bytecodeClass:
				// la instancia queda en el slot 0, que en init es this
				m.stack[base] = &bytecodeInstance{class: callee, fields: map[string]any{}}
				if initializer, ok := callee.methods["init"]; ok {
					if arity := initializer.function.arity; operand != arity {
						return arityError(line, callee, arity, operand)
					}
					if err := m.call(initializer, base, operand, line); err != nil {
						return err
					}
				} else if operand != 0 {
					return arityError(line, callee, 0, operand)
				}

			default:
				return &RuntimeError{Line: line, Msg: "solo se pueden llamar funciones y clases: " + describe(callee)}
			}
			frame = m.frames[len(m.frames)-1]

		case opReturn:
			result := m.pop()
			m.closeUpvalues(frame.base)
			m.stack = m.stack[:frame.base]
			m.frames = m.frames[:len(m.frames)-1]
			frame = m.frames[len(m.frames)-1]
			m.push(result)

		case opClass:
			m.push(&bytecodeClass{name: b.constants[operand].(string), methods: map[string]*bytecodeClosure{}})

		case opInherit:
			subclass := m.pop().(*bytecodeClass)
			superclass, ok := m.peek().(*bytecodeClass)
			if !ok {
				return &RuntimeError{Line: line, Msg: "la superclase tiene que ser una clase: " + b.constants[operand].(string)}
			}
			// se copian antes de agregar los propios, asi la subclase los tapa
			maps.Copy(subclass.methods, superclass.methods)

		case opMethod:
			method := m.pop().(*bytecodeClosure)
			m.peek().(*bytecodeClass).methods[b.constants[operand].(string)] = method

		case opGetSuper:
			name := b.constants[operand].(string)
			superclass := m.pop().(*bytecodeClass)
			instance := m.pop().(*bytecodeInstance)
			method, ok := superclass.methods[name]
			if !ok {
				return &RuntimeError{Line: line, Msg: "propiedad no definida: " + name}
			}
			m.push(&bytecodeBoundMethod{receiver: instance, method: method})

		case opGetProperty:
			name := b.constants[operand].(string)
			instance, ok := m.peek().(*bytecodeInstance)
			if !ok {
				return &RuntimeError{Line: line, Msg: "solo las instancias tienen propiedades: " + describe(m.peek())}
			}
			// un campo tapa a un metodo con el mismo nombre
			if value, ok := instance.fields[name]; ok {
				m.stack[len(m.stack)-1] = value
				break
			}
			method, ok := instance.class.methods[name]
			if !ok {
				return &RuntimeError{Line: line, Msg: "propiedad no definida: " + name}
			}
			m.stack[len(m.stack)-1] = &bytecodeBoundMethod{receiver: instance, method: method}

		case opSetProperty:
			value := m.pop()
			object := m.pop()
			instance, ok := object.(*bytecodeInstance)
			if !ok {
				return &RuntimeError{Line: line, Msg: "solo las instancias tienen campos: " + describe(object)}
			}
			instance.fields[b.constants[operand].(string)] = value
			m.push(value)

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

// devuelve el upvalue abierto de ese slot, o crea uno si
// nadie lo capturo todavia.
func (m *VirtualMachine) captureUpvalue(slot int) *upvalue {
	i := len(m.openUpvalues)
	for i > 0 && m.openUpvalues[i-1].slot >= slot {
		if m.openUpvalues[i-1].slot == slot {
			return m.openUpvalues[i-1]
		}
		i--
	}
	created := &upvalue{slot: slot}
	m.openUpvalues = slices.Insert(m.openUpvalues, i, created)
	return created
}

// cierra los upvalues de from para arriba en la pila. Se
// llevan el valor que tenia la variable
func (m *VirtualMachine) closeUpvalues(from int) {
	for len(m.openUpvalues) > 0 {
		last := m.openUpvalues[len(m.openUpvalues)-1]
		if last.slot < from {
			return
		}
		last.value = m.stack[last.slot]
		last.closed = true
		m.openUpvalues = m.openUpvalues[:len(m.openUpvalues)-1]
	}
}

// call abre el frame de una closure. En base ya esta lo que va al slot 0, la
// closure misma o la instancia si es un metodo.
func (m *VirtualMachine) call(closure *bytecodeClosure, base, argCount, line int) error {
	function := closure.function
	if argCount != function.arity {
		return arityError(line, function, function.arity, argCount)
	}
	if len(m.frames) == maxFrames {
		return &RuntimeError{Line: line, Msg: "demasiadas llamadas anidadas"}
	}
	m.frames = append(m.frames, &callFrame{bytecode: function.bytecode, upvalues: closure.upvalues, base: base})
	return nil
}

func arityError(line int, callee fmt.Stringer, arity, got int) *RuntimeError {
	return &RuntimeError{Line: line, Msg: fmt.Sprintf("%v espera %s y recibió %d", callee, pluralArguments(arity), got)}
}

func undefinedVariable(line int, name string) *RuntimeError {
	return &RuntimeError{Line: line, Msg: "variable no definida: " + name}
}
