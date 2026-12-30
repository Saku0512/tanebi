package tests_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter08ObserverPrintsVariableIR(t *testing.T) {
	root := repositoryRoot(t)
	sample := filepath.Join(root, "examples", "chapter-08", "sample.tbi")
	stdout, stderr, err := runChapter08Observer(root, sample)
	if err != nil {
		t.Fatalf("observer error = %v\nstderr:\n%s", err, stderr)
	}
	wants := []string{
		"%var.0 = alloca i32",
		"store i32 10, ptr %var.0",
		"load i32, ptr %var.0",
		"add i32",
		"store i32 %v1, ptr %var.0",
		"ret i32 %v2",
	}
	for _, want := range wants {
		if !strings.Contains(stdout, want) {
			t.Fatalf("observer output lacks %q:\n%s", want, stdout)
		}
	}
}

func TestChapter08CLICompilesVariablesToNativeProgram(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	sample := filepath.Join(root, "examples", "chapter-08", "sample.tbi")
	output := filepath.Join(t.TempDir(), "variables")
	result := runCommand(t, nil, tanebi, sample, "-o", output)
	if result.exitCode != 0 {
		t.Fatalf("tanebi exit = %d, want 0\nstderr:\n%s", result.exitCode, result.stderr)
	}
	assertExitCode(t, output, 30)
}

func TestChapter08UndeclaredVariableDiagnosticIsPositioned(t *testing.T) {
	root := repositoryRoot(t)
	invalid := filepath.Join(root, "examples", "chapter-08", "invalid.tbi")
	_, stderr, err := runChapter08Observer(root, invalid)
	if err == nil {
		t.Fatal("observer error = nil, want undeclared-variable error")
	}
	if !strings.Contains(stderr, invalid+`:2:12: semantic error: undeclared variable "missing"`) {
		t.Fatalf("stderr = %q, want positioned undeclared-variable diagnostic", stderr)
	}

	if _, err := os.Stat(filepath.Join(root, "examples", "chapter-08", "main.go")); err != nil {
		t.Fatalf("chapter 8 observer missing: %v", err)
	}
}

func runChapter08Observer(root string, sourcePath string) (stdout string, stderr string, err error) {
	cmd := exec.Command("go", "run", "./examples/chapter-08", sourcePath)
	cmd.Dir = root
	var stdoutBuilder strings.Builder
	var stderrBuilder strings.Builder
	cmd.Stdout = &stdoutBuilder
	cmd.Stderr = &stderrBuilder
	err = cmd.Run()
	return stdoutBuilder.String(), stderrBuilder.String(), err
}
