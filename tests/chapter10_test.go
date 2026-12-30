package tests_test

import (
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter10StandardIOEndToEnd(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	output := filepath.Join(t.TempDir(), "io-program")
	sample := filepath.Join(root, "examples", "chapter-10", "sample.tbi")
	result := runCommand(t, nil, tanebi, sample, "-o", output)
	if result.exitCode != 0 {
		t.Fatalf("compile exit = %d\nstderr:\n%s", result.exitCode, result.stderr)
	}
	for _, input := range []string{"22\n", "  +22 \r\n", "22"} {
		stdout, stderr, code := runProgram(t, output, []byte(input))
		if code != 0 || stdout != "Enter a number:\n32\ntrue\n" || stderr != "" {
			t.Fatalf("input %q => code=%d stdout=%q stderr=%q", input, code, stdout, stderr)
		}
	}
}

func TestChapter10RejectsInvalidInput(t *testing.T) {
	root := repositoryRoot(t)
	tanebi := buildTanebi(t)
	output := filepath.Join(t.TempDir(), "io-program")
	sample := filepath.Join(root, "examples", "chapter-10", "sample.tbi")
	if result := runCommand(t, nil, tanebi, sample, "-o", output); result.exitCode != 0 {
		t.Fatalf("compile failed: %s", result.stderr)
	}
	for _, input := range [][]byte{{}, {'\n'}, []byte("12x\n"), []byte("2147483648\n"), {'1', 0, '2', '\n'}} {
		_, stderr, code := runProgram(t, output, input)
		if code != 1 || !strings.Contains(stderr, "runtime error:") {
			t.Fatalf("input %q => code=%d stderr=%q", input, code, stderr)
		}
	}
}

func TestChapter10ObserverPrintsRuntimeCalls(t *testing.T) {
	root := repositoryRoot(t)
	sample := filepath.Join(root, "examples", "chapter-10", "sample.tbi")
	cmd := exec.Command("go", "run", "./examples/chapter-10", sample)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("observer error = %v\n%s", err, output)
	}
	for _, want := range []string{"@ml_print_string", "@ml_input_int", "@ml_print_int", "@ml_print_bool"} {
		if !bytes.Contains(output, []byte(want)) {
			t.Fatalf("observer output lacks %q:\n%s", want, output)
		}
	}
}

func runProgram(t *testing.T, path string, input []byte) (stdout string, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(path)
	cmd.Stdin = bytes.NewReader(input)
	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	cmd.Stdout = &stdoutBuffer
	cmd.Stderr = &stderrBuffer
	err := cmd.Run()
	if err == nil {
		return stdoutBuffer.String(), stderrBuffer.String(), 0
	}
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		t.Fatalf("run program: %v", err)
	}
	return stdoutBuffer.String(), stderrBuffer.String(), exitError.ExitCode()
}
