// Package source represents locations in Tanebi source code.
package source

import (
	"fmt"
	"unicode/utf8"
)

// Span is a half-open byte range [Start, End) in a source file.
type Span struct {
	Start int
	End   int
}

// Position is a 1-based line and Unicode-scalar column at a byte offset.
type Position struct {
	Offset int
	Line   int
	Column int
}

// PositionAt converts a byte offset into a source position.
func PositionAt(input []byte, offset int) (Position, error) {
	if offset < 0 || offset > len(input) {
		return Position{}, fmt.Errorf("source offset %d is outside [0, %d]", offset, len(input))
	}
	if !utf8.Valid(input[:offset]) {
		return Position{}, fmt.Errorf("source before offset %d is not valid UTF-8 or ends inside a rune", offset)
	}

	line := 1
	column := 1
	for current := 0; current < offset; {
		switch input[current] {
		case '\r':
			if current+1 < offset && input[current+1] == '\n' {
				line++
				column = 1
				current += 2
				continue
			}
			column++
			current++
		case '\n':
			line++
			column = 1
			current++
		default:
			_, size := utf8.DecodeRune(input[current:])
			column++
			current += size
		}
	}

	return Position{Offset: offset, Line: line, Column: column}, nil
}
