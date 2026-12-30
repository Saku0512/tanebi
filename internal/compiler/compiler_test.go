package compiler_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/compiler"
)

func TestGenerateIRConnectsFrontendAndCodegen(t *testing.T) {
	input := []byte("fn main(): int { return 10 + 20 * 3; }")
	ir, err := compiler.GenerateIR("main.tbi", input)
	if err != nil {
		t.Fatalf("GenerateIR() error = %v", err)
	}
	for _, want := range []string{"mul i32 20, 3", "add i32 10, %v0", "ret i32 %v1"} {
		if !strings.Contains(ir, want) {
			t.Fatalf("IR lacks %q:\n%s", want, ir)
		}
	}
}

func TestGenerateIRPositionsIntegerRangeError(t *testing.T) {
	input := []byte("fn main(): int {\n    return 2147483648;\n}\n")
	_, err := compiler.GenerateIR("range.tbi", input)
	if err == nil {
		t.Fatal("GenerateIR() error = nil, want range error")
	}
	if !strings.Contains(err.Error(), "range.tbi:2:12: semantic error:") || !strings.Contains(err.Error(), "32-bit") {
		t.Fatalf("GenerateIR() error = %q, want positioned 32-bit diagnostic", err)
	}
	if !strings.Contains(err.Error(), "2 |     return 2147483648;") || !strings.Contains(err.Error(), "|            ^^^^^^^^^^") {
		t.Fatalf("GenerateIR() error = %q, want source excerpt and underline", err)
	}
}

func TestGenerateIRLabelsFrontendDiagnosticStages(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		stage   string
		excerpt string
	}{
		{name: "lexical", input: "fn main(): int { return @; }", stage: "lexical error", excerpt: "return @;"},
		{name: "syntax", input: "fn main(): int { return 0 }", stage: "syntax error", excerpt: "return 0 }"},
		{name: "semantic", input: "fn main(): int { return true; }", stage: "semantic error", excerpt: "return true;"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := compiler.GenerateIR("broken.tbi", []byte(test.input))
			if err == nil {
				t.Fatal("GenerateIR() error = nil")
			}
			if !strings.Contains(err.Error(), test.stage) || !strings.Contains(err.Error(), test.excerpt) || !strings.Contains(err.Error(), "^") {
				t.Fatalf("GenerateIR() error = %q", err)
			}
		})
	}
}

func TestEmitIRAtomicallyPreservesExistingOutputOnFailure(t *testing.T) {
	output := filepath.Join(t.TempDir(), "main.ll")
	want := []byte("known-good-ir")
	if err := os.WriteFile(output, want, 0o600); err != nil {
		t.Fatal(err)
	}
	err := compiler.EmitIR("broken.tbi", []byte("fn main(): int { return true; }"), output)
	if err == nil {
		t.Fatal("EmitIR() error = nil")
	}
	got, readErr := os.ReadFile(output)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != string(want) {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestCompileStopsBeforeClangOnFrontendFailure(t *testing.T) {
	compiler := compiler.New("clang-must-not-run")
	input := []byte("fn main(): int { return 1 }")
	err := compiler.Compile(context.Background(), "broken.tbi", input, filepath.Join(t.TempDir(), "program"))
	if err == nil {
		t.Fatal("Compile() error = nil, want syntax error")
	}
	if !strings.Contains(err.Error(), "expected ;") {
		t.Fatalf("Compile() error = %q, want parser cause", err)
	}
	if strings.Contains(err.Error(), "clang-must-not-run") {
		t.Fatalf("Compile() reached Clang after frontend failure: %v", err)
	}
}

func TestCompileStopsBeforeCodegenAndClangOnSemanticFailure(t *testing.T) {
	compiler := compiler.New("clang-must-not-run")
	input := []byte("fn main(): int {\n    let x: int = true;\n    return x;\n}\n")
	err := compiler.Compile(context.Background(), "typed.tbi", input, filepath.Join(t.TempDir(), "program"))
	if err == nil {
		t.Fatal("Compile() error = nil, want semantic error")
	}
	if !strings.Contains(err.Error(), "typed.tbi:2:18: semantic error: initializer type mismatch: expected int, got bool") {
		t.Fatalf("Compile() error = %q, want positioned type diagnostic", err)
	}
	if strings.Contains(err.Error(), "clang-must-not-run") {
		t.Fatalf("Compile() reached Clang after semantic failure: %v", err)
	}
}
