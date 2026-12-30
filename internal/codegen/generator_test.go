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
	langruntime "github.com/Saku0512/tanebi/internal/runtime"
	"github.com/Saku0512/tanebi/internal/semantic"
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
		"declare void @ml_arithmetic_error(i32) noreturn",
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
		"call void @ml_arithmetic_error(i32 1)",
		"arith.overflow:",
		"call void @ml_arithmetic_error(i32 2)",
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
	if err := toolchain.NewClang("clang").CompileWithRuntime(context.Background(), ir, langruntime.Source, outputPath); err != nil {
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
			var semanticError *semantic.Error
			if !errors.As(err, &semanticError) {
				t.Fatalf("error type = %T, want *semantic.Error", err)
			}
			input := "fn main(): int { return " + test.expression + "; }"
			offset := strings.Index(input, test.literal)
			wantSpan := source.Span{Start: offset, End: offset + len(test.literal)}
			if semanticError.Span != wantSpan {
				t.Fatalf("error span = %+v, want %+v", semanticError.Span, wantSpan)
			}
			if !strings.Contains(semanticError.Message, "32-bit") {
				t.Fatalf("error message = %q, want 32-bit cause", semanticError.Message)
			}
		})
	}
}

func TestGenerateVariableStorageAndReferences(t *testing.T) {
	ir, err := generateSource(t, `fn main(): int {
    let x: int = 10;
    x = x + 20;
    let y: int = x * 2;
    return y;
}`)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	wants := []string{
		"  %var.0 = alloca i32",
		"  %var.1 = alloca i32",
		"  store i32 10, ptr %var.0",
		"  %v0 = load i32, ptr %var.0",
		"  %v1 = add i32 %v0, 20",
		"  store i32 %v1, ptr %var.0",
		"  %v2 = load i32, ptr %var.0",
		"  %v3 = mul i32 %v2, 2",
		"  store i32 %v3, ptr %var.1",
		"  %v4 = load i32, ptr %var.1",
		"  ret i32 %v4",
	}
	for _, want := range wants {
		if !strings.Contains(ir, want) {
			t.Fatalf("generated IR lacks %q:\n%s", want, ir)
		}
	}
	if strings.Count(ir, "alloca i32") != 2 {
		t.Fatalf("alloca count = %d, want 2:\n%s", strings.Count(ir, "alloca i32"), ir)
	}
	if strings.Index(ir, "%var.1 = alloca") > strings.Index(ir, "store i32 10") {
		t.Fatalf("all allocas must precede executable stores:\n%s", ir)
	}
}

func TestGenerateVariableInitializerWithDivisionCompiles(t *testing.T) {
	ir, err := generateSource(t, `fn main(): int {
    let denominator: int = 5;
    let quotient: int = 100 / denominator;
    return quotient;
}`)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if strings.Index(ir, "%var.1 = alloca") > strings.Index(ir, "store i32 5") {
		t.Fatalf("allocas are not grouped at the top of entry:\n%s", ir)
	}
	outputPath := filepath.Join(t.TempDir(), "variable-division")
	if err := toolchain.NewClang("clang").CompileWithRuntime(context.Background(), ir, langruntime.Source, outputPath); err != nil {
		t.Fatalf("Compile() error = %v\nIR:\n%s", err, ir)
	}
	err = exec.Command(outputPath).Run()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 20 {
		t.Fatalf("program error = %v, want exit status 20", err)
	}
}

func TestGenerateBooleanStorageAndOperators(t *testing.T) {
	ir, err := generateSource(t, `fn main(): int {
    let flag: bool = 1 < 2;
    flag = !flag;
    let same: bool = flag == false;
    let numbersMatch: bool = 10 == 10;
    return 0;
}`)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	for _, want := range []string{
		"%var.0 = alloca i1",
		"%var.1 = alloca i1",
		"%var.2 = alloca i1",
		"icmp slt i32 1, 2",
		"store i1 %v0, ptr %var.0",
		"load i1, ptr %var.0",
		"xor i1 %v1, true",
		"icmp eq i1 %v3, 0",
		"icmp eq i32 10, 10",
	} {
		if !strings.Contains(ir, want) {
			t.Fatalf("generated IR lacks %q:\n%s", want, ir)
		}
	}
	outputPath := filepath.Join(t.TempDir(), "typed-variables")
	if err := toolchain.NewClang("clang").Compile(context.Background(), ir, outputPath); err != nil {
		t.Fatalf("Compile() error = %v\nIR:\n%s", err, ir)
	}
}

