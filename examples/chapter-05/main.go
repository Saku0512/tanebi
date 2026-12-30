// Command chapter-05 prints the token stream for a Tanebi source file.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: go run ./examples/chapter-05 SOURCE")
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

	for _, current := range tokens {
		position, err := source.PositionAt(input, current.Span.Start)
		if err != nil {
			fmt.Fprintf(stderr, "error: position token %s: %v\n", current.Kind, err)
			return 1
		}
		fmt.Fprintf(stdout, "%d:%d %s %q", position.Line, position.Column, current.Kind, current.Literal)
		if current.Kind == token.String {
			fmt.Fprintf(stdout, " decoded=%q", current.Decoded)
		}
		fmt.Fprintln(stdout)
	}
	return 0
}
