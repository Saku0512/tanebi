package tests_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestChapter04CLIProducesExecutableReturning42(t *testing.T) {
	tanebi := buildTanebi(t)
	outputPath := filepath.Join(t.TempDir(), "program")

	result := runCommand(t, nil, tanebi, "-o", outputPath)
	if result.exitCode != 0 {
		t.Fatalf("tanebi exit status = %d, want 0\nstderr:\n%s", result.exitCode, result.stderr)
	}
	assertExitCode(t, outputPath, 42)
}

func TestChapter04CLIRejectsPositionalSource(t *testing.T) {
	tanebi := buildTanebi(t)
	result := runCommand(t, nil, tanebi, "main.tbi", "-o", filepath.Join(t.TempDir(), "program"))

	if result.exitCode == 0 {
		t.Fatal("tanebi exit status = 0, want non-zero for positional source")
	}
	if !strings.Contains(result.stderr, "source parsing is not implemented") {
		t.Fatalf("tanebi stderr = %q, want source parsing explanation", result.stderr)
	}
}

func TestChapter04CLIFailureDoesNotReplaceOutput(t *testing.T) {
	tanebi := buildTanebi(t)
	outputPath := filepath.Join(t.TempDir(), "program")
	want := []byte("known-good-output")
	if err := os.WriteFile(outputPath, want, 0o755); err != nil {
		t.Fatalf("write existing output: %v", err)
	}

	env := environmentWithoutPath()
	result := runCommand(t, env, tanebi, "-o", outputPath)
	if result.exitCode == 0 {
		t.Fatal("tanebi exit status = 0, want non-zero when clang is unavailable")
	}
	if !strings.Contains(result.stderr, "clang") {
		t.Fatalf("tanebi stderr = %q, want clang diagnostic", result.stderr)
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read existing output: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("existing output changed: got %q, want %q", got, want)
	}
}

func TestChapter04CLIRequiresOutputPath(t *testing.T) {
	tanebi := buildTanebi(t)
	result := runCommand(t, nil, tanebi)

	if result.exitCode == 0 {
		t.Fatal("tanebi exit status = 0, want non-zero without -o")
	}
	if !strings.Contains(result.stderr, "-o") {
		t.Fatalf("tanebi stderr = %q, want -o diagnostic", result.stderr)
	}
}

func TestChapter04CLIHelp(t *testing.T) {
	tanebi := buildTanebi(t)
	result := runCommand(t, nil, tanebi, "--help")

	if result.exitCode != 0 {
		t.Fatalf("tanebi --help exit status = %d, want 0\nstderr:\n%s", result.exitCode, result.stderr)
	}
	if !strings.Contains(result.stderr, "-o") {
		t.Fatalf("tanebi --help stderr = %q, want -o usage", result.stderr)
	}
}

type commandResult struct {
	exitCode int
	stderr   string
}

func buildTanebi(t *testing.T) string {
	t.Helper()

	outputPath := filepath.Join(t.TempDir(), "tanebi")
	cmd := exec.Command("go", "build", "-o", outputPath, "./cmd/tanebi")
	cmd.Dir = repositoryRoot(t)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build tanebi: %v\n%s", err, output)
	}
	return outputPath
}

func runCommand(t *testing.T, env []string, name string, args ...string) commandResult {
	t.Helper()

	cmd := exec.Command(name, args...)
	if env != nil {
		cmd.Env = env
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return commandResult{exitCode: 0, stderr: stderr.String()}
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run %q: %v", name, err)
	}
	return commandResult{exitCode: exitErr.ExitCode(), stderr: stderr.String()}
}

func assertExitCode(t *testing.T, executable string, want int) {
	t.Helper()

	err := exec.Command(executable).Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run %q error = %v, want exit status %d", executable, err, want)
	}
	if got := exitErr.ExitCode(); got != want {
		t.Fatalf("run %q exit status = %d, want %d", executable, got, want)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source file")
	}
	return filepath.Dir(filepath.Dir(file))
}

func environmentWithoutPath() []string {
	env := make([]string, 0, len(os.Environ())+1)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "PATH=") {
			env = append(env, entry)
		}
	}
	return append(env, "PATH=")
}
