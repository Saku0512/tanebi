package tests_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter07ObserverPrintsGeneratedIR(t *testing.T) {
	root := repositoryRoot(t)
	samplePath := filepath.Join(root, "examples", "chapter-07", "sample.tbi")
	stdout, stderr, err := runChapter07Observer(root, samplePath)
	if err != nil {
		t.Fatalf("observer error: %v\nstderr:\n%s", err, stderr)
	}
	if stderr != "" {
		t.Fatalf("observer stderr = %q, want empty", stderr)
	}
	for _, want := range []string{
		`; Target selected by Clang`,
		"define i32 @main()",
		"add i32 10, 20",
		"mul i32",
		"icmp eq i32 2, 0",
		"sdiv i32 4, 2",
		"ret i32",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("observer output lacks %q:\n%s", want, stdout)
		}
	}
}

func TestChapter07ObserverReportsPositionedIntegerError(t *testing.T) {
	root := repositoryRoot(t)
	sourcePath := filepath.Join(t.TempDir(), "range.tbi")
	input := []byte("fn main(): int {\n    return 2147483648;\n}\n")
	if err := os.WriteFile(sourcePath, input, 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
	_, stderr, err := runChapter07Observer(root, sourcePath)
	if err == nil {
		t.Fatal("observer error = nil, want range failure")
	}
	if want := sourcePath + ":2:12:"; !strings.Contains(stderr, want) {
		t.Fatalf("observer stderr = %q, want position %q", stderr, want)
	}
	if !strings.Contains(stderr, "32-bit") {
		t.Fatalf("observer stderr = %q, want range cause", stderr)
	}
}

func runChapter07Observer(root string, sourcePath string) (stdout string, stderr string, err error) {
	cmd := exec.Command("go", "run", "./examples/chapter-07", sourcePath)
	cmd.Dir = root
	var stdoutBuilder strings.Builder
	var stderrBuilder strings.Builder
	cmd.Stdout = &stdoutBuilder
	cmd.Stderr = &stderrBuilder
	err = cmd.Run()
	return stdoutBuilder.String(), stderrBuilder.String(), err
}
