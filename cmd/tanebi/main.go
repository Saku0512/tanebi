// Command tanebi compiles one Tanebi source file to LLVM IR or a native executable.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Saku0512/tanebi/internal/compiler"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

const version = "0.14.0"

type options struct {
	sourcePath string
	outputPath string
	emitIR     bool
	help       bool
	version    bool
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	opts, err := parseArguments(args)
	if opts.help {
		printUsage(stdout)
		return 0
	}
	if opts.version {
		fmt.Fprintf(stdout, "tanebi %s\n", version)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		printUsage(stderr)
		return 2
	}
	collide, err := pathsCollide(opts.sourcePath, opts.outputPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: compare SOURCE and -o PATH: %v\n", err)
		return 2
	}
	if collide {
		fmt.Fprintln(stderr, "error: SOURCE and -o PATH must not be the same path or same file")
		return 2
	}

	input, err := os.ReadFile(opts.sourcePath)
	if err != nil {
		fmt.Fprintf(stderr, "error: read %q: %v\n", opts.sourcePath, err)
		return 1
	}
	if opts.emitIR {
		err = compiler.EmitIR(opts.sourcePath, input, opts.outputPath)
	} else {
		err = compiler.New("clang").Compile(context.Background(), opts.sourcePath, input, opts.outputPath)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func parseArguments(args []string) (options, error) {
	var result options
	sources := make([]string, 0, 1)
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--help" || argument == "-h":
			result.help = true
		case argument == "--version":
			result.version = true
		case argument == "--emit-ir":
			if result.emitIR {
				return options{}, fmt.Errorf("--emit-ir may be specified only once")
			}
			result.emitIR = true
		case argument == "-o":
			index++
			if index >= len(args) || args[index] == "" {
				return options{}, fmt.Errorf("-o requires PATH")
			}
			if result.outputPath != "" {
				return options{}, fmt.Errorf("-o may be specified only once")
			}
			result.outputPath = args[index]
		case strings.HasPrefix(argument, "-"):
			return options{}, fmt.Errorf("unknown option %q", argument)
		default:
			sources = append(sources, argument)
		}
	}
	if result.help && result.version {
		return options{}, fmt.Errorf("--help and --version cannot be used together")
	}
	if result.help || result.version {
		return result, nil
	}
	if len(sources) != 1 {
		return options{}, fmt.Errorf("exactly one SOURCE is required")
	}
	result.sourcePath = sources[0]
	if result.outputPath == "" {
		base := filepath.Base(result.sourcePath)
		result.outputPath = strings.TrimSuffix(base, filepath.Ext(base))
		if result.emitIR {
			result.outputPath += ".ll"
		}
	}
	return result, nil
}

func printUsage(writer io.Writer) {
	fmt.Fprintln(writer, "Usage: tanebi [OPTIONS] SOURCE")
	fmt.Fprintln(writer)
	fmt.Fprintln(writer, "Options:")
	fmt.Fprintln(writer, "  -o PATH      Write the output to PATH")
	fmt.Fprintln(writer, "  --emit-ir    Write LLVM IR without running Clang")
	fmt.Fprintln(writer, "  -h, --help   Show this help")
	fmt.Fprintln(writer, "  --version    Show the compiler version")
}

func pathsCollide(sourcePath string, outputPath string) (bool, error) {
	sourceAbsolute, err := filepath.Abs(sourcePath)
	if err != nil {
		return false, fmt.Errorf("resolve source path %q: %w", sourcePath, err)
	}
	outputAbsolute, err := filepath.Abs(outputPath)
	if err != nil {
		return false, fmt.Errorf("resolve output path %q: %w", outputPath, err)
	}
	if sourceAbsolute == outputAbsolute {
		return true, nil
	}

	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return false, fmt.Errorf("inspect source path %q: %w", sourcePath, err)
	}
	outputInfo, err := os.Stat(outputPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspect output path %q: %w", outputPath, err)
	}
	return os.SameFile(sourceInfo, outputInfo), nil
}
