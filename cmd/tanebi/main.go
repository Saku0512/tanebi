// Command tanebi compiles one Tanebi source file to a native executable.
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
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	sourcePath, outputPath, help, err := parseArguments(args)
	if help {
		printUsage(stderr)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		printUsage(stderr)
		return 2
	}
	collide, err := pathsCollide(sourcePath, outputPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: compare SOURCE and -o PATH: %v\n", err)
		return 2
	}
	if collide {
		fmt.Fprintln(stderr, "error: SOURCE and -o PATH must not be the same path or same file")
		return 2
	}

	input, err := os.ReadFile(sourcePath)
	if err != nil {
		fmt.Fprintf(stderr, "error: read %q: %v\n", sourcePath, err)
		return 1
	}
	if err := compiler.New("clang").Compile(context.Background(), sourcePath, input, outputPath); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func parseArguments(args []string) (sourcePath string, outputPath string, help bool, err error) {
	sources := make([]string, 0, 1)
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--help" || argument == "-h":
			return "", "", true, nil
		case argument == "-o":
			index++
			if index >= len(args) || args[index] == "" {
				return "", "", false, fmt.Errorf("-o requires PATH")
			}
			if outputPath != "" {
				return "", "", false, fmt.Errorf("-o may be specified only once")
			}
			outputPath = args[index]
		case strings.HasPrefix(argument, "-"):
			return "", "", false, fmt.Errorf("unknown option %q", argument)
		default:
			sources = append(sources, argument)
		}
	}
	if len(sources) != 1 {
		return "", "", false, fmt.Errorf("exactly one SOURCE is required")
	}
	if outputPath == "" {
		return "", "", false, fmt.Errorf("-o PATH is required")
	}
	return sources[0], outputPath, false, nil
}

func printUsage(writer io.Writer) {
	fmt.Fprintln(writer, "Usage: tanebi SOURCE -o PATH")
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
