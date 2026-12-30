// Command chapter-08 prints generated LLVM IR for a Tanebi source file.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Saku0512/tanebi/internal/compiler"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: go run ./examples/chapter-08 SOURCE")
		return 2
	}
	filename := args[0]
	input, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(stderr, "error: read %q: %v\n", filename, err)
		return 1
	}
	ir, err := compiler.GenerateIR(filename, input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprint(stdout, ir)
	return 0
}
