package tests_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter13FunctionsAndRecursion(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	sample := filepath.Join(root, "examples", "chapter-13", "sample.tbi")
	program := filepath.Join(t.TempDir(), "functions")
	if result := runCommand(t, nil, tanebi, sample, "-o", program); result.exitCode != 0 {
		t.Fatalf("compile: %s", result.stderr)
	}
	stdout, stderr, code := runProgram(t, program, nil)
	if code != 0 || stdout != "factorial:\n120\n" || stderr != "" {
		t.Fatalf("run=%d %q %q", code, stdout, stderr)
	}
	cmd := exec.Command("go", "run", "./examples/chapter-13", sample)
	cmd.Dir = root
	ir, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"define i32 @ml_user_factorial(i32 %arg.0)", "call i32 @ml_user_factorial", "define void @ml_user_greet()", "call void @ml_user_greet()"} {
		if !strings.Contains(string(ir), want) {
			t.Fatalf("IR lacks %q", want)
		}
	}
}
