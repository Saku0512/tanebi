// Package lexer converts Tanebi source bytes into tokens.
package lexer

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

// Error describes the first lexical error in a source file.
type Error struct {
	Filename string
	Span     source.Span
	Position source.Position
	Message  string
}

// Error formats a compact positioned diagnostic.
func (err *Error) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", err.Filename, err.Position.Line, err.Position.Column, err.Message)
}

// Lex scans input from left to right and returns its complete token stream.
func Lex(filename string, input []byte) ([]token.Token, error) {
	if offset := invalidUTF8Offset(input); offset >= 0 {
		return nil, lexicalError(filename, input, source.Span{Start: offset, End: offset + 1}, "source is not valid UTF-8")
	}

	scanner := scanner{filename: filename, input: input}
	return scanner.scan()
}

type scanner struct {
	filename string
	input    []byte
	offset   int
}

func (scanner *scanner) scan() ([]token.Token, error) {
	tokens := make([]token.Token, 0)
	for {
		scanner.skipIgnored()
		if scanner.offset == len(scanner.input) {
			span := source.Span{Start: scanner.offset, End: scanner.offset}
			return append(tokens, token.Token{Kind: token.EOF, Span: span}), nil
		}

		start := scanner.offset
		current := scanner.input[start]
		switch {
		case isIdentifierStart(current):
			scanner.offset++
			for scanner.offset < len(scanner.input) && isIdentifierContinue(scanner.input[scanner.offset]) {
				scanner.offset++
			}
			literal := string(scanner.input[start:scanner.offset])
			tokens = append(tokens, scanner.makeToken(token.LookupIdentifier(literal), start))
		case isDigit(current):
			scanner.offset++
			for scanner.offset < len(scanner.input) && isDigit(scanner.input[scanner.offset]) {
				scanner.offset++
			}
			tokens = append(tokens, scanner.makeToken(token.Integer, start))
		case current == '"':
			stringToken, err := scanner.scanString(start)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, stringToken)
		default:
			kind, width, ok := scanner.symbol()
			if !ok {
				_, size := utf8.DecodeRune(scanner.input[start:])
				span := source.Span{Start: start, End: start + size}
				message := fmt.Sprintf("unexpected character %q", string(scanner.input[span.Start:span.End]))
				return nil, lexicalError(scanner.filename, scanner.input, span, message)
			}
			scanner.offset += width
			tokens = append(tokens, scanner.makeToken(kind, start))
		}
	}
}

func (scanner *scanner) scanString(start int) (token.Token, error) {
	var decoded strings.Builder
	scanner.offset++

	for scanner.offset < len(scanner.input) {
		current := scanner.input[scanner.offset]
		switch current {
		case '"':
			scanner.offset++
			result := scanner.makeToken(token.String, start)
			result.Decoded = decoded.String()
			return result, nil
		case '\n', '\r':
			span := source.Span{Start: scanner.offset, End: scanner.offset + 1}
			return token.Token{}, lexicalError(scanner.filename, scanner.input, span, "unescaped line break in string literal")
		case 0:
			span := source.Span{Start: scanner.offset, End: scanner.offset + 1}
			return token.Token{}, lexicalError(scanner.filename, scanner.input, span, "NUL is not allowed in a string literal")
		case '\\':
			escapeStart := scanner.offset
			scanner.offset++
			if scanner.offset == len(scanner.input) {
				span := source.Span{Start: escapeStart, End: scanner.offset}
				return token.Token{}, lexicalError(scanner.filename, scanner.input, span, "unterminated escape sequence in string literal")
			}

			escaped := scanner.input[scanner.offset]
			switch escaped {
			case 'n':
				decoded.WriteByte('\n')
			case 'r':
				decoded.WriteByte('\r')
			case 't':
				decoded.WriteByte('\t')
			case '\\':
				decoded.WriteByte('\\')
			case '"':
				decoded.WriteByte('"')
			case '\n', '\r':
				span := source.Span{Start: scanner.offset, End: scanner.offset + 1}
				return token.Token{}, lexicalError(scanner.filename, scanner.input, span, "unescaped line break in string literal")
			case 0:
				span := source.Span{Start: scanner.offset, End: scanner.offset + 1}
				return token.Token{}, lexicalError(scanner.filename, scanner.input, span, "NUL is not allowed in a string literal")
			default:
				_, escapedSize := utf8.DecodeRune(scanner.input[scanner.offset:])
				span := source.Span{Start: escapeStart, End: scanner.offset + escapedSize}
				message := fmt.Sprintf("unsupported escape sequence %q", string(scanner.input[span.Start:span.End]))
				return token.Token{}, lexicalError(scanner.filename, scanner.input, span, message)
			}
			scanner.offset++
		default:
			_, size := utf8.DecodeRune(scanner.input[scanner.offset:])
			decoded.Write(scanner.input[scanner.offset : scanner.offset+size])
			scanner.offset += size
		}
	}

	span := source.Span{Start: scanner.offset, End: scanner.offset}
	return token.Token{}, lexicalError(scanner.filename, scanner.input, span, "unterminated string literal")
}

