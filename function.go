package main

import "fmt"

// Callable es todo lo que se puede llamar con ().
type Callable interface {
	Arity() int
	Call(interpreter *Interpreter, arguments []any) (any, error)
	String() string
}

// LoxFunction es una funcion declarada en el programa con fun. Es un valor
// mas, como un numero o una cadena. Se guarda en una variable, se imprime y se
// puede pasar como argumento.
//
// closure es el entorno que estaba activo cuando se declaro la funcion. La
// funcion se lo lleva consigo, y por eso puede seguir usando las variables de
// ese entorno aunque el bloque o la funcion donde nacio ya hayan terminado.
type LoxFunction struct {
	declaration   *FunctionStmt
	closure       *Environment
	isInitializer bool
}

func (f *LoxFunction) Arity() int {
	return len(f.declaration.Params)
}

// Call arma un entorno nuevo para esta llamada, define ahi cada parametro con
// su argumento, y ejecuta el cuerpo adentro. Cada llamada tiene su propio
// entorno.
//
// El entorno padre de la llamada es el closure, no el entorno desde donde se
// llama: una funcion ve las variables del lugar donde se escribio, no las del
// lugar donde se usa.
func (f *LoxFunction) Call(interpreter *Interpreter, arguments []any) (any, error) {
	environment := NewEnvironment(f.closure)
	for index, param := range f.declaration.Params {
		environment.Define(param.Lexeme, arguments[index])
	}
	previous := interpreter.deferred
	interpreter.deferred = nil
	defer func() { interpreter.deferred = previous }()

	err := interpreter.runDeferred(interpreter.executeBlock(f.declaration.Body, environment))

	// un return adentro del cuerpo llega hasta aca como returnSignal
	ret, isReturn := err.(*returnSignal)
	if err != nil && !isReturn {
		return nil, err
	}

	// init devuelve this aunque termine con un return vacio. this esta en el
	// entorno que armo bind, que es el closure
	if f.isInitializer {
		return f.closure.GetAt(0, "this"), nil
	}
	if isReturn {
		return ret.value, nil
	}

	// el cuerpo termino sin pasar por ningun return
	return nil, nil
}

// bind devuelve una copia del metodo con un entorno nuevo entre el closure y
// la llamada, donde this vale instance. Asi el metodo queda atado a la
// instancia desde la que se lo saco, aunque se guarde y se llame despues.
func (f *LoxFunction) bind(instance *LoxInstance) *LoxFunction {
	environment := NewEnvironment(f.closure)
	environment.Define("this", instance)
	return &LoxFunction{declaration: f.declaration, closure: environment, isInitializer: f.isInitializer}
}

func (f *LoxFunction) String() string {
	return fmt.Sprintf("<fn %s>", f.declaration.Name.Lexeme)
}
