package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// scanning corta el pipeline despues del scanner, para poder mirar los tokens
// sin que el parser opine.
var scanning = flag.Bool("scanning", false, "mostrar los tokens en vez del árbol")

func main() {
	flag.Parse()

	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !input.Scan() {
			// Ctrl-D (o un error de lectura) termina la sesion
			fmt.Println()
			break
		}

		run(input.Text())
	}

	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error leyendo la entrada:", err)
		os.Exit(1)
	}
}

// run lleva una linea por el pipeline hasta donde llegue el interprete. Por
// ahora eso es el arbol sintactico. TODO: evaluarlo
func run(source string) {
	tokens, err := NewScanner(source).Scan()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	if *scanning {
		printTokens(tokens)
		return
	}

	tree, err := NewParser(tokens).Parse()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	fmt.Println(tree)
}

func printTokens(tokens []Token) {
	printed := make([]string, 0, len(tokens))
	for _, token := range tokens {
		printed = append(printed, token.String())
	}

	fmt.Println(strings.Join(printed, " "))
}
