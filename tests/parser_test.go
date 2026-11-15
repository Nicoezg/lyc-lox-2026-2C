package tests

import "testing"

// Con --parsing golox corta despues del parser e imprime el arbol. Como cada
// operacion va entre parentesis, la precedencia se ve en como quedan anidados.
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
		{
			name:   "declaracion de clase",
			source: "class Punto {}",
			want:   "(class Punto)",
		},
		{
			name:   "clase con metodos",
			source: "class A { m(a) { return a; } n() {} }",
			want:   "(class A (fun m (a) (block (return a))) (fun n () (block)))",
		},
		{
			name:   "propiedades encadenadas",
			source: "a.b.c;",
			want:   "(get (get a b) c)",
		},
		{
			name:   "solo la ultima propiedad se asigna",
			source: "a.b.c = 1;",
			want:   "(set (get a b) c <1>)",
		},
		{
			name:   "propiedades y llamadas mezcladas",
			source: "a.b(1).c;",
			want:   "(get (call (get a b) <1>) c)",
		},
		{
			name:   "asignar un campo de this",
			source: "this.x = 1;",
			want:   "(set this x <1>)",
		},
		{
			name:   "clase que hereda y llama a super",
			source: "class B < A { m() { return super.m(); } }",
			want:   "(class B < A (fun m () (block (return (call (super m))))))",
		},
		{
			name:   "defer de una llamada",
			source: "defer f(1);",
			want:   "(defer (call f <1>))",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, test.source, "--parsing")
			if got.exit != 0 {
				t.Fatalf("golox --parsing salió con %d: %s", got.exit, got.stderr)
			}
			if got.stdout != test.want {
				t.Errorf("golox --parsing %q\n got: %s\nwant: %s", test.source, got.stdout, test.want)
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
		{name: "clase sin nombre", source: "class {}"},
		{name: "clase sin cuerpo", source: "class A;"},
		{name: "punto sin nombre de propiedad", source: "a.;"},
		{name: "asignar al resultado de una llamada", source: "a.b() = 1;"},
		{name: "metodo declarado con fun", source: "class A { fun m() {} }"},
		{name: "campo declarado en la clase", source: "class A { var x = 1; }"},
		{name: "clase sin cerrar", source: "class A { m() {}"},
		{name: "defer de algo que no es una llamada", source: "defer f;"},
		{name: "defer de una llamada entre parentesis", source: "defer (f());"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(t, test.source, "--parsing"); got.exit != exitData {
				t.Errorf("golox --parsing %q salió con %d, se esperaba %d", test.source, got.exit, exitData)
			}
		})
	}
}
