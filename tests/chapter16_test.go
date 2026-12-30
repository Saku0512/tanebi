package tests_test

import (
	"debug/elf"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestChapter16RecordsAndRunsTheCompletePipeline(t *testing.T) {
	root := repositoryRoot(t)
	sourcePath := filepath.Join(root, "examples", "chapter-16", "sample.tbi")
	artifacts := filepath.Join(t.TempDir(), "final artifacts")
	cmd := exec.Command("go", "run", "./examples/chapter-16", sourcePath, artifacts)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("observer: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "recorded 15 artifacts") {
		t.Fatalf("observer output = %s", output)
	}

	expected := map[string][]string{
		"01-tokens.txt":   {`While "while"`, `Input "input"`, `String "\"factorial:\""`},
		"02-ast.txt":      {"Function factorial -> int", "While", "Call factorial"},
		"03-semantic.txt": {"factorial(int) -> int", "parameter value: int", "Call factorial: int -> factorial"},
		"04-module.ll":    {"define i32 @ml_user_factorial", "call i32 @ml_user_factorial", "while.cond", "@ml_input_int"},
		"05-program.s":    {"ml_user_factorial", "main:"},

		"11-symbols.txt": {"main", "ml_user_factorial", "ml_print_int"},
	}
	switch runtime.GOOS {
	case "linux":
		expected["08-file.txt"] = []string{"ELF 64-bit", "x86-64"}
		expected["09-native-header.txt"] = []string{"ELF64", "X86-64"}
		expected["10-sections.txt"] = []string{".text", ".rodata"}
		expected["12-disassembly.txt"] = []string{"<main>", "<ml_user_factorial>"}
		expected["13-hex.txt"] = []string{"7f45 4c46"}
	case "darwin":
		expected["08-file.txt"] = []string{"Mach-O 64-bit", "executable"}
		expected["09-native-header.txt"] = []string{"MH_MAGIC_64", "EXECUTE"}
		expected["10-sections.txt"] = []string{"__text", "__cstring"}
		expected["12-disassembly.txt"] = []string{"_main", "_ml_user_factorial"}
		expected["13-hex.txt"] = []string{"cffa edfe"}
	default:
		t.Fatalf("unsupported observation OS: %s", runtime.GOOS)
	}
	assertNativeExecutable(t, filepath.Join(artifacts, "07-program"))
	for name, fragments := range expected {
		content, err := os.ReadFile(filepath.Join(artifacts, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for _, fragment := range fragments {
			if !strings.Contains(string(content), fragment) {
				t.Fatalf("%s lacks %q:\n%s", name, fragment, content)
			}
		}
	}
	for _, name := range []string{"06-program.o", "runtime.o", "07-program", "runtime.c"} {
		if _, err := os.Stat(filepath.Join(artifacts, name)); err != nil {
			t.Fatalf("artifact %s: %v", name, err)
		}
	}

	stdout, stderr, code := runProgram(t, filepath.Join(artifacts, "07-program"), []byte("5\n"))
	if code != 0 || stdout != "Enter a non-negative integer:\nfactorial:\n120\n" || stderr != "" {
		t.Fatalf("run: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	stdout, stderr, code = runProgram(t, filepath.Join(artifacts, "07-program"), []byte("-1\n"))
	if code != 1 || stdout != "Enter a non-negative integer:\nvalue must be non-negative\n" || stderr != "" {
		t.Fatalf("negative run: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

// Verify the actual executable format and architecture independently of tool output.
func assertNativeExecutable(t *testing.T, path string) {
	t.Helper()
	switch runtime.GOOS {
	case "linux":
		f, err := elf.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if f.Class != elf.ELFCLASS64 || f.Machine != elf.EM_X86_64 || (f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) {
			t.Fatalf("unexpected ELF header: %+v", f.FileHeader)
		}
	case "darwin":
		f, err := macho.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		want := macho.CpuAmd64
		if runtime.GOARCH == "arm64" {
			want = macho.CpuArm64
		} else if runtime.GOARCH != "amd64" {
			t.Fatalf("unsupported architecture: %s", runtime.GOARCH)
		}
		if f.Magic != macho.Magic64 || f.Cpu != want || f.Type != macho.TypeExec {
			t.Fatalf("unexpected Mach-O header: %+v", f.FileHeader)
		}
	}
}
