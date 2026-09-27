package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

// scanning y parsing cortan el pipeline antes de ejecutar, para poder mirar
// que produjo cada etapa.
var (
	scanning = flag.Bool("scanning", false, "cortar después del scanner y mostrar los tokens")
	parsing  = flag.Bool("parsing", false, "cortar después del parser y mostrar el árbol")
)

// Codigos de salida al correr un archivo
const (
	exitUsage   = 64 // argumentos mal pasados
	exitData    = 65 // el codigo fuente no escanea, no parsea o no resuelve
	exitNoInput = 66 // no se pudo leer el archivo
	exitRuntime = 70 // el codigo era valido pero fallo al ejecutarse
)

func main() {
	flag.Parse()

	switch flag.NArg() {
	case 0:
		runPrompt()
	case 1:
		runFile(flag.Arg(0))
	default:
		fmt.Fprintln(os.Stderr, "uso: lox [--scanning | --parsing] [programa.lox]")
		os.Exit(exitUsage)
	}
}

// runFile ejecuta un archivo entero de una sola vez
func runFile(path string) {
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitNoInput)
	}

	err = run(NewInterpreter(), string(source))
	if err == nil {
		return
	}

	fmt.Fprintln(os.Stderr, err)

	var scanErr *ScanError
	var parseErr *ParseError
	var resolveErr *ResolveError
	if errors.As(err, &scanErr) || errors.As(err, &parseErr) || errors.As(err, &resolveErr) {
		os.Exit(exitData)
	}
	os.Exit(exitRuntime)
}

// runPrompt es el REPL: ejecuta de a una linea, y un error no corta la sesion.
func runPrompt() {
	interpreter := NewInterpreter()
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !input.Scan() {
			// Ctrl-D (o un error de lectura) termina la sesion
			fmt.Println()
			break
		}

		if err := run(interpreter, input.Text()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}

	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error leyendo la entrada:", err)
		os.Exit(1)
	}
}

// run lleva un source por el pipeline completo, o hasta donde digan
// las flags.
func run(interpreter *Interpreter, source string) error {
	tokens, err := NewScanner(source).Scan()
	if err != nil {
		return err
	}

	if *scanning {
		printTokens(tokens)
		return nil
	}

	statements, err := NewParser(tokens).Parse()
	if err != nil {
		return err
	}

	if *parsing {
		for _, statement := range statements {
			fmt.Println(statement)
		}
		return nil
	}

	if err := NewResolver(interpreter).Resolve(statements); err != nil {
		return err
	}

	return interpreter.Interpret(statements)
}

func printTokens(tokens []Token) {
	printed := make([]string, 0, len(tokens))
	for _, token := range tokens {
		printed = append(printed, token.String())
	}

	fmt.Println(strings.Join(printed, " "))
}
