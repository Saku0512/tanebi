package tests_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter07CLICompilesArithmeticSourceInEitherArgumentOrder(t *testing.T) {
	tanebi := buildTanebi(t)
	tests := []struct {
		name string
		args func(sourcePath string, outputPath string) []string
	}{
		{name: "source before option", args: func(sourcePath, outputPath string) []string { return []string{sourcePath, "-o", outputPath} }},
		{name: "source after option", args: func(sourcePath, outputPath string) []string { return []string{"-o", outputPath, sourcePath} }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "paths with spaces")
			if err := os.Mkdir(directory, 0o700); err != nil {
				t.Fatalf("create directory: %v", err)
			}
			sourcePath := filepath.Join(directory, "arithmetic source.tbi")
			if err := os.WriteFile(sourcePath, []byte("fn main(): int { return (10 + 20) * 3; }"), 0o600); err != nil {
				t.Fatalf("write source: %v", err)
			}
			outputPath := filepath.Join(directory, "native program")
			result := runCommand(t, nil, tanebi, test.args(sourcePath, outputPath)...)
			if result.exitCode != 0 {
				t.Fatalf("tanebi exit = %d, want 0\nstderr:\n%s", result.exitCode, result.stderr)
			}
			assertExitCode(t, outputPath, 90)
		})
	}
}

func TestChapter07CLIRuntimeArithmeticErrorsExitOne(t *testing.T) {
	tanebi := buildTanebi(t)
	tests := []struct {
		name       string
		expression string
	}{
		{name: "divide by zero", expression: "1 / 0"},
		{name: "division overflow", expression: "-2147483648 / -1"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			sourcePath := filepath.Join(directory, "runtime-error.tbi")
			input := "fn main(): int { return " + test.expression + "; }"
			if err := os.WriteFile(sourcePath, []byte(input), 0o600); err != nil {
				t.Fatalf("write source: %v", err)
			}
			outputPath := filepath.Join(directory, "program")
			result := runCommand(t, nil, tanebi, sourcePath, "-o", outputPath)
			if result.exitCode != 0 {
				t.Fatalf("tanebi exit = %d, want 0\nstderr:\n%s", result.exitCode, result.stderr)
			}
			assertExitCode(t, outputPath, 1)
		})
	}
}

func TestChapter07CLIUsage(t *testing.T) {
	tanebi := buildTanebi(t)
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "main.tbi")
	if err := os.WriteFile(sourcePath, []byte("fn main(): int { return 0; }"), 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}

	tests := []struct {
		name       string
		args       []string
		wantStatus int
		wantText   string
	}{
		{name: "help", args: []string{"--help"}, wantStatus: 0, wantText: "Usage:"},
		{name: "missing source", args: []string{"-o", filepath.Join(directory, "program")}, wantStatus: 2, wantText: "SOURCE"},
		{name: "missing output", args: []string{sourcePath}, wantStatus: 2, wantText: "-o"},
		{name: "multiple sources", args: []string{sourcePath, sourcePath, "-o", filepath.Join(directory, "program")}, wantStatus: 2, wantText: "exactly one"},
		{name: "unknown option", args: []string{"--wat", sourcePath, "-o", filepath.Join(directory, "program")}, wantStatus: 2, wantText: "unknown option"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := runCommand(t, nil, tanebi, test.args...)
			if result.exitCode != test.wantStatus {
				t.Fatalf("exit = %d, want %d\nstderr:\n%s", result.exitCode, test.wantStatus, result.stderr)
			}
			if !strings.Contains(result.stderr, test.wantText) {
				t.Fatalf("stderr = %q, want substring %q", result.stderr, test.wantText)
			}
		})
	}
}

func TestChapter07CLIFrontendFailurePreservesExistingOutput(t *testing.T) {
	tanebi := buildTanebi(t)
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "broken.tbi")
	if err := os.WriteFile(sourcePath, []byte("fn main(): int { return 1 }"), 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
	outputPath := filepath.Join(directory, "program")
	want := []byte("known-good-output")
	if err := os.WriteFile(outputPath, want, 0o755); err != nil {
		t.Fatalf("write existing output: %v", err)
	}

	result := runCommand(t, nil, tanebi, sourcePath, "-o", outputPath)
	if result.exitCode == 0 || !strings.Contains(result.stderr, "expected ;") {
		t.Fatalf("tanebi result = %+v, want syntax failure", result)
	}
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read existing output: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("existing output = %q, want %q", got, want)
	}
}

func TestChapter07CLIRejectsOutputOverwritingSource(t *testing.T) {
	tanebi := buildTanebi(t)
	sourcePath := filepath.Join(t.TempDir(), "main.tbi")
	want := []byte("fn main(): int { return 0; }\n")
	if err := os.WriteFile(sourcePath, want, 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}

	result := runCommand(t, nil, tanebi, sourcePath, "-o", sourcePath)
	if result.exitCode == 0 {
		t.Fatal("tanebi exit = 0, want output/source conflict")
	}
	if !strings.Contains(result.stderr, "same path") {
		t.Fatalf("stderr = %q, want same-path diagnostic", result.stderr)
	}
	got, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read source after rejection: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("source changed to %q, want %q", got, want)
	}
}

func TestChapter07CLIRejectsSourceSymlinkAliasingOutput(t *testing.T) {
	tanebi := buildTanebi(t)
	directory := t.TempDir()
	realSource := filepath.Join(directory, "real-source.tbi")
	want := []byte("fn main(): int { return 0; }\n")
	if err := os.WriteFile(realSource, want, 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
	linkedSource := filepath.Join(directory, "linked-source.tbi")
	if err := os.Symlink(realSource, linkedSource); err != nil {
		t.Fatalf("create source symlink: %v", err)
	}

	result := runCommand(t, nil, tanebi, linkedSource, "-o", realSource)
	if result.exitCode == 0 {
		t.Fatal("tanebi exit = 0, want aliased source/output conflict")
	}
	if !strings.Contains(result.stderr, "same file") {
		t.Fatalf("stderr = %q, want same-file diagnostic", result.stderr)
	}
	got, err := os.ReadFile(realSource)
	if err != nil {
		t.Fatalf("read source after rejection: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("source changed to %q, want %q", got, want)
	}
}
