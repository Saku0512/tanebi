// Package compiler orchestrates the Tanebi compilation pipeline.
package compiler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/diagnostic"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	langruntime "github.com/Saku0512/tanebi/internal/runtime"
	"github.com/Saku0512/tanebi/internal/semantic"
	"github.com/Saku0512/tanebi/internal/toolchain"
)

// Compiler produces native executables using one Clang toolchain.
type Compiler struct {
	clang *toolchain.Clang
}

// New constructs a compiler using clangExecutable.
func New(clangExecutable string) *Compiler {
	return &Compiler{clang: toolchain.NewClang(clangExecutable)}
}

// GenerateIR runs the source-dependent front end and LLVM generator.
func GenerateIR(filename string, input []byte) (string, error) {
	tokens, err := lexer.Lex(filename, input)
	if err != nil {
		var lexicalError *lexer.Error
		if errors.As(err, &lexicalError) {
			return "", diagnostic.New(diagnostic.Lexical, filename, input, lexicalError.Span, lexicalError.Message, err)
		}
		return "", fmt.Errorf("lex source: %w", err)
	}
	program, err := parser.Parse(filename, input, tokens)
	if err != nil {
		var syntaxError *parser.Error
		if errors.As(err, &syntaxError) {
			return "", diagnostic.New(diagnostic.Syntax, filename, input, syntaxError.Span, syntaxError.Message, err)
		}
		return "", fmt.Errorf("parse source: %w", err)
	}
	analysis, err := semantic.Analyze(program)
	if err != nil {
		var semanticError *semantic.Error
		if !errors.As(err, &semanticError) {
			return "", fmt.Errorf("analyze program: %w", err)
		}
		return "", diagnostic.New(diagnostic.Semantic, filename, input, semanticError.Span, semanticError.Message, err)
	}
	ir, err := codegen.Generate(program, analysis)
	if err == nil {
		return ir, nil
	}

	var generateError *codegen.Error
	if !errors.As(err, &generateError) {
		return "", fmt.Errorf("generate LLVM IR: %w", err)
	}
	return "", diagnostic.New(diagnostic.Codegen, filename, input, generateError.Span, generateError.Message, err)
}

// EmitIR generates LLVM IR and atomically writes outputPath.
func EmitIR(filename string, input []byte, outputPath string) error {
	ir, err := GenerateIR(filename, input)
	if err != nil {
		return err
	}
	outputDir := filepath.Dir(outputPath)
	info, err := os.Stat(outputDir)
	if err != nil {
		return fmt.Errorf("inspect output directory %q: %w", outputDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output directory %q is not a directory", outputDir)
	}
	temporary, err := os.CreateTemp(outputDir, ".tanebi-ir-*")
	if err != nil {
		return fmt.Errorf("create staging IR in %q: %w", outputDir, err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.WriteString(ir); err != nil {
		temporary.Close()
		return fmt.Errorf("write staging IR %q: %w", temporaryPath, err)
	}
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		return fmt.Errorf("set staging IR permissions: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close staging IR %q: %w", temporaryPath, err)
	}
	if err := os.Rename(temporaryPath, outputPath); err != nil {
		return fmt.Errorf("place LLVM IR at %q: %w", outputPath, err)
	}
	return nil
}

// Compile generates LLVM IR and atomically builds outputPath.
func (compiler *Compiler) Compile(ctx context.Context, filename string, input []byte, outputPath string) error {
	ir, err := GenerateIR(filename, input)
	if err != nil {
		return err
	}
	if err := compiler.clang.CompileWithRuntime(ctx, ir, langruntime.Source, outputPath); err != nil {
		return fmt.Errorf("toolchain error: compile generated LLVM IR: %w", err)
	}
	return nil
}
