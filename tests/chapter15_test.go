package tests_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChapter15OptimizationPreservesObservableBehavior(t *testing.T) {
	root := repositoryRoot(t)
	tests := []struct {
		name       string
		sourcePath string
		source     string
		want       []string
	}{
		{
			name:       "normal result",
			sourcePath: filepath.Join(root, "examples", "chapter-15", "sample.tbi"),
			want:       []string{`O0: exit=0 stdout="100\n"`, `O2: exit=0 stdout="100\n"`, "equivalent: true"},
		},
		{
			name:   "runtime error",
			source: "fn main(): int { return 1 / 0; }\n",
			want:   []string{`O0: exit=1`, `O2: exit=1`, `stderr="runtime error: division by zero\n"`, "equivalent: true"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sourcePath := test.sourcePath
			if sourcePath == "" {
				sourcePath = filepath.Join(t.TempDir(), "input.tbi")
				if err := os.WriteFile(sourcePath, []byte(test.source), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			artifacts := filepath.Join(t.TempDir(), "artifacts with spaces")
			cmd := exec.Command("go", "run", "./examples/chapter-15", sourcePath, artifacts)
			cmd.Dir = root
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("observer: %v\n%s", err, output)
			}
			for _, want := range test.want {
				if !strings.Contains(string(output), want) {
					t.Fatalf("output lacks %q:\n%s", want, output)
				}
			}
			for _, name := range []string{"raw.ll", "O0.ll", "O2.ll", "O0.s", "O2.s", "program-O0", "program-O2", "runtime.c"} {
				if _, err := os.Stat(filepath.Join(artifacts, name)); err != nil {
					t.Fatalf("artifact %s: %v", name, err)
				}
			}
			raw, err := os.ReadFile(filepath.Join(artifacts, "raw.ll"))
			if err != nil {
				t.Fatal(err)
			}
			o2, err := os.ReadFile(filepath.Join(artifacts, "O2.ll"))
			if err != nil {
				t.Fatal(err)
			}
			if string(raw) == string(o2) {
				t.Fatal("raw and O2 IR are identical; want an observable transformation")
			}
		})
	}
}
