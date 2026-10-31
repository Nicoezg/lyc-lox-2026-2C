package main

import (
	"fmt"
	"strconv"
	"unicode"
)

// ScanError describe un source que no se pudo tokenizar, junto con el lugar
// donde el scanner se trabo.
type ScanError struct {
	Line   int
	Msg    string
	Lexeme string
}

func (e *ScanError) Error() string {
	if e.Lexeme == "" {
		return fmt.Sprintf("[línea %d] %s", e.Line, e.Msg)
	}
	return fmt.Sprintf("[línea %d] %s: `%s`", e.Line, e.Msg, e.Lexeme)
}

// Scanner recorre el source caracter por caracter y va emitiendo tokens.
type Scanner struct {
	source  []rune
	tokens  []Token
	start   int // donde arranca el token que se esta armando
	current int // posicion de lectura
	line    int // numero de linea, para ubicar los errores
}

// NewScanner arma un Scanner listo para recorrer el source.
func NewScanner(source string) *Scanner {
	return &Scanner{
		source: []rune(source),
		line:   1,
	}
}

// Scan tokeniza el source entero de una pasada. Ante el primer error corta y
// lo devuelve, sin lista de tokens.
func (s *Scanner) Scan() ([]Token, error) {
	for !s.isAtEnd() {
		s.start = s.current

		if err := s.scanToken(); err != nil {
			return nil, err
		}
	}

	s.start = s.current
	s.addToken(EOF, nil)

	return s.tokens, nil
}

// scanToken decide a que token resuelve el caracter actual
func (s *Scanner) scanToken() error {
	c := s.advance()

	switch c {
	// el espaciado no genera token
	case ' ', '\r', '\t':

	case '\n':
		s.line++

	// simbolos que quedan resueltos con el primer caracter
	case '(':
		s.addToken(LEFT_PAREN, nil)
	case ')':
		s.addToken(RIGHT_PAREN, nil)
	case '{':
		s.addToken(LEFT_BRACE, nil)
	case '}':
		s.addToken(RIGHT_BRACE, nil)
	case ',':
		s.addToken(COMMA, nil)
	case '.':
		s.addToken(DOT, nil)
	case '+':
		s.addToken(PLUS, nil)
	case '-':
		s.addToken(MINUS, nil)
	case '*':
		s.addToken(STAR, nil)
	case ';':
		s.addToken(SEMICOLON, nil)
	case '%':
		s.addToken(PERCENT, nil)

	// la barra puede significar división o un comentario, según si viene sola o doble
	case '/':
		if s.match('/') {
			// el comentario llega hasta el fin de linea y no emite nada
			for !s.isAtEnd() && s.peek() != '\n' {
				s.advance()
			}
		} else {
			s.addToken(SLASH, nil)
		}

	// estos cuatro cambian de significado si los sigue un =
	case '!':
		s.addToken(s.ifMatch('=', BANG_EQUAL, BANG), nil)
	case '=':
		s.addToken(s.ifMatch('=', EQUAL_EQUAL, EQUAL), nil)
	case '<':
		s.addToken(s.ifMatch('=', LESS_EQUAL, LESS), nil)
	case '>':
		s.addToken(s.ifMatch('=', GREATER_EQUAL, GREATER), nil)

	// las comillas simples no cruzan saltos de linea; las dobles si
	case '\'':
		return s.scanString()

	case '"':
		return s.scanMultilineString()

	default:
		switch {
		case isDigit(c):
			return s.scanNumber()
		case isAlpha(c):
			s.scanIdentifier()
		default:
			// no se pudo resolver a un token, no pertenece al lenguaje
			return &ScanError{Line: s.line, Msg: "caracter inesperado", Lexeme: string(c)}
		}
	}

	return nil
}

// scanString lee una cadena entre comillas simples. Que no pueda cruzar un
// salto de linea es a proposito: asi una comilla olvidada se reporta en su
// propia linea, en vez de tragarse medio programa hasta la proxima comilla
// suelta.
func (s *Scanner) scanString() error {
	for !s.isAtEnd() && s.peek() != '\'' && s.peek() != '\n' {
		s.advance()
	}

	if s.isAtEnd() || s.peek() == '\n' {
		return &ScanError{Line: s.line, Msg: "cadena sin cerrar", Lexeme: s.lexeme()}
	}

	s.advance() // la comilla de cierre

	s.addToken(STRING, s.unquoted())
	return nil
}

