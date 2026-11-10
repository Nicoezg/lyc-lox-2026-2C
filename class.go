package main

import "fmt"

// LoxClass es una clase declarada con class. Como las funciones, es un valor
// mas. Se guarda en una variable, se imprime y se pasa como argumento.
//
// Cumple Callable porque una clase se llama para crear instancias. Punto()
// devuelve una instancia nueva de Punto.
//
// superclass es la clase de la que hereda, o nil. Un metodo que la clase no
// tiene se busca en la superclase, y asi para arriba.
type LoxClass struct {
	name       string
	superclass *LoxClass
	methods    map[string]*LoxFunction
}

func (c *LoxClass) findMethod(name string) (*LoxFunction, bool) {
	if method, ok := c.methods[name]; ok {
		return method, true
	}
	if c.superclass != nil {
		return c.superclass.findMethod(name)
	}
	return nil, false
}

func (c *LoxClass) Arity() int {
	if initializer, ok := c.findMethod("init"); ok {
		return initializer.Arity()
	}
	return 0
}

func (c *LoxClass) Call(interpreter *Interpreter, arguments []any) (any, error) {
	instance := &LoxInstance{class: c, fields: map[string]any{}}
	if initializer, ok := c.findMethod("init"); ok {
		if _, err := initializer.bind(instance).Call(interpreter, arguments); err != nil {
			return nil, err
		}
	}
	return instance, nil
}

func (c *LoxClass) String() string {
	return fmt.Sprintf("<class %s>", c.name)
}

// LoxInstance es un objeto creado a partir de una clase. Cada llamada a la
// clase crea una instancia distinta, y dos instancias solo son iguales si son
// la misma. Se comparan los punteros, no lo que tienen adentro.
type LoxInstance struct {
	class  *LoxClass
	fields map[string]any
}

func (i *LoxInstance) Get(name Token) (any, error) {
	if value, ok := i.fields[name.Lexeme]; ok {
		return value, nil
	}
	if method, ok := i.class.findMethod(name.Lexeme); ok {
		return method.bind(i), nil
	}
	return nil, runtimeErrorf(name, "propiedad no definida: %s", name.Lexeme)
}

func (i *LoxInstance) Set(name Token, value any) {
	i.fields[name.Lexeme] = value
}

func (i *LoxInstance) String() string {
	return fmt.Sprintf("<%s instance>", i.class.name)
}
