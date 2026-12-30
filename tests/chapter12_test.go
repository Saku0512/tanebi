package tests_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter12LoopRunsAndEmitsBackEdge(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	sample := filepath.Join(root, "examples", "chapter-12", "sample.tbi")
	program := filepath.Join(t.TempDir(), "loop")
	if result := runCommand(t, nil, tanebi, sample, "-o", program); result.exitCode != 0 {
		t.Fatalf("compile: %s", result.stderr)
	}
	stdout, stderr, code := runProgram(t, program, nil)
	if code != 0 || stdout != "0\n1\n2\n" || stderr != "" {
		t.Fatalf("run=%d %q %q", code, stdout, stderr)
	}
	cmd := exec.Command("go", "run", "./examples/chapter-12", sample)
	cmd.Dir = root
	ir, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"while.cond.", "while.body.", "while.end.", "br label %while.cond."} {
		if !strings.Contains(string(ir), want) {
			t.Fatalf("IR lacks %q", want)
		}
	}
}
