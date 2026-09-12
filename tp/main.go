package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"lyc/lox"
)

func main() {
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

// run escanea una linea y muestra sus tokens. Por ahora el interprete llega
// hasta aca. TODO: parser
func run(source string) {
	tokens, err := lox.NewScanner(source).Scan()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	printed := make([]string, 0, len(tokens))
	for _, token := range tokens {
		printed = append(printed, token.String())
	}

	fmt.Println(strings.Join(printed, " "))
}
