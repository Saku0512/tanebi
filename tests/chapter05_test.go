package tests_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter05ObserverPrintsPositionedTokens(t *testing.T) {
	root := repositoryRoot(t)
	samplePath := filepath.Join(root, "examples", "chapter-05", "sample.tbi")
	stdout, stderr, err := runChapter05Observer(root, samplePath)
	if err != nil {
		t.Fatalf("observer error: %v\nstderr:\n%s", err, stderr)
	}
	if stderr != "" {
		t.Fatalf("observer stderr = %q, want empty", stderr)
	}

	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if len(lines) == 0 || lines[0] != `1:1 Fn "fn"` {
		t.Fatalf("first token line = %q, want %q", firstLine(lines), `1:1 Fn "fn"`)
	}
	if got := lines[len(lines)-1]; got != `7:1 EOF ""` {
		t.Fatalf("last token line = %q, want %q", got, `7:1 EOF ""`)
	}
	if !strings.Contains(stdout, `3:11 String "\"Hello,\\nTanebi!\"" decoded="Hello,\nTanebi!"`) {
		t.Fatalf("observer output lacks decoded string token:\n%s", stdout)
	}
	if !strings.Contains(stdout, "4:18 Integer \"10\"\n4:21 Plus \"+\"\n4:23 Integer \"20\"\n") {
		t.Fatalf("observer output lacks integer expression subsequence:\n%s", stdout)
	}
	if strings.Contains(stdout, "Lexer ignores this comment") {
		t.Fatalf("observer output contains ignored comment text:\n%s", stdout)
	}
}

func TestChapter05ObserverReportsLexicalError(t *testing.T) {
	root := repositoryRoot(t)
	inputPath := filepath.Join(t.TempDir(), "invalid.tbi")
	if err := os.WriteFile(inputPath, []byte("fn main() {\n    @\n}\n"), 0o600); err != nil {
		t.Fatalf("write invalid source: %v", err)
	}

	_, stderr, err := runChapter05Observer(root, inputPath)
	if err == nil {
		t.Fatal("observer error = nil, want lexical failure")
	}
	wantPosition := inputPath + ":2:5:"
	if !strings.Contains(stderr, wantPosition) {
		t.Fatalf("observer stderr = %q, want position %q", stderr, wantPosition)
	}
	if !strings.Contains(stderr, "unexpected character") {
		t.Fatalf("observer stderr = %q, want lexical cause", stderr)
	}
}

func runChapter05Observer(root string, sourcePath string) (stdout string, stderr string, err error) {
	cmd := exec.Command("go", "run", "./examples/chapter-05", sourcePath)
	cmd.Dir = root
	var stdoutBuilder strings.Builder
	var stderrBuilder strings.Builder
	cmd.Stdout = &stdoutBuilder
	cmd.Stderr = &stderrBuilder
	err = cmd.Run()
	return stdoutBuilder.String(), stderrBuilder.String(), err
}

func firstLine(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}