func TestGenerateStandardIOCallsAndStringConstants(t *testing.T) {
	ir, err := generateSource(t, `fn main(): int {
    print("Hi\n");
    let x: int = input();
    print(x);
    print(true);
    return 0;
}`)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	for _, want := range []string{
		`@.str.0 = private unnamed_addr constant [4 x i8] c"\48\69\0A\00"`,
		"declare void @ml_print_int(i32)",
		"declare void @ml_print_bool(i32)",
		"declare void @ml_print_string(ptr)",
		"declare i32 @ml_input_int()",
		"call void @ml_print_string(ptr @.str.0)",
		"call i32 @ml_input_int()",
		"call void @ml_print_int(i32",
		"zext i1 1 to i32",
		"call void @ml_print_bool(i32",
	} {
		if !strings.Contains(ir, want) {
			t.Fatalf("generated IR lacks %q:\n%s", want, ir)
		}
	}
}

func TestGenerateRejectsInvalidVariableResolution(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		marked      string
		wantMessage string
	}{
		{
			name:        "undeclared reference",
			source:      "fn main(): int { return missing; }",
			marked:      "missing",
			wantMessage: `undeclared variable "missing"`,
		},
		{
			name:        "assignment before declaration",
			source:      "fn main(): int { x = 1; let x: int = 2; return x; }",
			marked:      "x = 1",
			wantMessage: `undeclared variable "x"`,
		},
		{
			name:        "self reference",
			source:      "fn main(): int { let x: int = x; return x; }",
			marked:      "x; return",
			wantMessage: `undeclared variable "x"`,
		},
		{
			name:        "duplicate declaration",
			source:      "fn main(): int { let x: int = 1; x = 2; let x: int = 3; return x; }",
			marked:      "let x: int = 3",
			wantMessage: `duplicate variable "x"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := generateSource(t, test.source)
			if err == nil {
				t.Fatal("Generate() error = nil, want name resolution error")
			}
			var semanticError *semantic.Error
			if !errors.As(err, &semanticError) {
				t.Fatalf("error type = %T, want *semantic.Error", err)
			}
			if semanticError.Message != test.wantMessage {
				t.Fatalf("message = %q, want %q", semanticError.Message, test.wantMessage)
			}
			markedOffset := strings.Index(test.source, test.marked)
			if markedOffset < 0 {
				t.Fatalf("test marker %q not found", test.marked)
			}
			if test.name == "self reference" {
				markedOffset = strings.Index(test.source[markedOffset:], "x") + markedOffset
			}
			if test.name == "duplicate declaration" {
				markedOffset += len("let ")
			}
			wantSpan := source.Span{Start: markedOffset, End: markedOffset + 1}
			if test.name == "undeclared reference" {
				wantSpan.End = markedOffset + len("missing")
			}
			if semanticError.Span != wantSpan {
				t.Fatalf("span = %+v, want %+v", semanticError.Span, wantSpan)
			}
		})
	}
}

func generateExpression(t *testing.T, expression string) (string, error) {
	t.Helper()
	return generateSource(t, "fn main(): int { return "+expression+"; }")
}

func generateSource(t *testing.T, text string) (string, error) {
	t.Helper()
	input := []byte(text)
	tokens, err := lexer.Lex("expression.tbi", input)
	if err != nil {
		t.Fatalf("Lex() error = %v", err)
	}
	program, err := parser.Parse("expression.tbi", input, tokens)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	analysis, err := semantic.Analyze(program)
	if err != nil {
		return "", err
	}
	return codegen.Generate(program, analysis)
}
