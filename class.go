package main

import "fmt"

// LoxClass es una clase declarada con class. Como las funciones, es un valor
// mas. Se guarda en una variable, se imprime y se pasa como argumento.
//
// Cumple Callable porque una clase se llama para crear instancias. Punto()
// devuelve una instancia nueva de Punto.
type LoxClass struct {
	name string
}

func (c *LoxClass) Arity() int {
	return 0
}

func (c *LoxClass) Call(interpreter *Interpreter, arguments []any) (any, error) {
	return &LoxInstance{class: c}, nil
}

func (c *LoxClass) String() string {
	return fmt.Sprintf("<class %s>", c.name)
}

// LoxInstance es un objeto creado a partir de una clase. Cada llamada a la
// clase crea una instancia distinta, y dos instancias solo son iguales si son
// la misma. Se comparan los punteros, no lo que tienen adentro.
type LoxInstance struct {
	class *LoxClass
}

func (i *LoxInstance) String() string {
	return fmt.Sprintf("<%s instance>", i.class.name)
}
