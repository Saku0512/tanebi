// Command chapter-16 records every major artifact in the Tanebi compilation pipeline.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	langruntime "github.com/Saku0512/tanebi/internal/runtime"
	"github.com/Saku0512/tanebi/internal/semantic"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./examples/chapter-16 SOURCE OUTPUT_DIR")
		os.Exit(2)
	}
	if err := observe(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintf(os.Stderr, "chapter 16 observer: %v\n", err)
		os.Exit(1)
	}
}

func observe(sourcePath string, outputDir string) error {
	input, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("read source: %w", err)
	}
	tokens, err := lexer.Lex(sourcePath, input)
	if err != nil {
		return err
	}
	program, err := parser.Parse(sourcePath, input, tokens)
	if err != nil {
		return err
	}
	analysis, err := semantic.Analyze(program)
	if err != nil {
		return err
	}
	ir, err := codegen.Generate(program, analysis)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	paths := artifactPaths(outputDir)
	if err := write(paths["tokens"], formatTokens(input, tokens)); err != nil {
		return err
	}
	if err := write(paths["ast"], ast.Format(program)); err != nil {
		return err
	}
	if err := write(paths["semantic"], formatSemantic(program, analysis)); err != nil {
		return err
	}
	if err := write(paths["ir"], ir); err != nil {
		return err
	}
	if err := write(paths["runtime"], langruntime.Source); err != nil {
		return err
	}

	if err := command("clang", "-S", "-O0", paths["ir"], "-o", paths["assembly"]); err != nil {
		return err
	}
	if err := command("clang", "-c", "-O0", paths["ir"], "-o", paths["object"]); err != nil {
		return err
	}
	if err := command("clang", "-c", "-O0", "-std=c11", paths["runtime"], "-o", paths["runtime-object"]); err != nil {
		return err
	}
	if err := command("clang", paths["object"], paths["runtime-object"], "-o", paths["executable"]); err != nil {
		return err
	}

	if err := commandOutput(paths["file"], "file", paths["ir"], paths["assembly"], paths["object"], paths["runtime-object"], paths["executable"]); err != nil {
		return err
	}
	// Native executable formats and their inspection tools depend on the OS.
	switch runtime.GOOS {
	case "linux":
		if err := commandOutput(paths["native-header"], "readelf", "-h", paths["executable"]); err != nil {
			return err
		}
		if err := commandOutput(paths["sections"], "readelf", "-S", paths["executable"]); err != nil {
			return err
		}
		if err := commandOutput(paths["symbols"], "readelf", "-sW", paths["executable"]); err != nil {
			return err
		}
		if err := commandOutput(paths["disassembly"], "objdump", "-d", paths["executable"]); err != nil {
			return err
		}
	case "darwin":
		if err := commandOutput(paths["native-header"], "otool", "-hv", paths["executable"]); err != nil {
			return err
		}
		if err := commandOutput(paths["sections"], "otool", "-l", paths["executable"]); err != nil {
			return err
		}
		if err := commandOutput(paths["symbols"], "nm", paths["executable"]); err != nil {
			return err
		}
		if err := commandOutput(paths["disassembly"], "otool", "-tvV", paths["executable"]); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported observation OS: %s", runtime.GOOS)
	}
	if err := commandOutput(paths["hex"], "xxd", "-l", "256", paths["executable"]); err != nil {
		return err
	}

	fmt.Printf("recorded %d artifacts in %s\n", len(paths), outputDir)
	fmt.Printf("run: printf '5\\n' | %s\n", paths["executable"])
	return nil
}

