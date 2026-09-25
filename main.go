package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// scanning y parsing cortan el pipeline antes de evaluar, para poder mirar
// que produjo cada etapa.
var (
	scanning = flag.Bool("scanning", false, "cortar después del scanner y mostrar los tokens")
	parsing  = flag.Bool("parsing", false, "cortar después del parser y mostrar el árbol")
)

func main() {
	flag.Parse()

	interpreter := NewInterpreter()
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !input.Scan() {
			// Ctrl-D (o un error de lectura) termina la sesion
			fmt.Println()
			break
		}

		run(interpreter, input.Text())
	}

	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error leyendo la entrada:", err)
		os.Exit(1)
	}
}

// run lleva una linea por el pipeline completo, o hasta donde digan las flags.
func run(interpreter *Interpreter, source string) {
	tokens, err := NewScanner(source).Scan()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	if *scanning {
		printTokens(tokens)
		return
	}

	// una linea vacia o con solo un comentario no tiene nada que mostrar
	if len(tokens) == 1 {
		return
	}

	tree, err := NewParser(tokens).Parse()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	if *parsing {
		fmt.Println(tree)
		return
	}

	value, err := interpreter.Evaluate(tree)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	fmt.Println(Stringify(value))
}

func printTokens(tokens []Token) {
	printed := make([]string, 0, len(tokens))
	for _, token := range tokens {
		printed = append(printed, token.String())
	}

	fmt.Println(strings.Join(printed, " "))
}
