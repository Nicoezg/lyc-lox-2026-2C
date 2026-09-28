package main

import (
	"errors"
	"testing"
)

// resolve lleva source hasta el resolver, sin ejecutar.
func resolve(t *testing.T, source string) error {
	t.Helper()

	statements, err := parse(source)
	if err != nil {
		t.Fatalf("parse(%q) falló: %v", source, err)
	}
	return NewResolver(NewInterpreter()).Resolve(statements)
}

func TestResolverErrores(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "leer una local en su propia inicializacion", source: "var a = 1; { var a = a; }"},
		{name: "redeclarar en el mismo scope local", source: "{ var a = 1; var a = 2; }"},
		{name: "return afuera de una funcion", source: "return 1;"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := resolve(t, test.source)

			var resolveErr *ResolveError
			if !errors.As(err, &resolveErr) {
				t.Errorf("Resolve(%q) = %v, se esperaba un ResolveError", test.source, err)
			}
		})
	}
}

// Lo que no es un error tambien importa: el resolver no puede rechazar
// programas validos.
func TestResolverValidos(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "redeclarar una global", source: "var a = 1; var a = 2;"},
		{name: "la misma variable en scopes distintos", source: "{ var a = 1; } { var a = 2; }"},
		{name: "return adentro de una funcion", source: "fun f() { return 1; }"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := resolve(t, test.source); err != nil {
				t.Errorf("Resolve(%q) = %v, se esperaba que no falle", test.source, err)
			}
		})
	}
}
