package toolchain_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/toolchain"
)

func TestClangCompileProducesExecutableReturning42(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Fatalf("test requires clang: %v", err)
	}

	outputPath := filepath.Join(t.TempDir(), "program with spaces")
	clang := toolchain.NewClang("clang")
	if err := clang.Compile(context.Background(), codegen.FixedModule(), outputPath); err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	assertExitCode(t, outputPath, 42)
}

func TestClangCompileFailurePreservesExistingOutput(t *testing.T) {
	dir := t.TempDir()
	outputPath := filepath.Join(dir, "program")
	want := []byte("known-good-output")
	if err := os.WriteFile(outputPath, want, 0o755); err != nil {
		t.Fatalf("write existing output: %v", err)
	}

	clang := toolchain.NewClang("clang")
	if err := clang.Compile(context.Background(), "not llvm ir\n", outputPath); err == nil {
		t.Fatal("Compile() error = nil, want invalid IR error")
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read existing output: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("existing output changed: got %q, want %q", got, want)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read output directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "program" {
		t.Fatalf("temporary files remain after failure: %v", entries)
	}
}

func TestClangCompileReportsMissingExecutable(t *testing.T) {
	const executable = "tanebi-test-clang-does-not-exist"
	clang := toolchain.NewClang(executable)
	err := clang.Compile(context.Background(), codegen.FixedModule(), filepath.Join(t.TempDir(), "program"))
	if err == nil {
		t.Fatal("Compile() error = nil, want missing executable error")
	}
	if !strings.Contains(err.Error(), executable) {
		t.Fatalf("Compile() error = %q, want executable name %q", err, executable)
	}
}

func TestClangCompileRejectsMissingOutputDirectory(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "missing")
	outputPath := filepath.Join(missingDir, "program")
	clang := toolchain.NewClang("clang")
	err := clang.Compile(context.Background(), codegen.FixedModule(), outputPath)
	if err == nil {
		t.Fatal("Compile() error = nil, want missing output directory error")
	}
	if !strings.Contains(err.Error(), missingDir) {
		t.Fatalf("Compile() error = %q, want output directory %q", err, missingDir)
	}
	if _, statErr := os.Stat(missingDir); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("missing output directory was created or stat failed unexpectedly: %v", statErr)
	}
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
