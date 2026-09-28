package main

import (
	"errors"
	"strings"
	"testing"
)

// scanString escanea source y devuelve los tokens escritos como los muestra
// --scanning.
func scanString(t *testing.T, source string) string {
	t.Helper()

	tokens, err := NewScanner(source).Scan()
	if err != nil {
		t.Fatalf("Scan(%q) falló: %v", source, err)
	}

	printed := make([]string, 0, len(tokens))
	for _, token := range tokens {
		printed = append(printed, token.String())
	}
	return strings.Join(printed, " ")
}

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
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := scanString(t, test.source); got != test.want {
				t.Errorf("Scan(%q)\n got: %s\nwant: %s", test.source, got, test.want)
			}
		})
	}
}

// Un string de varias lineas tiene que hacer avanzar el contador, si no los
// errores de mas abajo quedan ubicados en la linea equivocada.
func TestScannerCuentaLineas(t *testing.T) {
	tokens, err := NewScanner("\"a\nb\"\nx").Scan()
	if err != nil {
		t.Fatalf("Scan falló: %v", err)
	}

	x := tokens[1]
	if x.Lexeme != "x" || x.Line != 3 {
		t.Errorf("se esperaba x en la línea 3, llegó %q en la línea %d", x.Lexeme, x.Line)
	}
}

func TestScannerErrores(t *testing.T) {
	tests := []struct {
		name   string
		source string
		line   int
	}{
		{name: "caracter inesperado", source: "1 +\n@", line: 2},
		{name: "cadena sin cerrar", source: "\n\"hola", line: 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewScanner(test.source).Scan()

			var scanErr *ScanError
			if !errors.As(err, &scanErr) {
				t.Fatalf("Scan(%q) = %v, se esperaba un ScanError", test.source, err)
			}
			if scanErr.Line != test.line {
				t.Errorf("error en la línea %d, se esperaba la %d", scanErr.Line, test.line)
			}
		})
	}
}