func (scanner *scanner) skipIgnored() {
	for {
		for scanner.offset < len(scanner.input) && isWhitespace(scanner.input[scanner.offset]) {
			scanner.offset++
		}
		if scanner.offset+1 >= len(scanner.input) || scanner.input[scanner.offset] != '/' || scanner.input[scanner.offset+1] != '/' {
			return
		}
		scanner.offset += 2
		for scanner.offset < len(scanner.input) && scanner.input[scanner.offset] != '\n' && scanner.input[scanner.offset] != '\r' {
			scanner.offset++
		}
	}
}

func (scanner *scanner) symbol() (token.Kind, int, bool) {
	current := scanner.input[scanner.offset]
	nextIsEqual := scanner.offset+1 < len(scanner.input) && scanner.input[scanner.offset+1] == '='

	switch current {
	case '+':
		return token.Plus, 1, true
	case '-':
		return token.Minus, 1, true
	case '*':
		return token.Star, 1, true
	case '/':
		return token.Slash, 1, true
	case '%':
		return token.Percent, 1, true
	case '=':
		if nextIsEqual {
			return token.Equal, 2, true
		}
		return token.Assign, 1, true
	case '!':
		if nextIsEqual {
			return token.NotEqual, 2, true
		}
		return token.Bang, 1, true
	case '<':
		if nextIsEqual {
			return token.LessEqual, 2, true
		}
		return token.Less, 1, true
	case '>':
		if nextIsEqual {
			return token.GreaterEqual, 2, true
		}
		return token.Greater, 1, true
	case '(':
		return token.LeftParen, 1, true
	case ')':
		return token.RightParen, 1, true
	case '{':
		return token.LeftBrace, 1, true
	case '}':
		return token.RightBrace, 1, true
	case ':':
		return token.Colon, 1, true
	case ';':
		return token.Semicolon, 1, true
	case ',':
		return token.Comma, 1, true
	default:
		return 0, 0, false
	}
}

func (scanner *scanner) makeToken(kind token.Kind, start int) token.Token {
	return token.Token{
		Kind:    kind,
		Literal: string(scanner.input[start:scanner.offset]),
		Span:    source.Span{Start: start, End: scanner.offset},
	}
}

func lexicalError(filename string, input []byte, span source.Span, message string) *Error {
	position, positionErr := source.PositionAt(input, span.Start)
	if positionErr != nil {
		position = source.Position{Offset: span.Start, Line: 1, Column: 1}
	}
	return &Error{Filename: filename, Span: span, Position: position, Message: message}
}

func invalidUTF8Offset(input []byte) int {
	for offset := 0; offset < len(input); {
		r, size := utf8.DecodeRune(input[offset:])
		if r == utf8.RuneError && size == 1 {
			return offset
		}
		offset += size
	}
	return -1
}

func isIdentifierStart(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
}

func isIdentifierContinue(value byte) bool {
	return isIdentifierStart(value) || isDigit(value)
}

func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func isWhitespace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\n' || value == '\r'
}
