package codegen_test

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/toolchain"
)

func TestGenerateArithmeticModule(t *testing.T) {
	ir, err := generateExpression(t, "(10 + 20) * 3 - -4")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	wants := []string{
		`; Target selected by Clang`,
		"define i32 @main() {",
		"entry:",
		"  %v0 = add i32 10, 20",
		"  %v1 = mul i32 %v0, 3",
		"  %v2 = sub i32 0, 4",
		"  %v3 = sub i32 %v1, %v2",
		"  ret i32 %v3",
	}
	for _, want := range wants {
		if !strings.Contains(ir, want) {
			t.Fatalf("generated IR lacks %q:\n%s", want, ir)
		}
	}
	if strings.Contains(ir, " nsw ") || strings.Contains(ir, " nuw ") {
		t.Fatalf("generated wrapping arithmetic contains overflow flags:\n%s", ir)
	}
}

func TestGenerateGuardsDivisionAndRemainder(t *testing.T) {
	ir, err := generateExpression(t, "(100 / 5) % 7")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	wants := []string{
		"declare void @exit(i32) noreturn",
		"%v0 = icmp eq i32 5, 0",
		"br i1 %v0, label %arith.error, label %arith.check.0",
		"arith.check.0:",
		"icmp eq i32 100, -2147483648",
		"icmp eq i32 5, -1",
		"label %arith.ok.0",
		"arith.ok.0:",
		"sdiv i32 100, 5",
		"br i1 %v5, label %arith.error, label %arith.check.1",
		"arith.check.1:",
		"label %arith.ok.1",
		"arith.ok.1:",
		"srem i32 %v4, 7",
		"arith.error:",
		"call void @exit(i32 1)",
		"unreachable",
	}
	for _, want := range wants {
		if !strings.Contains(ir, want) {
			t.Fatalf("generated IR lacks %q:\n%s", want, ir)
		}
	}
	if strings.Index(ir, "sdiv i32") < strings.Index(ir, "arith.ok.0:") {
		t.Fatalf("sdiv is not dominated by arith.ok.0:\n%s", ir)
	}
	if strings.Index(ir, "srem i32") < strings.Index(ir, "arith.ok.1:") {
		t.Fatalf("srem is not dominated by arith.ok.1:\n%s", ir)
	}
}

func TestGeneratedArithmeticIRCompilesWithClang(t *testing.T) {
	ir, err := generateExpression(t, "(100 / 5) % 7")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	outputPath := filepath.Join(t.TempDir(), "arithmetic-program")
	if err := toolchain.NewClang("clang").Compile(context.Background(), ir, outputPath); err != nil {
		t.Fatalf("Compile() error = %v\nIR:\n%s", err, ir)
	}
	err = exec.Command(outputPath).Run()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 6 {
		t.Fatalf("program error = %v, want exit status 6", err)
	}
}

func TestGenerateIntegerLiteralBoundaries(t *testing.T) {
	hundredDigits := strings.Repeat("9", 100)
	tests := []struct {
		name       string
		expression string
		wantIR     string
		wantError  bool
		literal    string
	}{
		{name: "maximum", expression: "2147483647", wantIR: "ret i32 2147483647"},
		{name: "minimum", expression: "-2147483648", wantIR: "ret i32 -2147483648"},
		{name: "positive overflow", expression: "2147483648", wantError: true, literal: "2147483648"},
		{name: "parenthesized minimum magnitude", expression: "-(2147483648)", wantError: true, literal: "2147483648"},
		{name: "negative overflow", expression: "-2147483649", wantError: true, literal: "2147483649"},
		{name: "host independent huge literal", expression: hundredDigits, wantError: true, literal: hundredDigits},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ir, err := generateExpression(t, test.expression)
			if !test.wantError {
				if err != nil {
					t.Fatalf("Generate() error = %v", err)
				}
				if !strings.Contains(ir, test.wantIR) {
					t.Fatalf("generated IR lacks %q:\n%s", test.wantIR, ir)
				}
				return
			}

			if err == nil {
				t.Fatalf("Generate() error = nil, want range error; IR:\n%s", ir)
			}
			var generateError *codegen.Error
			if !errors.As(err, &generateError) {
				t.Fatalf("error type = %T, want *codegen.Error", err)
			}
			input := "fn main(): int { return " + test.expression + "; }"
			offset := strings.Index(input, test.literal)
			wantSpan := source.Span{Start: offset, End: offset + len(test.literal)}
			if generateError.Span != wantSpan {
				t.Fatalf("error span = %+v, want %+v", generateError.Span, wantSpan)
			}
			if !strings.Contains(generateError.Message, "32-bit") {
				t.Fatalf("error message = %q, want 32-bit cause", generateError.Message)
			}
		})
	}
}

func generateExpression(t *testing.T, expression string) (string, error) {
	t.Helper()
	input := []byte("fn main(): int { return " + expression + "; }")
	tokens, err := lexer.Lex("expression.tbi", input)
	if err != nil {
		t.Fatalf("Lex() error = %v", err)
	}
	program, err := parser.Parse("expression.tbi", input, tokens)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return codegen.Generate(program)
}
