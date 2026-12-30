// Package token defines the lexical units of Tanebi source code.
package token

import (
	"fmt"

	"github.com/Saku0512/tanebi/internal/source"
)

// Kind identifies a category of token.
type Kind uint8

const (
	EOF Kind = iota
	Identifier
	Integer
	String

	Fn
	Let
	Return
	If
	Else
	While
	IntType
	BoolType
	VoidType
	True
	False
	Print
	Input

	Plus
	Minus
	Star
	Slash
	Percent
	Assign
	Equal
	NotEqual
	Less
	LessEqual
	Greater
	GreaterEqual
	Bang

	LeftParen
	RightParen
	LeftBrace
	RightBrace
	Colon
	Semicolon
	Comma
)

var kindNames = [...]string{
	EOF:          "EOF",
	Identifier:   "Identifier",
	Integer:      "Integer",
	String:       "String",
	Fn:           "Fn",
	Let:          "Let",
	Return:       "Return",
	If:           "If",
	Else:         "Else",
	While:        "While",
	IntType:      "IntType",
	BoolType:     "BoolType",
	VoidType:     "VoidType",
	True:         "True",
	False:        "False",
	Print:        "Print",
	Input:        "Input",
	Plus:         "Plus",
	Minus:        "Minus",
	Star:         "Star",
	Slash:        "Slash",
	Percent:      "Percent",
	Assign:       "Assign",
	Equal:        "Equal",
	NotEqual:     "NotEqual",
	Less:         "Less",
	LessEqual:    "LessEqual",
	Greater:      "Greater",
	GreaterEqual: "GreaterEqual",
	Bang:         "Bang",
	LeftParen:    "LeftParen",
	RightParen:   "RightParen",
	LeftBrace:    "LeftBrace",
	RightBrace:   "RightBrace",
	Colon:        "Colon",
	Semicolon:    "Semicolon",
	Comma:        "Comma",
}

var keywords = map[string]Kind{
	"fn":     Fn,
	"let":    Let,
	"return": Return,
	"if":     If,
	"else":   Else,
	"while":  While,
	"int":    IntType,
	"bool":   BoolType,
	"void":   VoidType,
	"true":   True,
	"false":  False,
	"print":  Print,
	"input":  Input,
}

// Token records a token's kind, source spelling, decoded string value, and span.
type Token struct {
	Kind    Kind
	Literal string
	Decoded string
	Span    source.Span
}

// String returns the stable display name for a token kind.
func (kind Kind) String() string {
	if int(kind) < len(kindNames) && kindNames[kind] != "" {
		return kindNames[kind]
	}
	return fmt.Sprintf("Kind(%d)", kind)
}

// LookupIdentifier returns a keyword kind only for an exact keyword spelling.
func LookupIdentifier(literal string) Kind {
	if kind, ok := keywords[literal]; ok {
		return kind
	}
	return Identifier
}
