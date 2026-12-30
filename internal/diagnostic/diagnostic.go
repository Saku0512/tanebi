// Package diagnostic renders source-spanned compiler errors for people.
package diagnostic

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Saku0512/tanebi/internal/source"
)

// Stage identifies the compiler phase that rejected the source.
type Stage string

const (
	Lexical  Stage = "lexical"
	Syntax   Stage = "syntax"
	Semantic Stage = "semantic"
	Codegen  Stage = "code generation"
)

// Error is one compiler diagnostic with its source context.
type Error struct {
	Stage    Stage
	Filename string
	Input    []byte
	Span     source.Span
	Position source.Position
	Message  string
	Cause    error
}

// New constructs a source diagnostic and computes its 1-based position.
func New(stage Stage, filename string, input []byte, span source.Span, message string, cause error) error {
	position, err := source.PositionAt(input, span.Start)
	if err != nil {
		return fmt.Errorf("position %s diagnostic: %w", stage, cause)
	}
	return &Error{Stage: stage, Filename: filename, Input: input, Span: span, Position: position, Message: message, Cause: cause}
}

// Error renders a compact location followed by the source line and underline.
func (err *Error) Error() string {
	line, prefix, width := excerpt(err.Input, err.Span)
	return fmt.Sprintf(
		"%s:%d:%d: %s error: %s\n  |\n%d | %s\n  | %s%s",
		err.Filename,
		err.Position.Line,
		err.Position.Column,
		err.Stage,
		err.Message,
		err.Position.Line,
		line,
		prefix,
		strings.Repeat("^", width),
	)
}

// Unwrap preserves the phase-specific error for errors.As and errors.Is.
func (err *Error) Unwrap() error { return err.Cause }

func excerpt(input []byte, span source.Span) (line string, prefix string, width int) {
	start := span.Start
	if start < 0 {
		start = 0
	}
	if start > len(input) {
		start = len(input)
	}
	lineStart := 0
	if newline := strings.LastIndexByte(string(input[:start]), '\n'); newline >= 0 {
		lineStart = newline + 1
	}
	lineEnd := len(input)
	if newline := strings.IndexByte(string(input[start:]), '\n'); newline >= 0 {
		lineEnd = start + newline
	}
	if lineEnd > lineStart && input[lineEnd-1] == '\r' {
		lineEnd--
	}

	lineBytes := input[lineStart:lineEnd]
	prefixBytes := input[lineStart:start]
	var spaces strings.Builder
	for _, current := range strings.ToValidUTF8(string(prefixBytes), "�") {
		if current == '\t' {
			spaces.WriteRune('\t')
		} else {
			spaces.WriteByte(' ')
		}
	}

	end := span.End
	if end < start {
		end = start
	}
	if end > lineEnd {
		end = lineEnd
	}
	width = utf8.RuneCount(input[start:end])
	if width < 1 {
		width = 1
	}
	return strings.ToValidUTF8(string(lineBytes), "�"), spaces.String(), width
}
