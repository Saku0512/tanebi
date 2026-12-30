// Command chapter-06 prints the AST for a Tanebi source file.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: go run ./examples/chapter-06 SOURCE")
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

	fmt.Fprint(stdout, ast.Format(program))
	return 0
}
