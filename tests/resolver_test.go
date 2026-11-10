package tests

import "testing"

// Un error del resolver sale con el mismo codigo que uno del parser. Para
// saber que lo rechazo el resolver, primero se chequea que --parsing lo
// acepte.
func TestResolverErrores(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "leer una local en su propia inicializacion", source: "var a = 1; { var a = a; }"},
		{name: "redeclarar en el mismo scope local", source: "{ var a = 1; var a = 2; }"},
		{name: "return afuera de una funcion", source: "return 1;"},
		{name: "redeclarar una clase en el mismo scope local", source: "{ class A {} class A {} }"},
		{name: "leer una local en su propia inicializacion a traves de una propiedad", source: "var a = 1; { var a = a.x; }"},
		{name: "parametro repetido en un metodo", source: "class A { m(a, a) {} }"},
		{name: "this afuera de una clase", source: "print this;"},
		{name: "this en una funcion afuera de una clase", source: "fun f() { return this; }"},
		{name: "init devuelve un valor", source: "class A { init() { return 1; } }"},
		{name: "una clase hereda de si misma", source: "class A < A {}"},
		{name: "super afuera de una clase", source: "super.m();"},
		{name: "super en una clase sin superclase", source: "class A { m() { super.m(); } }"},
		{name: "defer afuera de una funcion", source: "fun f() {} defer f();"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(t, test.source, "--parsing"); got.exit != 0 {
				t.Fatalf("el parser lo rechazó: %s", got.stderr)
			}
			if got := run(t, test.source); got.exit != exitData {
				t.Errorf("golox %q salió con %d, se esperaba %d", test.source, got.exit, exitData)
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
		{name: "return adentro de un metodo", source: "class A { m() { return 1; } }"},
		{name: "this adentro de un metodo", source: "class A { m() { return this; } }"},
		{name: "return vacio en init", source: "class A { init() { return; } }"},
		{name: "una funcion adentro de init puede devolver un valor", source: "class A { init() { fun f() { return 1; } } }"},
		{name: "una funcion llamada init afuera de una clase puede devolver un valor", source: "fun init() { return 1; }"},
		{name: "super en una subclase", source: "class A { m() {} } class B < A { m() { super.m(); } }"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(t, test.source); got.exit != 0 {
				t.Errorf("golox %q salió con %d: %s", test.source, got.exit, got.stderr)
			}
		})
	}
}
