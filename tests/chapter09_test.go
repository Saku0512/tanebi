package tests_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter09ObserverPrintsTypedExpressionsAndSymbols(t *testing.T) {
	root := repositoryRoot(t)
	sample := filepath.Join(root, "examples", "chapter-09", "sample.tbi")
	stdout, stderr, err := runChapter09Observer(root, sample)
	if err != nil {
		t.Fatalf("observer error = %v\nstderr:\n%s", err, stderr)
	}
	for _, want := range []string{
		"AST\nProgram",
		"Let positive: bool",
		"Symbols\n#1 x: int",
		"#2 positive: bool",
		"#3 same: bool",
		"Expression types",
		"Binary >: bool",
		"Identifier positive: bool -> #2",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("observer output lacks %q:\n%s", want, stdout)
		}
	}
}

func TestChapter09CLICompilesTypedProgram(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	sample := filepath.Join(root, "examples", "chapter-09", "sample.tbi")
	output := filepath.Join(t.TempDir(), "typed-program")
	result := runCommand(t, nil, tanebi, sample, "-o", output)
	if result.exitCode != 0 {
		t.Fatalf("tanebi exit = %d, want 0\nstderr:\n%s", result.exitCode, result.stderr)
	}
	assertExitCode(t, output, 30)
}

func TestChapter09ObserverReportsPositionedTypeError(t *testing.T) {
	root := repositoryRoot(t)
	invalid := filepath.Join(root, "examples", "chapter-09", "invalid.tbi")
	_, stderr, err := runChapter09Observer(root, invalid)
	if err == nil {
		t.Fatal("observer error = nil, want type error")
	}
	want := invalid + ":2:18: initializer type mismatch: expected int, got bool"
	if !strings.Contains(stderr, want) {
		t.Fatalf("stderr = %q, want %q", stderr, want)
	}
}

func runChapter09Observer(root string, sourcePath string) (stdout string, stderr string, err error) {
	cmd := exec.Command("go", "run", "./examples/chapter-09", sourcePath)
	cmd.Dir = root
	var stdoutBuilder strings.Builder
	var stderrBuilder strings.Builder
	cmd.Stdout = &stdoutBuilder
	cmd.Stderr = &stderrBuilder
	err = cmd.Run()
	return stdoutBuilder.String(), stderrBuilder.String(), err
}
