package tests

import (
	"strings"
	"testing"
)

func TestBytecodeListado(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "la precedencia queda en el orden de las instrucciones",
			source: "print 1 + 2 * 3;",
			want: `
0000 CONST 1
0003 CONST 2
0006 CONST 3
0009 MUL
0010 ADD
0011 PRINT`,
		},
		{
			name:   "unarios y parentesis",
			source: "print -(1 - 2) == !true;",
			want: `
0000 CONST 1
0003 CONST 2
0006 SUB
0007 NEG
0008 CONST true
0011 NOT
0012 EQ
0013 PRINT`,
		},
		{
			name:   "una expresion suelta descarta su valor",
			source: `"hola";`,
			want: `
0000 CONST "hola"
0003 POP`,
		},
		{
			name:   "globales",
			source: "var a; a = 1; print a;",
			want: `
0000 CONST nil
0003 DEFINE_GLOBAL a
0006 CONST 1
0009 SET_GLOBAL a
0012 POP
0013 GET_GLOBAL a
0016 PRINT`,
		},
		{
			name:   "las locales van por slot y se sacan de la pila al cerrar el bloque",
			source: "{ var a = 1; { var b = a; b = 2; print b; } print a; }",
			want: `
0000 CONST 1
0003 GET_LOCAL 0
0006 CONST 2
0009 SET_LOCAL 1
0012 POP
0013 GET_LOCAL 1
0016 PRINT
0017 POP
0018 GET_LOCAL 0
0021 PRINT
0022 POP`,
		},
		{
			name:   "if con else salta por encima de la rama que no corresponde",
			source: "if (true) print 1; else print 2;",
			want: `
0000 CONST true
0003 JUMP_IF_FALSE -> 0013
0006 CONST 1
0009 PRINT
0010 JUMP -> 0017
0013 CONST 2
0016 PRINT`,
		},
		{
			name:   "while vuelve a la condicion con un salto hacia atras",
			source: "var a = 1; while (a < 3) a = a + 1;",
			want: `
0000 CONST 1
0003 DEFINE_GLOBAL a
0006 GET_GLOBAL a
0009 CONST 3
0012 LT
0013 JUMP_IF_FALSE -> 0030
0016 GET_GLOBAL a
0019 CONST 1
0022 ADD
0023 SET_GLOBAL a
0026 POP
0027 JUMP -> 0006`,
		},
		{
			name:   "and y or dejan el operando si cortan",
			source: `print 1 and nil or "x";`,
			want: `
0000 CONST 1
0003 JUMP_IF_FALSE_OR_POP -> 0009
0006 CONST nil
0009 JUMP_IF_TRUE_OR_POP -> 0015
0012 CONST "x"
0015 PRINT`,
		},
		{
			name:   "cada funcion tiene su propio bytecode, con los parametros desde el slot 1",
			source: "fun suma(a, b) { return a + b; } print suma(1, 2);",
			want: `
0000 CLOSURE <fn suma>
0003 DEFINE_GLOBAL suma
0006 GET_GLOBAL suma
0009 CONST 1
0012 CONST 2
0015 CALL 2
0018 PRINT

<fn suma>
0000 GET_LOCAL 1
0003 GET_LOCAL 2
0006 ADD
0007 RETURN
0008 CONST nil
0011 RETURN`,
		},
		{
			name: "una variable capturada se lee por upvalue y se cierra al terminar su bloque",
			source: `
				fun f() {
					{
						var a = 1;
						fun g() { fun h() { return a; } return h; }
					}
				}`,
			want: `
0000 CLOSURE <fn f>
0003 DEFINE_GLOBAL f

<fn f>
0000 CONST 1
0003 CLOSURE <fn g>
0006 POP
0007 CLOSE_UPVALUE
0008 CONST nil
0011 RETURN

<fn g>
upvalue 0 = local 1
0000 CLOSURE <fn h>
0003 GET_LOCAL 1
0006 RETURN
0007 CONST nil
0010 RETURN

<fn h>
upvalue 0 = upvalue 0
0000 GET_UPVALUE 0
0003 RETURN
0004 CONST nil
0007 RETURN`,
		},
		{
			name:   "las propiedades se leen y se asignan por nombre sobre la instancia",
			source: "class A {} var a = A(); a.x = 1; print a.x;",
			want: `
0000 CLASS A
0003 DEFINE_GLOBAL A
0006 GET_GLOBAL A
0009 CALL 0
0012 DEFINE_GLOBAL a
0015 GET_GLOBAL a
0018 CONST 1
0021 SET_PROPERTY x
0024 POP
0025 GET_GLOBAL a
0028 GET_PROPERTY x
0031 PRINT`,
		},
		{
			name:   "los metodos se agregan a la clase y this es el slot 0",
			source: "class A { m() { return this; } }",
			want: `
0000 CLASS A
0003 DEFINE_GLOBAL A
0006 GET_GLOBAL A
0009 CLOSURE <fn m>
0012 METHOD m
0015 POP

<fn m>
0000 GET_LOCAL 0
0003 RETURN
0004 CONST nil
0007 RETURN`,
		},
		{
			name:   "init devuelve this al terminar y en un return vacio",
			source: "class A { init() { return; } }",
			want: `
0000 CLASS A
0003 DEFINE_GLOBAL A
0006 GET_GLOBAL A
0009 CLOSURE <fn init>
0012 METHOD init
0015 POP

<fn init>
0000 GET_LOCAL 0
0003 RETURN
0004 GET_LOCAL 0
0007 RETURN`,
		},
		{
			name:   "la superclase queda como una local super que los metodos capturan",
			source: "class A {} class B < A { m() { return super.m; } }",
			want: `
0000 CLASS A
0003 DEFINE_GLOBAL A
0006 CLASS B
0009 DEFINE_GLOBAL B
0012 GET_GLOBAL A
0015 GET_GLOBAL B
0018 INHERIT A
0021 GET_GLOBAL B
0024 CLOSURE <fn m>
0027 METHOD m
0030 POP
0031 CLOSE_UPVALUE

<fn m>
upvalue 0 = local 0
0000 GET_LOCAL 0
0003 GET_UPVALUE 0
0006 GET_SUPER m
0009 RETURN
0010 CONST nil
0013 RETURN`,
		},
		{
			name:   "defer evalua la funcion y los argumentos pero guarda la llamada",
			source: "fun f(g) { defer g(1); }",
			want: `
0000 CLOSURE <fn f>
0003 DEFINE_GLOBAL f

<fn f>
0000 GET_LOCAL 1
0003 CONST 1
0006 DEFER 1
0009 CONST nil
0012 RETURN`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, test.source, "--bytecode")
			if got.exit != 0 {
				t.Fatalf("golox --bytecode salió con %d: %s", got.exit, got.stderr)
			}
			if want := strings.TrimSpace(test.want); got.stdout != want {
				t.Errorf("golox --bytecode %q\n got:\n%s\nwant:\n%s", test.source, got.stdout, want)
			}
		})
	}
}

func TestBytecodeDemasiadasConstantes(t *testing.T) {
	source := "print " + strings.Repeat("1 + ", 70000) + "1;"
	if got := run(t, source, "--vm"); got.exit != exitData {
		t.Errorf("golox salió con %d, se esperaba %d", got.exit, exitData)
	}
}

func TestBytecodeSaltoDemasiadoLargo(t *testing.T) {
	source := "{ var a; if (true) {" + strings.Repeat(" a;", 20000) + " } }"
	if got := run(t, source, "--vm"); got.exit != exitData {
		t.Errorf("golox salió con %d, se esperaba %d", got.exit, exitData)
	}
}

func TestBytecodeRecursionInfinita(t *testing.T) {
	if got := run(t, "fun f() { f(); } f();", "--vm"); got.exit != exitRuntime {
		t.Errorf("golox salió con %d, se esperaba %d", got.exit, exitRuntime)
	}
}
