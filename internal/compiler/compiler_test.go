package compiler_test

import (
	"context"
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
	if !strings.Contains(err.Error(), "range.tbi:2:12:") || !strings.Contains(err.Error(), "32-bit") {
		t.Fatalf("GenerateIR() error = %q, want positioned 32-bit diagnostic", err)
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
	if !strings.Contains(err.Error(), "typed.tbi:2:18: initializer type mismatch: expected int, got bool") {
		t.Fatalf("Compile() error = %q, want positioned type diagnostic", err)
	}
	if strings.Contains(err.Error(), "clang-must-not-run") {
		t.Fatalf("Compile() reached Clang after semantic failure: %v", err)
	}
}
