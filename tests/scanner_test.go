package tests

import (
	"fmt"
	"strings"
	"testing"
)

// Con --scanning golox corta despues del scanner e imprime los tokens.
func TestScannerTokens(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "declaracion con literales",
			source: `var x = 1.5 + "hola";`,
			want:   "VAR IDENTIFIER<x> EQUAL NUMBER<1.5> PLUS STRING<hola> SEMICOLON EOF",
		},
		{
			name:   "operadores de uno y dos caracteres",
			source: "! != = == < <= > >=",
			want:   "BANG BANG_EQUAL EQUAL EQUAL_EQUAL LESS LESS_EQUAL GREATER GREATER_EQUAL EOF",
		},
		{
			name:   "palabra reservada contra identificador que empieza igual",
			source: "or orquidea",
			want:   "OR IDENTIFIER<orquidea> EOF",
		},
		{
			name:   "los comentarios se descartan",
			source: "1 // esto no es un token\n/ 2",
			want:   "NUMBER<1> SLASH NUMBER<2> EOF",
		},
		{
			name:   "clases, this y el punto",
			source: "class Punto { f() { this.x; } }",
			want: "CLASS IDENTIFIER<Punto> LEFT_BRACE IDENTIFIER<f> LEFT_PAREN RIGHT_PAREN " +
				"LEFT_BRACE THIS DOT IDENTIFIER<x> SEMICOLON RIGHT_BRACE RIGHT_BRACE EOF",
		},
		{
			name:   "herencia y super",
			source: "class B < A { f() { super.f(); } }",
			want: "CLASS IDENTIFIER<B> LESS IDENTIFIER<A> LEFT_BRACE IDENTIFIER<f> LEFT_PAREN RIGHT_PAREN " +
				"LEFT_BRACE SUPER DOT IDENTIFIER<f> LEFT_PAREN RIGHT_PAREN SEMICOLON RIGHT_BRACE RIGHT_BRACE EOF",
		},
		{
			name:   "el punto de un decimal no es un DOT",
			source: "1.5 a.b",
			want:   "NUMBER<1.5> IDENTIFIER<a> DOT IDENTIFIER<b> EOF",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, test.source, "--scanning")
			if got.exit != 0 {
				t.Fatalf("golox --scanning salió con %d: %s", got.exit, got.stderr)
			}
			if got.stdout != test.want {
				t.Errorf("golox --scanning %q\n got: %s\nwant: %s", test.source, got.stdout, test.want)
			}
		})
	}
}

// Los errores del scanner tienen que ubicarse en la linea correcta. golox los
// escribe como "[línea N] ..." por stderr.
func TestScannerErrores(t *testing.T) {
	tests := []struct {
		name   string
		source string
		line   int
	}{
		{name: "caracter inesperado", source: "1 +\n@", line: 2},
		{name: "cuenta las lineas adentro de una cadena", source: "\"a\nb\"\n@", line: 3},
		// la cadena llega hasta el final del archivo, en la linea 3, pero el
		// error tiene que apuntar a donde se abrio
		{name: "cadena sin cerrar", source: "\n\"hola\nchau", line: 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, test.source, "--scanning")
			if got.exit != exitData {
				t.Fatalf("golox --scanning salió con %d, se esperaba %d", got.exit, exitData)
			}

			location := fmt.Sprintf("[línea %d]", test.line)
			if !strings.HasPrefix(got.stderr, location) {
				t.Errorf("error %q, se esperaba en la línea %d", got.stderr, test.line)
			}
		})
	}
}
