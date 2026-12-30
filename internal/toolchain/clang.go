// Package toolchain integrates the Tanebi compiler with external build tools.
package toolchain

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Clang compiles textual LLVM IR into a native executable.
type Clang struct {
	executable string
}

// NewClang creates a Clang driver using executable.
func NewClang(executable string) *Clang {
	return &Clang{executable: executable}
}

// Compile compiles ir and atomically places the successful executable at outputPath.
func (c *Clang) Compile(ctx context.Context, ir string, outputPath string) error {
	return c.compile(ctx, ir, "", outputPath)
}

// CompileWithRuntime compiles ir and links the supplied C runtime atomically.
func (c *Clang) CompileWithRuntime(ctx context.Context, ir string, runtimeSource string, outputPath string) error {
	return c.compile(ctx, ir, runtimeSource, outputPath)
}

func (c *Clang) compile(ctx context.Context, ir string, runtimeSource string, outputPath string) error {
	outputDir := filepath.Dir(outputPath)
	info, err := os.Stat(outputDir)
	if err != nil {
		return fmt.Errorf("inspect output directory %q: %w", outputDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output directory %q is not a directory", outputDir)
	}

	tempDir, err := os.MkdirTemp("", "tanebi-clang-*")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	irPath := filepath.Join(tempDir, "module.ll")
	if err := os.WriteFile(irPath, []byte(ir), 0o600); err != nil {
		return fmt.Errorf("write temporary LLVM IR: %w", err)
	}
	arguments := []string{irPath}
	if runtimeSource != "" {
		runtimePath := filepath.Join(tempDir, "runtime.c")
		if err := os.WriteFile(runtimePath, []byte(runtimeSource), 0o600); err != nil {
			return fmt.Errorf("write temporary runtime: %w", err)
		}
		arguments = append(arguments, runtimePath, "-std=c11")
	}

	stagingFile, err := os.CreateTemp(outputDir, ".tanebi-output-*")
	if err != nil {
		return fmt.Errorf("create staging output in %q: %w", outputDir, err)
	}
	stagingPath := stagingFile.Name()
	if err := stagingFile.Close(); err != nil {
		os.Remove(stagingPath)
		return fmt.Errorf("close staging output %q: %w", stagingPath, err)
	}
	if err := os.Remove(stagingPath); err != nil {
		return fmt.Errorf("prepare staging output %q: %w", stagingPath, err)
	}
	defer os.Remove(stagingPath)

	var stderr bytes.Buffer
	arguments = append(arguments, "-o", stagingPath)
	cmd := exec.CommandContext(ctx, c.executable, arguments...)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			return fmt.Errorf("run %q: %w", c.executable, err)
		}
		return fmt.Errorf("run %q: %w: %s", c.executable, err, detail)
	}

	if err := os.Rename(stagingPath, outputPath); err != nil {
		return fmt.Errorf("place executable at %q: %w", outputPath, err)
	}
	return nil
}
