package main

import (
	"fmt"
	"github.com/Saku0512/tanebi/internal/compiler"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	ir, err := compiler.GenerateIR(os.Args[1], input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(ir)
}
