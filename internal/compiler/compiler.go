// Package compiler orchestrates the Tanebi compilation pipeline.
package compiler

import (
	"context"
	"errors"
	"fmt"

	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	"github.com/Saku0512/tanebi/internal/source"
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
		return "", err
	}
	program, err := parser.Parse(filename, input, tokens)
	if err != nil {
		return "", err
	}
	ir, err := codegen.Generate(program)
	if err == nil {
		return ir, nil
	}

	var generateError *codegen.Error
	if !errors.As(err, &generateError) {
		return "", fmt.Errorf("generate LLVM IR: %w", err)
	}
	position, positionErr := source.PositionAt(input, generateError.Span.Start)
	if positionErr != nil {
		return "", fmt.Errorf("generate LLVM IR: %w", err)
	}
	return "", fmt.Errorf("%s:%d:%d: %w", filename, position.Line, position.Column, err)
}

// Compile generates LLVM IR and atomically builds outputPath.
func (compiler *Compiler) Compile(ctx context.Context, filename string, input []byte, outputPath string) error {
	ir, err := GenerateIR(filename, input)
	if err != nil {
		return err
	}
	if err := compiler.clang.Compile(ctx, ir, outputPath); err != nil {
		return fmt.Errorf("compile generated LLVM IR: %w", err)
	}
	return nil
}
