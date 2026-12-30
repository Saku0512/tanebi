// Command chapter-10 prints generated LLVM IR for a Tanebi source file.
package main

import (
	"fmt"
	"os"

	"github.com/Saku0512/tanebi/internal/compiler"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./examples/chapter-10 SOURCE")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ir, err := compiler.GenerateIR(os.Args[1], input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(ir)
}
