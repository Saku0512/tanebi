package tests_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter14CLIHelpAndVersion(t *testing.T) {
	tanebi := buildTanebi(t)
	for _, test := range []struct {
		argument string
		want     string
	}{
		{argument: "--help", want: "Usage: tanebi [OPTIONS] SOURCE"},
		{argument: "--version", want: "tanebi 0.14.0"},
	} {
		result := runCommand(t, nil, tanebi, test.argument)
		if result.exitCode != 0 || !strings.Contains(result.stdout, test.want) || result.stderr != "" {
			t.Fatalf("%s => %+v, want stdout %q", test.argument, result, test.want)
		}
	}
}

func TestChapter14CLIDefaultOutputAndEmitIR(t *testing.T) {
	tanebi := buildTanebi(t)
	directory := t.TempDir()
	source := "fn main(): int { return 42; }\n"
	if err := os.WriteFile(filepath.Join(directory, "answer.tbi"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}

	result := runCommandInDir(t, directory, nil, tanebi, "answer.tbi")
	if result.exitCode != 0 {
		t.Fatalf("native compile = %+v", result)
	}
	assertExitCode(t, filepath.Join(directory, "answer"), 42)

	result = runCommandInDir(t, directory, nil, tanebi, "--emit-ir", "answer.tbi")
	if result.exitCode != 0 {
		t.Fatalf("IR emit = %+v", result)
	}
	ir, err := os.ReadFile(filepath.Join(directory, "answer.ll"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ir), "define i32 @main()") || !strings.Contains(string(ir), "ret i32 42") {
		t.Fatalf("IR = %s", ir)
	}
}

func TestChapter14CLIDiagnosticShowsStageAndSource(t *testing.T) {
	tanebi := buildTanebi(t)
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "broken.tbi"), []byte("fn main(): int {\n    return true;\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runCommandInDir(t, directory, nil, tanebi, "broken.tbi")
	for _, want := range []string{"broken.tbi:2:12: semantic error", "2 |     return true;", "|            ^^^^"} {
		if !strings.Contains(result.stderr, want) {
			t.Fatalf("stderr = %q, want %q", result.stderr, want)
		}
	}
	if result.exitCode != 1 {
		t.Fatalf("exit = %d, want 1", result.exitCode)
	}
}

func TestChapter14CLIToolchainFailureIsDistinct(t *testing.T) {
	tanebi := buildTanebi(t)
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "main.tbi"), []byte("fn main(): int { return 0; }"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runCommandInDir(t, directory, environmentWithoutPath(), tanebi, "main.tbi")
	if result.exitCode != 1 || !strings.Contains(result.stderr, "toolchain error") {
		t.Fatalf("result = %+v", result)
	}
}
