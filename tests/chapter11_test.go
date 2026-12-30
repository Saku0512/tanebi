package tests_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter11ConditionalBranches(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	sample := filepath.Join(root, "examples", "chapter-11", "sample.tbi")
	program := filepath.Join(t.TempDir(), "conditional")
	if result := runCommand(t, nil, tanebi, sample, "-o", program); result.exitCode != 0 {
		t.Fatalf("compile: %s", result.stderr)
	}
	for _, test := range []struct{ input, want string }{{"3\n", "positive\n"}, {"0\n", "non-positive\n"}, {"-2\n", "non-positive\n"}} {
		stdout, stderr, code := runProgram(t, program, []byte(test.input))
		if code != 0 || stdout != test.want || stderr != "" {
			t.Fatalf("input %q => %d %q %q", test.input, code, stdout, stderr)
		}
	}
}

func TestChapter11ObserverShowsControlFlow(t *testing.T) {
	root := repositoryRoot(t)
	cmd := exec.Command("go", "run", "./examples/chapter-11", filepath.Join(root, "examples", "chapter-11", "sample.tbi"))
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("observer: %v\n%s", err, output)
	}
	for _, want := range []string{"br i1", "if.then.", "if.else.", "if.end."} {
		if !strings.Contains(string(output), want) {
			t.Fatalf("IR lacks %q:\n%s", want, output)
		}
	}
}
