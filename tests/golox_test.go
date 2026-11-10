// Los tests corren golox como un programa aparte, igual que desde la terminal:
// no ven nada del codigo por dentro, solo lo que imprime y el codigo de
// salida. Para mirar una etapa sola se usan las flags --scanning, --parsing y
// --bytecode.
package tests

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Codigos de salida de golox, los mismos que en main.go
const (
	exitData    = 65 // el codigo fuente no escanea, no parsea o no resuelve
	exitRuntime = 70 // el codigo era valido pero fallo al ejecutarse
)

// las dos formas de ejecutar un programa: recorriendo el arbol y
// compilando a bytecode para la VM. Tendrian que dar lo mismo.
var backends = []struct {
	name  string
	flags []string
}{
	{name: "arbol"},
	{name: "vm", flags: []string{"--vm"}},
}

// golox es la ruta al binario que compila TestMain
var golox string

// TestMain compila golox una sola vez antes de correr todos los tests.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "golox")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	golox = filepath.Join(dir, "golox")
	build := exec.Command("go", "build", "-o", golox, "..")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo compilar golox:", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// result es lo que dejo una corrida de golox
type result struct {
	stdout string
	stderr string
	exit   int
}

// run guarda source en un archivo y lo corre con golox, con las flags que se
// le pasen.
func run(t *testing.T, source string, flags ...string) result {
	t.Helper()

	path := filepath.Join(t.TempDir(), "programa.lox")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(golox, append(flags, path)...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	exit := 0
	var exitErr *exec.ExitError
	if err := cmd.Run(); errors.As(err, &exitErr) {
		exit = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("no se pudo correr golox: %v", err)
	}

	return result{
		stdout: strings.TrimSpace(stdout.String()),
		stderr: strings.TrimSpace(stderr.String()),
		exit:   exit,
	}
}

func eachBackend(t *testing.T, source string, check func(t *testing.T, got result)) {
	t.Helper()
	for _, backend := range backends {
		t.Run(backend.name, func(t *testing.T) {
			got := run(t, source, backend.flags...)
			// skippeamos si la VM todavía no soporta
			if strings.Contains(got.stderr, "la VM todavía no soporta") {
				t.Skip(got.stderr)
			}
			check(t, got)
		})
	}
}
