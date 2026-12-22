package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/mdsclang/mdsc/internal/compiler"
)

const version = "0.1.0-dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "build":
		if err := runBuild(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "mdsc: %v\n", err)
			os.Exit(1)
		}
	case "version", "-v", "--version":
		fmt.Printf("mdsc %s\n", version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "mdsc: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func runBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	outPath := fs.String("o", "", "output Markdown file path (default: stdout)")
	check := fs.Bool("check", false, "verify output file matches compiled output without writing")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("expected exactly one input .mds file")
	}

	inPath := fs.Arg(0)
	out, err := compiler.CompileFile(inPath)
	if err != nil {
		return err
	}

	if *check {
		if *outPath == "" {
			return fmt.Errorf("--check requires -o <output.md>")
		}
		existing, err := os.ReadFile(*outPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", *outPath, err)
		}
		if !bytes.Equal(existing, []byte(out)) {
			return fmt.Errorf("%s is out of date; re-run mdsc build", *outPath)
		}
		return nil
	}

	if *outPath == "" {
		_, err = os.Stdout.WriteString(out)
		return err
	}
	return os.WriteFile(*outPath, []byte(out), 0o644)
}

func usage() {
	fmt.Print(`mdsc - Markdown Source Compiler

Usage:
  mdsc build <input.mds> [-o <output.md>] [--check]
  mdsc version
  mdsc help
`)
}
