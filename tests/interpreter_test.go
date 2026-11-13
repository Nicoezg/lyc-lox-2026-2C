package tests

import "testing"

// Los programas imprimen lo que se quiere chequear, y se compara la salida
// entera. Si imprimen varias cosas, van una por linea.
func TestInterpreterSalida(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{name: "precedencia", source: "print 1 + 2 * 3 - 4;", want: "3"},
		{name: "concatenacion", source: `print "hola" + "chau";`, want: "holachau"},
		{name: "el resto lleva el signo del dividendo", source: "print -7 % 3;", want: "-1"},
		{name: "or devuelve el operando", source: `print nil or "x";`, want: "x"},
		{name: "and devuelve el operando", source: "print 1 and nil;", want: "nil"},
		{name: "and corta sin evaluar la derecha", source: "print false and 1 / 0;", want: "false"},
		{name: "or corta sin evaluar la derecha", source: "print true or 1 / 0;", want: "true"},
		{name: "nil es igual a nil", source: "print nil == nil;", want: "true"},
		{
			name:   "if y else",
			source: `if (nil) print "no"; else if (0) print "el cero es verdadero"; else print "no";`,
			want:   "el cero es verdadero",
		},
		{
			name:   "while",
			source: "var i = 0; while (i < 3) { print i; i = i + 1; }",
			want:   "0\n1\n2",
		},
		{
			name:   "for con una local en el cuerpo",
			source: "for (var i = 0; i < 3; i = i + 1) { var doble = i * 2; print doble; }",
			want:   "0\n2\n4",
		},
		{name: "no convierte tipos al comparar", source: `print "1" == 1;`, want: "false"},
		{
			name: "una local tapa a la del bloque padre",
			source: `
				var a = "global";
				{
					var a = "padre";
					{ var a = "hijo"; print a; }
					print a;
				}
				print a;`,
			want: "hijo\npadre\nglobal",
		},
		{
			name: "asignar una local del bloque padre",
			source: `
				{
					var a = 1;
					var b;
					{ a = b = a + 1; }
					print a;
					print b;
				}`,
			want: "2\n2",
		},
		{
			name:   "una local se puede inicializar con la del bloque padre",
			source: "{ var a = 1; { var b = a + 1; print b; } }",
			want:   "2",
		},
		{
			name:   "parametros",
			source: "fun sumar(a, b) { return a + b; } print sumar(1, 2);",
			want:   "3",
		},
		{
			name: "recursion",
			source: `
				fun fib(n) {
					if (n <= 1) return n;
					return fib(n - 2) + fib(n - 1);
				}
				print fib(10);`,
			want: "55",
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
				print primeroMayorA(3);`,
			want: "4",
		},
		{name: "sin return devuelve nil", source: "fun f() {} print f();", want: "nil"},
		{name: "return vacio devuelve nil", source: "fun f() { return; } print f();", want: "nil"},
		{
			name: "closure con estado propio",
			source: `
				fun contador() {
					var i = 0;
					fun contar() { i = i + 1; return i; }
					return contar;
				}
				var c = contador();
				print c();
				print c();`,
			want: "1\n2",
		},
		{
			// sin el resolver, la segunda llamada veria la a del bloque
			name: "closure bug",
			source: `
				var a = "global";
				{
					fun f() { print a; }
					f();
					var a = "bloque";
					f();
				}`,
			want: "global\nglobal",
		},
		{
			name: "dos closures comparten la variable que capturan",
			source: `
				fun par() {
					var x = 0;
					fun sumar() { x = x + 1; }
					fun leer() { return x; }
					sumar();
					sumar();
					return leer;
				}
				print par()();`,
			want: "2",
		},
		{
			name: "una closure captura un parametro",
			source: `
				fun sumador(n) { fun sumar(x) { return x + n; } return sumar; }
				var mas3 = sumador(3);
				print mas3(4);`,
			want: "7",
		},
		{
			name: "una closure captura de dos funciones mas afuera",
			source: `
				fun afuera() {
					var x = "afuera";
					fun medio() { fun adentro() { return x; } return adentro; }
					return medio;
				}
				print afuera()()();`,
			want: "afuera",
		},
		{
			name: "cada vuelta de un for crea una variable nueva para capturar",
			source: `
				var primera;
				var segunda;
				for (var i = 0; i < 2; i = i + 1) {
					var j = i;
					fun f() { return j; }
					if (i == 0) primera = f; else segunda = f;
				}
				print primera();
				print segunda();`,
			want: "0\n1",
		},
		{
			name: "una closure ve los cambios hechos despues de crearla",
			source: `
				fun f() {
					var x = 1;
					fun leer() { return x; }
					x = 2;
					return leer;
				}
				print f()();`,
			want: "2",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			eachBackend(t, test.source, func(t *testing.T, got result) {
				if got.exit != 0 {
					t.Fatalf("golox salió con %d: %s", got.exit, got.stderr)
				}
				if got.stdout != test.want {
					t.Errorf("salida\n got: %q\nwant: %q", got.stdout, test.want)
				}
			})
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
		{name: "una local no existe despues de su bloque", source: "{ var x = 1; } print x;"},
		{name: "pasarle argumentos a una clase sin init", source: "class A {} A(1);"},
		{name: "leer una propiedad que no existe", source: "class A {} A().x;"},
		{name: "leer una propiedad de algo que no es instancia", source: `"hola".x;`},
		{name: "asignar una propiedad a algo que no es instancia", source: "var n = 1; n.x = 2;"},
		{name: "llamar un metodo que no existe", source: "class A {} A().m();"},
		{name: "cantidad de argumentos incorrecta en un metodo", source: "class A { m(a) {} } A().m();"},
		{name: "faltan argumentos para init", source: "class A { init(x) {} } A();"},
		{name: "sobran argumentos para init", source: "class A { init() {} } A(1);"},
		{name: "un error adentro de init corta la creacion", source: "class A { init() { 1 / 0; } } A();"},
		{name: "heredar de algo que no es una clase", source: "var A = 1; class B < A {}"},
		{name: "heredar de una clase sin declarar", source: "class B < A {}"},
		{name: "super con un metodo que no existe", source: "class A {} class B < A { m() { super.m(); } } B().m();"},
		{name: "defer de algo que no es una funcion", source: `fun f() { defer "x"(); } f();`},
		{name: "un error en un defer", source: "fun g() { 1 / 0; } fun f() { defer g(); } f();"},
		{name: "un error al evaluar los argumentos del defer", source: "fun g(x) {} fun f() { defer g(1 / 0); } f();"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			eachBackend(t, test.source, func(t *testing.T, got result) {
				if got.exit != exitRuntime {
					t.Errorf("golox %q salió con %d, se esperaba %d", test.source, got.exit, exitRuntime)
				}
			})
		})
	}
}

// Como muestra print cada tipo de valor, que no es como lo muestra Go.
func TestInterpreterImprimeValores(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{source: "print 4;", want: "4"},
		{source: "print 2.5;", want: "2.5"},
		{source: "print 1000000;", want: "1000000"},
		{source: "print nil;", want: "nil"},
		{source: "print true;", want: "true"},
		{source: `print "hola";`, want: "hola"},
		{source: "fun sumar(a, b) {} print sumar;", want: "<fn sumar>"},
	}

	for _, test := range tests {
		eachBackend(t, test.source, func(t *testing.T, got result) {
			if got.stdout != test.want {
				t.Errorf("golox %q imprimió %q, se esperaba %q", test.source, got.stdout, test.want)
			}
		})
	}
}

func TestInterpreterClases(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{name: "imprimir una clase", source: "class Punto {} print Punto;", want: "<class Punto>"},
		{name: "imprimir una instancia", source: "class Punto {} print Punto();", want: "<Punto instance>"},
		{
			name:   "cada llamada crea una instancia distinta",
			source: "class A {} var a = A(); var b = A(); print a == a; print a == b;",
			want:   "true\nfalse",
		},
		{
			name:   "una clase se puede pasar como cualquier valor",
			source: "class A {} fun crear(clase) { return clase(); } print crear(A);",
			want:   "<A instance>",
		},
		{
			name:   "clase declarada en un bloque",
			source: "{ class A {} print A(); }",
			want:   "<A instance>",
		},
		{
			name:   "asignar y leer un campo",
			source: "class A {} var a = A(); a.x = 1; print a.x;",
			want:   "1",
		},
		{
			name:   "asignar un campo devuelve el valor asignado",
			source: "class A {} var a = A(); print a.x = 2;",
			want:   "2",
		},
		{
			name:   "cambiar el valor de un campo",
			source: "class A {} var a = A(); a.x = 1; a.x = a.x + 1; print a.x;",
			want:   "2",
		},
		{
			name:   "un campo puede valer nil",
			source: "class A {} var a = A(); a.x = nil; print a.x;",
			want:   "nil",
		},
		{
			name:   "cada instancia tiene sus propios campos",
			source: "class A {} var a = A(); var b = A(); a.x = 1; b.x = 2; print a.x; print b.x;",
			want:   "1\n2",
		},
		{
			name:   "dos variables con la misma instancia ven los mismos campos",
			source: "class A {} var a = A(); var b = a; b.x = 1; print a.x;",
			want:   "1",
		},
		{
			name:   "campos encadenados",
			source: "class A {} var a = A(); a.b = A(); a.b.c = 3; print a.b.c;",
			want:   "3",
		},
		{
			name:   "un campo puede guardar una funcion y llamarse",
			source: "class A {} fun f() { return 1; } var a = A(); a.f = f; print a.f();",
			want:   "1",
		},
		{
			name:   "llamar un metodo",
			source: `class A { saludar() { print "hola"; } } A().saludar();`,
			want:   "hola",
		},
		{
			name:   "metodo con parametros y return",
			source: "class Calculadora { sumar(a, b) { return a + b; } } print Calculadora().sumar(1, 2);",
			want:   "3",
		},
		{
			name:   "imprimir un metodo",
			source: "class A { m() {} } print A().m;",
			want:   "<fn m>",
		},
		{
			name:   "un metodo se puede guardar y llamar despues",
			source: `class A { m() { return "m"; } } var m = A().m; print m();`,
			want:   "m",
		},
		{
			name:   "todas las instancias comparten los metodos",
			source: "class A { m() { return 1; } } var a = A(); var b = A(); print a.m() + b.m();",
			want:   "2",
		},
		{
			name:   "un campo tapa a un metodo con el mismo nombre",
			source: `class A { m() { return "metodo"; } } var a = A(); a.m = "campo"; print a.m;`,
			want:   "campo",
		},
		{
			name:   "un metodo ve las variables de donde se declaro la clase",
			source: `var saludo = "hola"; class A { m() { return saludo; } } print A().m();`,
			want:   "hola",
		},
		{
			name:   "un metodo puede crear instancias de su propia clase",
			source: "class Nodo { nuevo() { return Nodo(); } } print Nodo().nuevo();",
			want:   "<Nodo instance>",
		},
		{
			name:   "this lee los campos de la instancia",
			source: "class A { getX() { return this.x; } } var a = A(); a.x = 3; print a.getX();",
			want:   "3",
		},
		{
			name: "this modifica los campos de la instancia",
			source: `
				class Contador { sumar() { this.n = this.n + 1; } }
				var c = Contador();
				c.n = 0;
				c.sumar();
				c.sumar();
				print c.n;`,
			want: "2",
		},
		{
			name:   "this es la instancia desde la que se llamo",
			source: "class A { yo() { return this; } } var a = A(); print a.yo() == a;",
			want:   "true",
		},
		{
			name:   "imprimir this",
			source: "class A { m() { print this; } } A().m();",
			want:   "<A instance>",
		},
		{
			name: "cada instancia tiene su propio this",
			source: `
				class A { nombre() { return this.n; } }
				var a = A(); a.n = "a";
				var b = A(); b.n = "b";
				print a.nombre();
				print b.nombre();`,
			want: "a\nb",
		},
		{
			name:   "un metodo llama a otro con this",
			source: `class A { a() { return this.b(); } b() { return "b"; } } print A().a();`,
			want:   "b",
		},
		{
			name: "un metodo guardado sigue atado a su instancia",
			source: `
				class A { nombre() { return this.n; } }
				var a = A(); a.n = "a";
				var b = A(); b.n = "b";
				b.m = a.nombre;
				print b.m();`,
			want: "a",
		},
		{
			name: "una funcion adentro de un metodo ve this",
			source: `
				class A { f() { fun g() { return this.x; } return g; } }
				var a = A(); a.x = 7;
				print a.f()();`,
			want: "7",
		},
		{
			name: "init recibe los argumentos de la clase",
			source: `
				class Punto { init(x, y) { this.x = x; this.y = y; } }
				var p = Punto(1, 2);
				print p.x;
				print p.y;`,
			want: "1\n2",
		},
		{
			name:   "init sin parametros",
			source: "class A { init() { this.x = 0; } } print A().x;",
			want:   "0",
		},
		{
			name:   "init puede llamar a otros metodos",
			source: "class A { init() { this.x = this.doble(2); } doble(n) { return n * 2; } } print A().x;",
			want:   "4",
		},
		{
			name: "llamar a init directamente devuelve la instancia",
			source: `
				class Punto { init(x) { this.x = x; } }
				var p = Punto(1);
				print p.init(3) == p;
				print p.x;`,
			want: "true\n3",
		},
		{
			name: "un return vacio en init devuelve la instancia",
			source: `
				class A { init() { this.x = 1; return; this.x = 2; } }
				var a = A();
				print a.x;
				print a.init() == a;`,
			want: "1\ntrue",
		},
		{
			name:   "una subclase hereda los metodos",
			source: `class A { hola() { return "A"; } } class B < A {} print B().hola();`,
			want:   "A",
		},
		{
			name:   "se hereda a traves de varias clases",
			source: `class A { hola() { return "A"; } } class B < A {} class C < B {} print C().hola();`,
			want:   "A",
		},
		{
			name:   "un metodo de la subclase tapa al de la superclase",
			source: `class A { m() { return "A"; } } class B < A { m() { return "B"; } } print B().m();`,
			want:   "B",
		},
		{
			name: "super llama al metodo de la superclase",
			source: `
				class A { m() { return "A"; } }
				class B < A { m() { return super.m() + "B"; } }
				print B().m();`,
			want: "AB",
		},
		{
			name: "this en un metodo heredado es la instancia de la subclase",
			source: `
				class A { nombre() { return this.n; } }
				class B < A { init() { this.n = "b"; } }
				print B().nombre();`,
			want: "b",
		},
		{
			name: "init se hereda con su aridad",
			source: `
				class A { init(x) { this.x = x; } }
				class B < A {}
				print B(3).x;`,
			want: "3",
		},
		{
			name: "super.init inicializa la parte de la superclase",
			source: `
				class A { init(x) { this.x = x; } }
				class B < A { init(x, y) { super.init(x); this.y = y; } }
				var b = B(1, 2);
				print b.x + b.y;`,
			want: "3",
		},
		{
			name: "super depende de la clase donde se escribio el metodo",
			source: `
				class A { m() { return "A"; } }
				class B < A { m() { return "B"; } probar() { return super.m(); } }
				class C < B {}
				print C().probar();`,
			want: "A",
		},
		{
			name: "un metodo sacado con super queda atado a la instancia",
			source: `
				class A { m() { return this.x; } }
				class B < A { sacar() { return super.m; } }
				var b = B();
				b.x = 7;
				var f = b.sacar();
				print f();`,
			want: "7",
		},
		{
			name:   "defer corre al terminar la funcion, del ultimo al primero",
			source: "fun p(x) { print x; } fun f() { defer p(1); defer p(2); print 3; } f();",
			want:   "3\n2\n1",
		},
		{
			name:   "los argumentos se evaluan en el defer",
			source: "fun p(x) { print x; } fun f() { var x = 1; defer p(x); x = 2; } f();",
			want:   "1",
		},
		{
			name:   "una closure diferida ve los cambios posteriores",
			source: "fun f() { var x = 1; fun mostrar() { print x; } defer mostrar(); x = 2; } f();",
			want:   "2",
		},
		{
			name:   "defer corre despues de evaluar el return",
			source: `fun p(x) { print x; } fun f() { var x = 1; defer p("defer"); return x; } print f();`,
			want:   "defer\n1",
		},
		{
			name: "cada funcion corre sus propios defer",
			source: `
				fun p(x) { print x; }
				fun g() { defer p("g"); }
				fun f() { defer p("f"); g(); p("despues de g"); }
				f();`,
			want: "g\ndespues de g\nf",
		},
		{
			name:   "defer adentro de un for se acumula hasta que termina la funcion",
			source: "fun p(x) { print x; } fun f() { for (var i = 0; i < 3; i = i + 1) defer p(i); print \"fin\"; } f();",
			want:   "fin\n2\n1\n0",
		},
		{
			name:   "defer de un metodo",
			source: `class A { m() { print this.x; } } fun f() { var a = A(); a.x = "a"; defer a.m(); } f();`,
			want:   "a",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			eachBackend(t, test.source, func(t *testing.T, got result) {
				if got.exit != 0 {
					t.Fatalf("golox salió con %d: %s", got.exit, got.stderr)
				}
				if got.stdout != test.want {
					t.Errorf("salida\n got: %q\nwant: %q", got.stdout, test.want)
				}
			})
		})
	}
}

func TestInterpreterDeferConError(t *testing.T) {
	eachBackend(t, "fun p(x) { print x; } fun f() { defer p(1); 1 / 0; } f();", func(t *testing.T, got result) {
		if got.exit != exitRuntime {
			t.Errorf("salió con %d, se esperaba %d", got.exit, exitRuntime)
		}
		if got.stdout != "1" {
			t.Errorf("salida\n got: %q\nwant: %q", got.stdout, "1")
		}
	})
}
