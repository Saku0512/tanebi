// Command chapter-09 prints the AST, symbols, and expression types for a Tanebi source file.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	"github.com/Saku0512/tanebi/internal/semantic"
	"github.com/Saku0512/tanebi/internal/source"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: go run ./examples/chapter-09 SOURCE")
		return 2
	}
	filename := args[0]
	input, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(stderr, "error: read %q: %v\n", filename, err)
		return 1
	}
	tokens, err := lexer.Lex(filename, input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	program, err := parser.Parse(filename, input, tokens)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	analysis, err := semantic.Analyze(program)
	if err != nil {
		fmt.Fprintln(stderr, formatSemanticError(filename, input, err))
		return 1
	}

	fmt.Fprintln(stdout, "AST")
	fmt.Fprint(stdout, ast.Format(program))
	fmt.Fprintln(stdout, "Symbols")
	for _, symbol := range analysis.Symbols {
		fmt.Fprintf(stdout, "#%d %s: %s\n", symbol.ID, symbol.Name, symbol.Type)
	}
	fmt.Fprintln(stdout, "Expression types")
	expressions := make([]ast.Expr, 0, len(analysis.ExpressionTypes))
	for expression := range analysis.ExpressionTypes {
		expressions = append(expressions, expression)
	}
	sort.Slice(expressions, func(left, right int) bool {
		leftSpan := expressions[left].Span()
		rightSpan := expressions[right].Span()
		if leftSpan.Start != rightSpan.Start {
			return leftSpan.Start < rightSpan.Start
		}
		return leftSpan.End < rightSpan.End
	})
	for _, expression := range expressions {
		fmt.Fprintf(stdout, "%s: %s", expressionLabel(expression), analysis.ExpressionTypes[expression])
		if identifier, ok := expression.(*ast.Identifier); ok {
			fmt.Fprintf(stdout, " -> #%d", analysis.Identifiers[identifier].ID)
		}
		fmt.Fprintln(stdout)
	}
	return 0
}

func expressionLabel(expression ast.Expr) string {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		return "Integer " + expression.Token.Literal
	case *ast.BooleanLiteral:
		return "Boolean " + expression.Token.Literal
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

func formatSemanticError(filename string, input []byte, err error) error {
	var semanticError *semantic.Error
	if !errors.As(err, &semanticError) {
		return err
	}
	position, positionErr := source.PositionAt(input, semanticError.Span.Start)
	if positionErr != nil {
		return err
	}
	return fmt.Errorf("%s:%d:%d: %w", filename, position.Line, position.Column, err)
}
