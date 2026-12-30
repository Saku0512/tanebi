package diagnostic_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/diagnostic"
	"github.com/Saku0512/tanebi/internal/source"
)

func TestDiagnosticRendersUnicodeColumnsAndSpanWidth(t *testing.T) {
	input := []byte("fn main(): int {\n    変数 = true;\n}\n")
	start := strings.Index(string(input), "true")
	cause := errors.New("type mismatch")
	err := diagnostic.New(diagnostic.Semantic, "日本語.tbi", input, source.Span{Start: start, End: start + len("true")}, "expected int, got bool", cause)
	want := "日本語.tbi:2:10: semantic error: expected int, got bool\n" +
		"  |\n" +
		"2 |     変数 = true;\n" +
		"  |          ^^^^"
	if err.Error() != want {
		t.Fatalf("diagnostic =\n%s\nwant:\n%s", err, want)
	}
	if !errors.Is(err, cause) {
		t.Fatal("diagnostic does not unwrap its cause")
	}
}

func TestDiagnosticMarksEmptySpanAtEndOfFile(t *testing.T) {
	input := []byte("return 0")
	err := diagnostic.New(diagnostic.Syntax, "main.tbi", input, source.Span{Start: len(input), End: len(input)}, "expected ;", errors.New("syntax"))
	if !strings.Contains(err.Error(), "main.tbi:1:9: syntax error: expected ;") || !strings.HasSuffix(err.Error(), "        ^") {
		t.Fatalf("diagnostic = %q", err)
	}
}
