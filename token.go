package main

import "fmt"

// TokenType identifica que clase de token escaneamos.
type TokenType int

const (
	// tokens de un solo caracter
	LEFT_PAREN TokenType = iota
	RIGHT_PAREN
	LEFT_BRACE
	RIGHT_BRACE
	COMMA
	DOT
	MINUS
	PLUS
	SEMICOLON
	STAR
	PERCENT

	// el / es un token de un solo caracter, pero tambien puede abrir un
	// comentario cuando viene doble (//), y ahi el scanner lo descarta
	SLASH

	// tokens de uno o dos caracteres
	BANG
	BANG_EQUAL
	EQUAL
	EQUAL_EQUAL
	GREATER
	GREATER_EQUAL
	LESS
	LESS_EQUAL

	// literales
	IDENTIFIER
	STRING
	NUMBER

	// palabras reservadas
	AND
	CLASS
	DEFER
	ELSE
	FALSE
	FUN
	FOR
	IF
	NIL
	OR
	PRINT
	RETURN
	SUPER
	THIS
	TRUE
	VAR
	WHILE

	// fin de archivo
	EOF
)

var tokenNames = [...]string{
	LEFT_PAREN:    "LEFT_PAREN",
	RIGHT_PAREN:   "RIGHT_PAREN",
	LEFT_BRACE:    "LEFT_BRACE",
	RIGHT_BRACE:   "RIGHT_BRACE",
	COMMA:         "COMMA",
	DOT:           "DOT",
	MINUS:         "MINUS",
	PLUS:          "PLUS",
	SEMICOLON:     "SEMICOLON",
	STAR:          "STAR",
	PERCENT:       "PERCENT",
	SLASH:         "SLASH",
	BANG:          "BANG",
	BANG_EQUAL:    "BANG_EQUAL",
	EQUAL:         "EQUAL",
	EQUAL_EQUAL:   "EQUAL_EQUAL",
	GREATER:       "GREATER",
	GREATER_EQUAL: "GREATER_EQUAL",
	LESS:          "LESS",
	LESS_EQUAL:    "LESS_EQUAL",
	IDENTIFIER:    "IDENTIFIER",
	STRING:        "STRING",
	NUMBER:        "NUMBER",
	AND:           "AND",
	CLASS:         "CLASS",
	DEFER:         "DEFER",
	ELSE:          "ELSE",
	FALSE:         "FALSE",
	FUN:           "FUN",
	FOR:           "FOR",
	IF:            "IF",
	NIL:           "NIL",
	OR:            "OR",
	PRINT:         "PRINT",
	RETURN:        "RETURN",
	SUPER:         "SUPER",
	THIS:          "THIS",
	TRUE:          "TRUE",
	VAR:           "VAR",
	WHILE:         "WHILE",
	EOF:           "EOF",
}

func (t TokenType) String() string {
	if int(t) < 0 || int(t) >= len(tokenNames) {
		return fmt.Sprintf("TokenType(%d)", int(t))
	}
	return tokenNames[t]
}

// Token es el texto crudo acompañado de su significado.
type Token struct {
	Type   TokenType // que tipo de token es
	Lexeme string    // los caracteres en si, crudos
	// si es un literal, aprovechamos y nos guardamos directamente el valor al
	// que resuelve: float64 para numeros, string para cadenas, nil si no aplica
	Literal any
	Line    int // linea donde aparece, para poder dar errores mas especificos
}

func (t Token) String() string {
	if t.Type == IDENTIFIER {
		return fmt.Sprintf("%v<%s>", t.Type, t.Lexeme)
	}
	if t.Literal == nil {
		return t.Type.String()
	}
	return fmt.Sprintf("%v<%v>", t.Type, t.Literal)
}

// keywords son las palabras reservadas del lenguaje: si un identificador
// coincide con alguna de estas, no es un identificador.
var keywords = map[string]TokenType{
	"and":    AND,
	"class":  CLASS,
	"defer":  DEFER,
	"else":   ELSE,
	"false":  FALSE,
	"fun":    FUN,
	"for":    FOR,
	"if":     IF,
	"nil":    NIL,
	"or":     OR,
	"print":  PRINT,
	"return": RETURN,
	"super":  SUPER,
	"this":   THIS,
	"true":   TRUE,
	"var":    VAR,
	"while":  WHILE,
}
