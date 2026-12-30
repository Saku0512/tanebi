package tests_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/toolchain"
)

func TestChapter04FixedModuleProducesExecutableReturning42(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "program")
	if err := toolchain.NewClang("clang").Compile(context.Background(), codegen.FixedModule(), outputPath); err != nil {
		t.Fatalf("compile fixed module: %v", err)
	}
	assertExitCode(t, outputPath, 42)
}

type commandResult struct {
	exitCode int
	stdout   string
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
	return runCommandInDir(t, "", env, name, args...)
}

func runCommandInDir(t *testing.T, directory string, env []string, name string, args ...string) commandResult {
	t.Helper()

	cmd := exec.Command(name, args...)
	cmd.Dir = directory
	if env != nil {
		cmd.Env = env
	}
	var stdout strings.Builder
	var stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return commandResult{exitCode: 0, stdout: stdout.String(), stderr: stderr.String()}
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run %q: %v", name, err)
	}
	return commandResult{exitCode: exitErr.ExitCode(), stdout: stdout.String(), stderr: stderr.String()}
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
