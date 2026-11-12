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
