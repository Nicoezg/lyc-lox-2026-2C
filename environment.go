package main

// Environment es donde viven las variables. Cada nombre apunta a su valor
// actual. Los entornos se encadenan. Cada bloque tiene el suyo, que apunta al del
// bloque padre, y asi hasta el global.
type Environment struct {
	values    map[string]any
	enclosing *Environment
}

// NewEnvironment arma un entorno vacio dentro de enclosing. Para el global,
// enclosing es nil.
func NewEnvironment(enclosing *Environment) *Environment {
	return &Environment{values: map[string]any{}, enclosing: enclosing}
}

// Define crea una variable
func (e *Environment) Define(name string, value any) {
	e.values[name] = value
}

// Get devuelve el valor de una variable. Si no esta en este entorno la busca
// en el entorno padre, y asi hasta el global. El ok del map es imprescindible, una variable declarada sin valor guarda
// nil, y sin el ok no habria forma de distinguirla de una que no existe.
func (e *Environment) Get(name Token) (any, error) {
	if value, ok := e.values[name.Lexeme]; ok {
		return value, nil
	}
	if e.enclosing != nil {
		return e.enclosing.Get(name)
	}
	return nil, runtimeErrorf(name, "variable no definida: %s", name.Lexeme)
}

// Assign cambia el valor de una variable que ya existe. Sube por los entornos
// igual que Get, asi que asignar adentro de un bloque cambia la variable del
// entorno padre si no hay una mas cercana con el mismo nombre.
func (e *Environment) Assign(name Token, value any) error {
	if _, ok := e.values[name.Lexeme]; ok {
		e.values[name.Lexeme] = value
		return nil
	}
	if e.enclosing != nil {
		return e.enclosing.Assign(name, value)
	}
	return runtimeErrorf(name, "variable no definida: %s", name.Lexeme)
}

// GetAt y AssignAt van directo al entorno que está 'distance' niveles mas
// arriba, sin buscar por nombre en el camino. La distancia la calculó el
// resolver, que ya se aseguro de que la variable este ahi: por eso no hay
// chequeo ni error.
func (e *Environment) GetAt(distance int, name string) any {
	return e.ancestor(distance).values[name]
}

func (e *Environment) AssignAt(distance int, name string, value any) {
	e.ancestor(distance).values[name] = value
}

// ancestor sube 'distance' veces por los entornos padre. Con distance 0 es el
// propio entorno.
func (e *Environment) ancestor(distance int) *Environment {
	environment := e
	for i := 0; i < distance; i++ {
		environment = environment.enclosing
	}
	return environment
}