// scanMultilineString lee una cadena entre comillas dobles, donde los saltos
// de linea son parte del valor.
func (s *Scanner) scanMultilineString() error {
	// si nunca cierra, el error tiene que apuntar a donde se abrio y no al
	// final del archivo
	opening := s.line

	for !s.isAtEnd() && s.peek() != '"' {
		if s.peek() == '\n' {
			s.line++
		}
		s.advance()
	}

	if s.isAtEnd() {
		return &ScanError{Line: opening, Msg: "cadena sin cerrar", Lexeme: s.lexeme()}
	}

	s.advance() // la comilla de cierre

	s.addToken(STRING, s.unquoted())
	return nil
}

// scanNumber lee un numero. Se consume los puntos de mas para poder
// mostrar "1.2.3" entero en el mensaje de error, en lugar de cortar en "1.2"
func (s *Scanner) scanNumber() error {
	dots := 0

	for !s.isAtEnd() && (isDigit(s.peek()) || s.peek() == '.') {
		if s.peek() == '.' {
			dots++
		}
		s.advance()
	}

	if dots > 1 {
		// Ej: 1.2.3
		return &ScanError{Line: s.line, Msg: "número inválido", Lexeme: s.lexeme()}
	}

	if s.previous() == '.' {
		// Ej: 1.
		return &ScanError{Line: s.line, Msg: "número inválido", Lexeme: s.lexeme()}
	}

	value, err := strconv.ParseFloat(s.lexeme(), 64)
	if err != nil {
		return &ScanError{Line: s.line, Msg: "número inválido", Lexeme: s.lexeme()}
	}

	s.addToken(NUMBER, value)
	return nil
}

// scanIdentifier junta la palabra completa antes de preguntar que es
func (s *Scanner) scanIdentifier() {
	for !s.isAtEnd() && isAlphaNumeric(s.peek()) {
		s.advance()
	}

	if keyword, isKeyword := keywords[s.lexeme()]; isKeyword {
		s.addToken(keyword, nil)
		return
	}

	s.addToken(IDENTIFIER, nil)
}

// lexeme arma el texto del token que se esta construyendo.
func (s *Scanner) lexeme() string {
	return string(s.source[s.start:s.current])
}

// unquoted es lexeme sin las comillas de apertura y cierre.
func (s *Scanner) unquoted() string {
	return string(s.source[s.start+1 : s.current-1])
}

// addToken da por cerrado el token en construccion y lo suma a la lista.
func (s *Scanner) addToken(tokenType TokenType, literal any) {
	s.tokens = append(s.tokens, Token{
		Type:    tokenType,
		Lexeme:  s.lexeme(),
		Literal: literal,
		Line:    s.line,
	})
}

// isAtEnd indica si ya no queda nada por leer.
func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}

// peek espia el proximo caracter sin moverse. Cuando no hay mas devuelve NUL
func (s *Scanner) peek() rune {
	if s.isAtEnd() {
		return '\x00'
	}
	return s.source[s.current]
}

// advance entrega el proximo caracter y deja el cursor detras de el.
func (s *Scanner) advance() rune {
	next := s.peek()
	s.current++
	return next
}

// previous es el ultimo caracter que entrego advance.
func (s *Scanner) previous() rune {
	return s.source[s.current-1]
}

// match avanza solo si el proximo caracter es el que se espera. Es la forma
// de decidir entre un token de uno y uno de dos caracteres.
func (s *Scanner) match(expected rune) bool {
	if s.peek() != expected {
		return false
	}

	s.advance()
	return true
}

// ifMatch elige el tipo de token segun lo que haya decidido match.
func (s *Scanner) ifMatch(expected rune, yes, no TokenType) TokenType {
	if s.match(expected) {
		return yes
	}
	return no
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func isAlpha(c rune) bool {
	return unicode.IsLetter(c) || c == '_'
}

func isAlphaNumeric(c rune) bool {
	return isAlpha(c) || isDigit(c)
}
