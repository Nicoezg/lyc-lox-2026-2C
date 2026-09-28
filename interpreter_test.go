package main

import (
	"errors"
	"testing"
)

// interpret corre source por el pipeline entero y devuelve el valor que quedo
// en la variable global result. Asi los tests no dependen de lo que se
// imprime por stdout.
func interpret(t *testing.T, source string) (any, error) {
	t.Helper()

	statements, err := parse(source)
	if err != nil {
		t.Fatalf("parse(%q) falló: %v", source, err)
	}

	interpreter := NewInterpreter()
	if err := NewResolver(interpreter).Resolve(statements); err != nil {
		t.Fatalf("Resolve(%q) falló: %v", source, err)
	}
	if err := interpreter.Interpret(statements); err != nil {
		return nil, err
	}

	return interpreter.globals.Get(Token{Type: IDENTIFIER, Lexeme: "result"})
}

func TestInterpreterValores(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   any
	}{
		{name: "precedencia", source: "var result = 1 + 2 * 3 - 4;", want: 3.0},
		{name: "concatenacion", source: `var result = "hola" + "chau";`, want: "holachau"},
		{name: "el resto lleva el signo del dividendo", source: "var result = -7 % 3;", want: -1.0},
		{name: "or devuelve el operando", source: `var result = nil or "x";`, want: "x"},
		{name: "and devuelve el operando", source: `var result = 1 and nil;`, want: nil},
		{name: "nil es igual a nil", source: "var result = nil == nil;", want: true},
		{name: "no convierte tipos al comparar", source: `var result = "1" == 1;`, want: false},
		{
			name:   "parametros",
			source: "fun sumar(a, b) { return a + b; } var result = sumar(1, 2);",
			want:   3.0,
		},
		{
			name: "recursion",
			source: `
				fun fib(n) {
					if (n <= 1) return n;
					return fib(n - 2) + fib(n - 1);
				}
				var result = fib(10);`,
			want: 55.0,
		},
		{
			name: "return corta la funcion desde adentro de un while",
			source: `
				fun primeroMayorA(n) {
					var i = 0;
					while (true) {
						if (i > n) return i;
						i = i + 1;
					}
				}
				var result = primeroMayorA(3);`,
			want: 4.0,
		},
		{name: "sin return devuelve nil", source: "fun f() {} var result = f();", want: nil},
		{name: "return vacio devuelve nil", source: "fun f() { return; } var result = f();", want: nil},
		{
			name: "closure con estado propio",
			source: `
				fun contador() {
					var i = 0;
					fun contar() { i = i + 1; return i; }
					return contar;
				}
				var c = contador();
				c();
				var result = c();`,
			want: 2.0,
		},
		{
			// sin el resolver, la segunda llamada veria la a del bloque
			name: "closure bug",
			source: `
				var a = "global";
				var result;
				{
					fun f() { return a; }
					f();
					var a = "bloque";
					result = f();
				}`,
			want: "global",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := interpret(t, test.source)
			if err != nil {
				t.Fatalf("falló: %v", err)
			}
			if got != test.want {
				t.Errorf("result = %#v, se esperaba %#v", got, test.want)
			}
		})
	}
}

func TestInterpreterErrores(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "division por cero", source: "1 / 0;"},
		{name: "modulo por cero", source: "1 % 0;"},
		{name: "restar un string", source: `"a" - 1;`},
		{name: "negar algo que no es numero", source: `-"a";`},
		{name: "llamar algo que no es funcion", source: `"f"();`},
		{name: "cantidad de argumentos incorrecta", source: "fun f(a, b) {} f(1);"},
		{name: "variable sin declarar", source: "print x;"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := interpret(t, test.source)

			var runtimeErr *RuntimeError
			if !errors.As(err, &runtimeErr) {
				t.Errorf("se esperaba un RuntimeError, llegó %v", err)
			}
		})
	}
}

func TestStringify(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{value: 4.0, want: "4"},
		{value: 2.5, want: "2.5"},
		{value: 1000000.0, want: "1000000"},
		{value: nil, want: "nil"},
		{value: true, want: "true"},
		{value: "hola", want: "hola"},
	}

	for _, test := range tests {
		if got := Stringify(test.value); got != test.want {
			t.Errorf("Stringify(%#v) = %q, se esperaba %q", test.value, got, test.want)
		}
	}
}

// Una funcion no se puede comparar con == contra un valor esperado como los
// casos de TestInterpreterValores, asi que se compara como se imprime.
func TestStringifyFuncion(t *testing.T) {
	function, err := interpret(t, "fun sumar(a, b) {} var result = sumar;")
	if err != nil {
		t.Fatalf("falló: %v", err)
	}

	if got := Stringify(function); got != "<fn sumar>" {
		t.Errorf("Stringify(sumar) = %q, se esperaba %q", got, "<fn sumar>")
	}
}
