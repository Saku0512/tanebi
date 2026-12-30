package lexer_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

func TestLexKeywordsIdentifiersAndIntegers(t *testing.T) {
	input := []byte("fn let return if else while int bool void true false print input letter input_value _ 007")
	want := []token.Token{
		{Kind: token.Fn, Literal: "fn", Span: source.Span{Start: 0, End: 2}},
		{Kind: token.Let, Literal: "let", Span: source.Span{Start: 3, End: 6}},
		{Kind: token.Return, Literal: "return", Span: source.Span{Start: 7, End: 13}},
		{Kind: token.If, Literal: "if", Span: source.Span{Start: 14, End: 16}},
		{Kind: token.Else, Literal: "else", Span: source.Span{Start: 17, End: 21}},
		{Kind: token.While, Literal: "while", Span: source.Span{Start: 22, End: 27}},
		{Kind: token.IntType, Literal: "int", Span: source.Span{Start: 28, End: 31}},
		{Kind: token.BoolType, Literal: "bool", Span: source.Span{Start: 32, End: 36}},
		{Kind: token.VoidType, Literal: "void", Span: source.Span{Start: 37, End: 41}},
		{Kind: token.True, Literal: "true", Span: source.Span{Start: 42, End: 46}},
		{Kind: token.False, Literal: "false", Span: source.Span{Start: 47, End: 52}},
		{Kind: token.Print, Literal: "print", Span: source.Span{Start: 53, End: 58}},
		{Kind: token.Input, Literal: "input", Span: source.Span{Start: 59, End: 64}},
		{Kind: token.Identifier, Literal: "letter", Span: source.Span{Start: 65, End: 71}},
		{Kind: token.Identifier, Literal: "input_value", Span: source.Span{Start: 72, End: 83}},
		{Kind: token.Identifier, Literal: "_", Span: source.Span{Start: 84, End: 85}},
		{Kind: token.Integer, Literal: "007", Span: source.Span{Start: 86, End: 89}},
		{Kind: token.EOF, Span: source.Span{Start: 89, End: 89}},
	}

	assertLexes(t, input, want)
}

func TestLexOperatorsUseLongestMatch(t *testing.T) {
	input := []byte("+ - * / % = == != < <= > >= !")
	want := []token.Token{
		{Kind: token.Plus, Literal: "+", Span: source.Span{Start: 0, End: 1}},
		{Kind: token.Minus, Literal: "-", Span: source.Span{Start: 2, End: 3}},
		{Kind: token.Star, Literal: "*", Span: source.Span{Start: 4, End: 5}},
		{Kind: token.Slash, Literal: "/", Span: source.Span{Start: 6, End: 7}},
		{Kind: token.Percent, Literal: "%", Span: source.Span{Start: 8, End: 9}},
		{Kind: token.Assign, Literal: "=", Span: source.Span{Start: 10, End: 11}},
		{Kind: token.Equal, Literal: "==", Span: source.Span{Start: 12, End: 14}},
		{Kind: token.NotEqual, Literal: "!=", Span: source.Span{Start: 15, End: 17}},
		{Kind: token.Less, Literal: "<", Span: source.Span{Start: 18, End: 19}},
		{Kind: token.LessEqual, Literal: "<=", Span: source.Span{Start: 20, End: 22}},
		{Kind: token.Greater, Literal: ">", Span: source.Span{Start: 23, End: 24}},
		{Kind: token.GreaterEqual, Literal: ">=", Span: source.Span{Start: 25, End: 27}},
		{Kind: token.Bang, Literal: "!", Span: source.Span{Start: 28, End: 29}},
		{Kind: token.EOF, Span: source.Span{Start: 29, End: 29}},
	}

	assertLexes(t, input, want)
}

func TestLexDelimiters(t *testing.T) {
	input := []byte("(){}:;,")
	want := []token.Token{
		{Kind: token.LeftParen, Literal: "(", Span: source.Span{Start: 0, End: 1}},
		{Kind: token.RightParen, Literal: ")", Span: source.Span{Start: 1, End: 2}},
		{Kind: token.LeftBrace, Literal: "{", Span: source.Span{Start: 2, End: 3}},
		{Kind: token.RightBrace, Literal: "}", Span: source.Span{Start: 3, End: 4}},
		{Kind: token.Colon, Literal: ":", Span: source.Span{Start: 4, End: 5}},
		{Kind: token.Semicolon, Literal: ";", Span: source.Span{Start: 5, End: 6}},
		{Kind: token.Comma, Literal: ",", Span: source.Span{Start: 6, End: 7}},
		{Kind: token.EOF, Span: source.Span{Start: 7, End: 7}},
	}

	assertLexes(t, input, want)
}

