// Command chapter-15 compares LLVM and native output at two optimization levels.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Saku0512/tanebi/internal/compiler"
	langruntime "github.com/Saku0512/tanebi/internal/runtime"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./examples/chapter-15 SOURCE OUTPUT_DIR")
		os.Exit(2)
	}
	if err := compare(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintf(os.Stderr, "chapter 15 observer: %v\n", err)
		os.Exit(1)
	}
}

func compare(sourcePath string, outputDir string) error {
	input, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("read source: %w", err)
	}
	ir, err := compiler.GenerateIR(sourcePath, input)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	rawIR := filepath.Join(outputDir, "raw.ll")
	runtimePath := filepath.Join(outputDir, "runtime.c")
	if err := os.WriteFile(rawIR, []byte(ir), 0o644); err != nil {
		return fmt.Errorf("write raw IR: %w", err)
	}
	if err := os.WriteFile(runtimePath, []byte(langruntime.Source), 0o644); err != nil {
		return fmt.Errorf("write runtime: %w", err)
	}

	results := make(map[string]execution)
	for _, level := range []string{"O0", "O2"} {
		optimizedIR := filepath.Join(outputDir, level+".ll")
		assembly := filepath.Join(outputDir, level+".s")
		executable := filepath.Join(outputDir, "program-"+level)
		if err := command("clang", "-S", "-emit-llvm", "-"+level, rawIR, "-o", optimizedIR); err != nil {
			return err
		}
		if err := command("clang", "-S", "-"+level, rawIR, "-o", assembly); err != nil {
			return err
		}
		if err := command("clang", "-"+level, rawIR, runtimePath, "-std=c11", "-o", executable); err != nil {
			return err
		}
		results[level], err = execute(executable)
		if err != nil {
			return err
		}
	}

	equivalent := results["O0"] == results["O2"]
	for _, level := range []string{"O0", "O2"} {
		result := results[level]
		irSize, err := fileSize(filepath.Join(outputDir, level+".ll"))
		if err != nil {
			return err
		}
		assemblySize, err := fileSize(filepath.Join(outputDir, level+".s"))
		if err != nil {
			return err
		}
		fmt.Printf("%s: exit=%d stdout=%q stderr=%q ir-bytes=%d asm-bytes=%d\n", level, result.exitCode, result.stdout, result.stderr, irSize, assemblySize)
	}
	fmt.Printf("equivalent: %t\n", equivalent)
	fmt.Printf("artifacts: %s\n", outputDir)
	if !equivalent {
		return errors.New("optimization levels changed observable behavior")
	}
	return nil
}

type execution struct {
	exitCode int
	stdout   string
	stderr   string
}

func execute(path string) (execution, error) {
	cmd := exec.Command(path)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return execution{stdout: stdout.String(), stderr: stderr.String()}, nil
	}
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		return execution{}, fmt.Errorf("run %q: %w", path, err)
	}
	return execution{exitCode: exitError.ExitCode(), stdout: stdout.String(), stderr: stderr.String()}, nil
}

func command(name string, arguments ...string) error {
	cmd := exec.Command(name, arguments...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("run %q: %w: %s", name, err, bytes.TrimSpace(output))
	}
	return nil
}

func fileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("inspect %q: %w", path, err)
	}
	return info.Size(), nil
}
