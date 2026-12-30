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
	b, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	ir, e := compiler.GenerateIR(os.Args[1], b)
	if e != nil {
		panic(e)
	}
	fmt.Print(ir)
}
