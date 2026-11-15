package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

// scanning, parsing y bytecode cortan el pipeline antes de ejecutar, para
// poder mirar que produjo cada etapa. vm ejecuta compilando a bytecode en vez
// de recorrer el arbol.
var (
	scanning = flag.Bool("scanning", false, "cortar después del scanner y mostrar los tokens")
	parsing  = flag.Bool("parsing", false, "cortar después del parser y mostrar el árbol")
	bytecode = flag.Bool("bytecode", false, "cortar después de compilar y mostrar el bytecode")
	vm       = flag.Bool("vm", false, "compilar a bytecode y ejecutar en la máquina virtual")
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
		fmt.Fprintln(os.Stderr, "uso: lox [--scanning | --parsing | --bytecode | --vm] [programa.lox]")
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

	err = run(NewInterpreter(), NewVirtualMachine(), string(source))
	if err == nil {
		return
	}

	fmt.Fprintln(os.Stderr, err)

	var scanErr *ScanError
	var parseErr *ParseError
	var resolveErr *ResolveError
	var compileErr *CompileError
	if errors.As(err, &scanErr) || errors.As(err, &parseErr) || errors.As(err, &resolveErr) || errors.As(err, &compileErr) {
		os.Exit(exitData)
	}
	os.Exit(exitRuntime)
}

// runPrompt es el REPL: ejecuta de a una linea, y un error no corta la sesion.
func runPrompt() {
	interpreter := NewInterpreter()
	machine := NewVirtualMachine()
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !input.Scan() {
			// Ctrl-D (o un error de lectura) termina la sesion
			fmt.Println()
			break
		}

		if err := run(interpreter, machine, input.Text()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}

	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error leyendo la entrada:", err)
		os.Exit(1)
	}
}

// run lleva un source por el pipeline completo, o hasta donde digan
// las flags. Se ejecuta con interpreter o con machine, segun --vm.
func run(interpreter *Interpreter, machine *VirtualMachine, source string) error {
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

	if !*vm && !*bytecode {
		return interpreter.Interpret(statements)
	}

	compiled, err := Compile(statements)
	if err != nil {
		return err
	}

	if *bytecode {
		fmt.Print(compiled)
		return nil
	}

	return machine.Run(compiled)
}

func printTokens(tokens []Token) {
	printed := make([]string, 0, len(tokens))
	for _, token := range tokens {
		printed = append(printed, token.String())
	}

	fmt.Println(strings.Join(printed, " "))
}
