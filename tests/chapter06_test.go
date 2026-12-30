package tests_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter06ObserverPrintsAST(t *testing.T) {
	root := repositoryRoot(t)
	samplePath := filepath.Join(root, "examples", "chapter-06", "sample.tbi")
	stdout, stderr, err := runChapter06Observer(root, samplePath)
	if err != nil {
		t.Fatalf("observer error: %v\nstderr:\n%s", err, stderr)
	}
	if stderr != "" {
		t.Fatalf("observer stderr = %q, want empty", stderr)
	}

	want := "Program\n" +
		"└── Function main -> int\n" +
		"    └── Block\n" +
		"        └── Return\n" +
		"            └── Binary +\n" +
		"                ├── Integer 10\n" +
		"                └── Binary *\n" +
		"                    ├── Integer 20\n" +
		"                    └── Integer 3\n"
	if stdout != want {
		t.Fatalf("observer stdout =\n%s\nwant:\n%s", stdout, want)
	}
}

func TestChapter06ObserverReportsSyntaxError(t *testing.T) {
	root := repositoryRoot(t)
	inputPath := filepath.Join(root, "examples", "chapter-06", "invalid.tbi")
	_, stderr, err := runChapter06Observer(root, inputPath)
	if err == nil {
		t.Fatal("observer error = nil, want syntax failure")
	}
	if want := inputPath + ":3:1:"; !strings.Contains(stderr, want) {
		t.Fatalf("observer stderr = %q, want position %q", stderr, want)
	}
	if !strings.Contains(stderr, "expected ;") {
		t.Fatalf("observer stderr = %q, want semicolon expectation", stderr)
	}
}

func runChapter06Observer(root string, sourcePath string) (stdout string, stderr string, err error) {
	cmd := exec.Command("go", "run", "./examples/chapter-06", sourcePath)
	cmd.Dir = root
	var stdoutBuilder strings.Builder
	var stderrBuilder strings.Builder
	cmd.Stdout = &stdoutBuilder
	cmd.Stderr = &stderrBuilder
	err = cmd.Run()
	return stdoutBuilder.String(), stderrBuilder.String(), err
}