func artifactPaths(directory string) map[string]string {
	return map[string]string{
		"tokens":         filepath.Join(directory, "01-tokens.txt"),
		"ast":            filepath.Join(directory, "02-ast.txt"),
		"semantic":       filepath.Join(directory, "03-semantic.txt"),
		"ir":             filepath.Join(directory, "04-module.ll"),
		"runtime":        filepath.Join(directory, "runtime.c"),
		"assembly":       filepath.Join(directory, "05-program.s"),
		"object":         filepath.Join(directory, "06-program.o"),
		"runtime-object": filepath.Join(directory, "runtime.o"),
		"executable":     filepath.Join(directory, "07-program"),
		"file":           filepath.Join(directory, "08-file.txt"),
		"native-header":  filepath.Join(directory, "09-native-header.txt"),
		"sections":       filepath.Join(directory, "10-sections.txt"),
		"symbols":        filepath.Join(directory, "11-symbols.txt"),
		"disassembly":    filepath.Join(directory, "12-disassembly.txt"),
		"hex":            filepath.Join(directory, "13-hex.txt"),
	}
}

func formatTokens(input []byte, tokens []token.Token) string {
	var result strings.Builder
	for _, current := range tokens {
		position, err := source.PositionAt(input, current.Span.Start)
		if err != nil {
			fmt.Fprintf(&result, "?:? %s %q\n", current.Kind, current.Literal)
			continue
		}
		fmt.Fprintf(&result, "%d:%d %s %q", position.Line, position.Column, current.Kind, current.Literal)
		if current.Kind == token.String {
			fmt.Fprintf(&result, " decoded=%q", current.Decoded)
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func formatSemantic(program *ast.Program, analysis *semantic.Result) string {
	var result strings.Builder
	result.WriteString("Functions\n")
	for _, declaration := range program.Functions {
		function := analysis.Functions[declaration]
		parameterTypes := make([]string, len(function.Parameters))
		for index, parameterType := range function.Parameters {
			parameterTypes[index] = parameterType.String()
		}
		fmt.Fprintf(&result, "%s(%s) -> %s\n", function.Name, strings.Join(parameterTypes, ", "), function.ReturnType)
	}
	result.WriteString("Symbols\n")
	for _, symbol := range analysis.Symbols {
		kind := "local"
		if symbol.Parameter != nil {
			kind = "parameter"
		}
		fmt.Fprintf(&result, "#%d %s %s: %s\n", symbol.ID, kind, symbol.Name, symbol.Type)
	}
	result.WriteString("Expressions\n")
	expressions := make([]ast.Expr, 0, len(analysis.ExpressionTypes))
	for expression := range analysis.ExpressionTypes {
		expressions = append(expressions, expression)
	}
	sort.Slice(expressions, func(left int, right int) bool {
		leftSpan, rightSpan := expressions[left].Span(), expressions[right].Span()
		if leftSpan.Start != rightSpan.Start {
			return leftSpan.Start < rightSpan.Start
		}
		return leftSpan.End < rightSpan.End
	})
	for _, expression := range expressions {
		fmt.Fprintf(&result, "%d:%d %s: %s", expression.Span().Start, expression.Span().End, expressionLabel(expression), analysis.ExpressionTypes[expression])
		if identifier, ok := expression.(*ast.Identifier); ok {
			fmt.Fprintf(&result, " -> #%d", analysis.Identifiers[identifier].ID)
		}
		if call, ok := expression.(*ast.CallExpr); ok {
			fmt.Fprintf(&result, " -> %s", analysis.Calls[call].Name)
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func expressionLabel(expression ast.Expr) string {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		return "Integer " + expression.Token.Literal
	case *ast.BooleanLiteral:
		return "Boolean " + expression.Token.Literal
	case *ast.InputExpr:
		return "Input"
	case *ast.CallExpr:
		return "Call " + expression.Name.Literal
	case *ast.Identifier:
		return "Identifier " + expression.Token.Literal
	case *ast.UnaryExpr:
		return "Unary " + expression.Operator.Literal
	case *ast.BinaryExpr:
		return "Binary " + expression.Operator.Literal
	default:
		return fmt.Sprintf("%T", expression)
	}
}

func write(path string, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}

func command(name string, arguments ...string) error {
	cmd := exec.Command(name, arguments...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("run %q: %w: %s", name, err, bytes.TrimSpace(output))
	}
	return nil
}

func commandOutput(path string, name string, arguments ...string) error {
	cmd := exec.Command(name, arguments...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("run %q: %w: %s", name, err, bytes.TrimSpace(output))
	}
	return write(path, string(output))
}
