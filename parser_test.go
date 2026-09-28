package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// parse escanea y parsea source, sin resolver ni ejecutar.
func parse(source string) ([]Stmt, error) {
	tokens, err := NewScanner(source).Scan()
	if err != nil {
		return nil, err
	}
	return NewParser(tokens).Parse()
}

// Los arboles se comparan escritos como los muestra --parsing: cada operacion
// va entre parentesis, asi que la precedencia se ve en como quedan anidados.
func TestParserArbol(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "* tiene mas precedencia que +",
			source: "1 + 2 * 3;",
			want:   "(<1> + (<2> * <3>))",
		},
		{
			name:   "- asocia a izquierda",
			source: "1 - 2 - 3;",
			want:   "((<1> - <2>) - <3>)",
		},
		{
			name:   "la asignacion asocia a derecha",
			source: "a = b = 1;",
			want:   "(a = (b = <1>))",
		},
		{
			name:   "el else se engancha al if mas cercano",
			source: "if (a) if (b) print 1; else print 2;",
			want:   "(if a (if b (print <1>) (print <2>)))",
		},
		{
			name:   "el for se convierte en un while",
			source: "for (var i = 0; i < 3; i = i + 1) print i;",
			want:   "(block (var i <0>) (while (i < <3>) (block (print i) (i = (i + <1>)))))",
		},
		{
			name:   "declaracion de funcion",
			source: "fun f(a, b) { return a; }",
			want:   "(fun f (a b) (block (return a)))",
		},
		{
			name:   "llamada sobre el resultado de otra llamada",
			source: "f(1)(2);",
			want:   "(call (call f <1>) <2>)",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			statements, err := parse(test.source)
			if err != nil {
				t.Fatalf("parse(%q) falló: %v", test.source, err)
			}

			printed := make([]string, 0, len(statements))
			for _, statement := range statements {
				printed = append(printed, fmt.Sprint(statement))
			}

			if got := strings.Join(printed, "\n"); got != test.want {
				t.Errorf("parse(%q)\n got: %s\nwant: %s", test.source, got, test.want)
			}
		})
	}
}

func TestParserErrores(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "falta el punto y coma", source: "print 1"},
		{name: "objetivo de asignacion invalido", source: "a + b = 1;"},
		{name: "parentesis sin cerrar", source: "(1 + 2;"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parse(test.source)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Errorf("parse(%q) = %v, se esperaba un ParseError", test.source, err)
			}
		})
	}
}
