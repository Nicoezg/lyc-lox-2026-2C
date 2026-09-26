package main

// Environment es donde viven las variables. Cada nombre apunta a su valor
// actual.
type Environment struct {
	values map[string]any
}

// NewEnvironment arma un entorno vacio.
func NewEnvironment() *Environment {
	return &Environment{values: map[string]any{}}
}

// Define crea una variable
func (e *Environment) Define(name string, value any) {
	e.values[name] = value
}

// Get devuelve el valor de una variable. El ok del map es imprescindible, una variable declarada sin valor guarda
// nil, y sin el ok no habria forma de distinguirla de una que no existe.
func (e *Environment) Get(name Token) (any, error) {
	value, ok := e.values[name.Lexeme]
	if !ok {
		return nil, runtimeErrorf(name, "variable no definida: %s", name.Lexeme)
	}
	return value, nil
}

// Assign cambia el valor de una variable que ya existe.
func (e *Environment) Assign(name Token, value any) error {
	if _, ok := e.values[name.Lexeme]; !ok {
		return runtimeErrorf(name, "variable no definida: %s", name.Lexeme)
	}
	e.values[name.Lexeme] = value
	return nil
}
