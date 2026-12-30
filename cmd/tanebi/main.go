// Command tanebi builds the fixed Chapter 4 LLVM module.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Saku0512/tanebi/internal/codegen"
	"github.com/Saku0512/tanebi/internal/toolchain"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("tanebi", flag.ContinueOnError)
	flags.SetOutput(stderr)
	outputPath := flags.String("o", "", "write the native executable to PATH")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: tanebi -o PATH")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "error: source parsing is not implemented in Chapter 4; positional arguments are not accepted")
		return 2
	}
	if *outputPath == "" {
		fmt.Fprintln(stderr, "error: -o PATH is required")
		return 2
	}

	clang := toolchain.NewClang("clang")
	if err := clang.Compile(context.Background(), codegen.FixedModule(), *outputPath); err != nil {
		fmt.Fprintf(stderr, "error: compile fixed LLVM IR: %v\n", err)
		return 1
	}
	return 0
}