func TestLexWhitespaceCommentsAndLineEndings(t *testing.T) {
	input := []byte(" \t// first\r\nlet// at eof")
	want := []token.Token{
		{Kind: token.Let, Literal: "let", Span: source.Span{Start: 12, End: 15}},
		{Kind: token.EOF, Span: source.Span{Start: 24, End: 24}},
	}

	assertLexes(t, input, want)
}

func TestLexRejectsInvalidUTF8AtOffendingByte(t *testing.T) {
	input := append([]byte("// 日\nlet "), 0xff)
	tokens, err := lexer.Lex("bad.tbi", input)
	if err == nil {
		t.Fatal("Lex() error = nil, want invalid UTF-8 error")
	}
	if tokens != nil {
		t.Fatalf("Lex() tokens = %v, want nil on error", tokens)
	}

	lexErr := requireLexError(t, err)
	if lexErr.Filename != "bad.tbi" {
		t.Errorf("Filename = %q, want bad.tbi", lexErr.Filename)
	}
	if lexErr.Span != (source.Span{Start: 11, End: 12}) {
		t.Errorf("Span = %+v, want [11, 12)", lexErr.Span)
	}
	if lexErr.Position != (source.Position{Offset: 11, Line: 2, Column: 5}) {
		t.Errorf("Position = %+v, want offset 11 line 2 column 5", lexErr.Position)
	}
	if !strings.Contains(lexErr.Message, "UTF-8") {
		t.Errorf("Message = %q, want UTF-8 cause", lexErr.Message)
	}
}

func TestLexRejectsUnexpectedRune(t *testing.T) {
	tokens, err := lexer.Lex("names.tbi", []byte("let 名前"))
	if err == nil {
		t.Fatal("Lex() error = nil, want unexpected rune error")
	}
	if tokens != nil {
		t.Fatalf("Lex() tokens = %v, want nil on error", tokens)
	}

	lexErr := requireLexError(t, err)
	if lexErr.Span != (source.Span{Start: 4, End: 7}) {
		t.Errorf("Span = %+v, want [4, 7)", lexErr.Span)
	}
	if lexErr.Position != (source.Position{Offset: 4, Line: 1, Column: 5}) {
		t.Errorf("Position = %+v, want offset 4 line 1 column 5", lexErr.Position)
	}
	if !strings.Contains(lexErr.Message, "unexpected character") {
		t.Errorf("Message = %q, want unexpected character cause", lexErr.Message)
	}
}

func TestLexStringLiteralPreservesSpellingAndDecodedValue(t *testing.T) {
	input := []byte(`"line\n\r\t\\\"" "" "日本語"`)
	want := []token.Token{
		{
			Kind:    token.String,
			Literal: `"line\n\r\t\\\""`,
			Decoded: "line\n\r\t\\\"",
			Span:    source.Span{Start: 0, End: 16},
		},
		{Kind: token.String, Literal: `""`, Span: source.Span{Start: 17, End: 19}},
		{
			Kind:    token.String,
			Literal: `"日本語"`,
			Decoded: "日本語",
			Span:    source.Span{Start: 20, End: 31},
		},
		{Kind: token.EOF, Span: source.Span{Start: 31, End: 31}},
	}

	assertLexes(t, input, want)

	position, err := source.PositionAt(input, 30)
	if err != nil {
		t.Fatalf("PositionAt() error: %v", err)
	}
	if position != (source.Position{Offset: 30, Line: 1, Column: 25}) {
		t.Fatalf("PositionAt(30) = %+v, want byte offset 30 at Unicode column 25", position)
	}
}

