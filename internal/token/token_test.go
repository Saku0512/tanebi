package token_test

import (
	"testing"

	"github.com/Saku0512/tanebi/internal/token"
)

func TestLookupIdentifierRequiresWholeKeyword(t *testing.T) {
	tests := []struct {
		literal string
		want    token.Kind
	}{
		{literal: "fn", want: token.Fn},
		{literal: "let", want: token.Let},
		{literal: "return", want: token.Return},
		{literal: "if", want: token.If},
		{literal: "else", want: token.Else},
		{literal: "while", want: token.While},
		{literal: "int", want: token.IntType},
		{literal: "bool", want: token.BoolType},
		{literal: "void", want: token.VoidType},
		{literal: "true", want: token.True},
		{literal: "false", want: token.False},
		{literal: "print", want: token.Print},
		{literal: "input", want: token.Input},
		{literal: "letter", want: token.Identifier},
		{literal: "input_value", want: token.Identifier},
		{literal: "_", want: token.Identifier},
	}

	for _, test := range tests {
		t.Run(test.literal, func(t *testing.T) {
			if got := token.LookupIdentifier(test.literal); got != test.want {
				t.Fatalf("LookupIdentifier(%q) = %s, want %s", test.literal, got, test.want)
			}
		})
	}
}

func TestKindStringIsStableForDisplay(t *testing.T) {
	tests := []struct {
		kind token.Kind
		want string
	}{
		{kind: token.EOF, want: "EOF"},
		{kind: token.Identifier, want: "Identifier"},
		{kind: token.Integer, want: "Integer"},
		{kind: token.String, want: "String"},
		{kind: token.Let, want: "Let"},
		{kind: token.Equal, want: "Equal"},
		{kind: token.LeftBrace, want: "LeftBrace"},
		{kind: token.Kind(255), want: "Kind(255)"},
	}

	for _, test := range tests {
		if got := test.kind.String(); got != test.want {
			t.Errorf("Kind(%d).String() = %q, want %q", test.kind, got, test.want)
		}
	}
}