func TestLexRejectsMalformedString(t *testing.T) {
	tests := []struct {
		name        string
		input       []byte
		wantSpan    source.Span
		wantLine    int
		wantColumn  int
		wantMessage string
	}{
		{
			name:        "raw LF",
			input:       []byte("\"a\nb\""),
			wantSpan:    source.Span{Start: 2, End: 3},
			wantLine:    1,
			wantColumn:  3,
			wantMessage: "line break",
		},
		{
			name:        "raw CR",
			input:       []byte("\"a\rb\""),
			wantSpan:    source.Span{Start: 2, End: 3},
			wantLine:    1,
			wantColumn:  3,
			wantMessage: "line break",
		},
		{
			name:        "NUL",
			input:       []byte{'"', 'a', 0, '"'},
			wantSpan:    source.Span{Start: 2, End: 3},
			wantLine:    1,
			wantColumn:  3,
			wantMessage: "NUL",
		},
		{
			name:        "unsupported escape",
			input:       []byte(`"\x"`),
			wantSpan:    source.Span{Start: 1, End: 3},
			wantLine:    1,
			wantColumn:  2,
			wantMessage: "escape",
		},
		{
			name:        "unsupported multibyte escape",
			input:       []byte(`"\日"`),
			wantSpan:    source.Span{Start: 1, End: 5},
			wantLine:    1,
			wantColumn:  2,
			wantMessage: "escape",
		},
		{
			name:        "trailing backslash",
			input:       []byte{'"', 'a', '\\'},
			wantSpan:    source.Span{Start: 2, End: 3},
			wantLine:    1,
			wantColumn:  3,
			wantMessage: "escape",
		},
		{
			name:        "missing closing quote",
			input:       []byte(`"abc`),
			wantSpan:    source.Span{Start: 4, End: 4},
			wantLine:    1,
			wantColumn:  5,
			wantMessage: "unterminated",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokens, err := lexer.Lex("string.tbi", test.input)
			if err == nil {
				t.Fatal("Lex() error = nil, want malformed string error")
			}
			if tokens != nil {
				t.Fatalf("Lex() tokens = %v, want nil on error", tokens)
			}

			lexErr := requireLexError(t, err)
			if lexErr.Span != test.wantSpan {
				t.Errorf("Span = %+v, want %+v", lexErr.Span, test.wantSpan)
			}
			if lexErr.Position.Line != test.wantLine || lexErr.Position.Column != test.wantColumn {
				t.Errorf("Position = %+v, want line %d column %d", lexErr.Position, test.wantLine, test.wantColumn)
			}
			if !strings.Contains(lexErr.Message, test.wantMessage) {
				t.Errorf("Message = %q, want substring %q", lexErr.Message, test.wantMessage)
			}
		})
	}
}

func TestLexErrorPositionAfterUnicodeString(t *testing.T) {
	input := []byte("print(\"日本語\");\nlet @")
	_, err := lexer.Lex("unicode.tbi", input)
	if err == nil {
		t.Fatal("Lex() error = nil, want unexpected character error")
	}

	lexErr := requireLexError(t, err)
	if lexErr.Span != (source.Span{Start: 24, End: 25}) {
		t.Errorf("Span = %+v, want [24, 25)", lexErr.Span)
	}
	if lexErr.Position != (source.Position{Offset: 24, Line: 2, Column: 5}) {
		t.Errorf("Position = %+v, want offset 24 line 2 column 5", lexErr.Position)
	}
}

func FuzzLexTerminates(f *testing.F) {
	seeds := [][]byte{
		{},
		[]byte("fn main(): int {\r\nreturn 0;\r\n}"),
		[]byte(`"line\n\t\\\""`),
		[]byte(`"unterminated`),
		{0xff, 0xfe},
	}
	for value := 0; value <= 255; value++ {
		seeds = append(seeds, []byte{byte(value)})
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		_, _ = lexer.Lex("fuzz.tbi", input)
	})
}

func assertLexes(t *testing.T, input []byte, want []token.Token) {
	t.Helper()

	got, err := lexer.Lex("test.tbi", input)
	if err != nil {
		t.Fatalf("Lex() error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Lex() tokens mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func requireLexError(t *testing.T, err error) *lexer.Error {
	t.Helper()

	var lexErr *lexer.Error
	if !errors.As(err, &lexErr) {
		t.Fatalf("error type = %T, want *lexer.Error", err)
	}
	return lexErr
}
