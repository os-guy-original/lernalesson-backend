package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/os-guy-original/lernalesson-backend/internal/bundle"
	"github.com/os-guy-original/lernalesson-backend/internal/course"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "validate":
		if len(os.Args) != 3 {
			usage()
			os.Exit(2)
		}
		if _, err := course.Compile(os.Args[2]); err != nil {
			fail(err)
		}
		fmt.Println("ok")
	case "build":
		out, dir, err := parseBuildArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			usage()
			os.Exit(2)
		}
		compiled, err := course.Compile(dir)
		if err != nil {
			fail(err)
		}
		result, err := bundle.Build(compiled)
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, result.Bundle, 0o644); err != nil {
			fail(err)
		}
		fmt.Printf("wrote %s (%d bytes)\n", out, len(result.Bundle))
		for _, p := range result.Packs {
			dest := filepath.Join(filepath.Dir(out), filepath.FromSlash(p.Path))
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				fail(err)
			}
			if err := os.WriteFile(dest, p.Bytes, 0o644); err != nil {
				fail(err)
			}
			fmt.Printf("wrote %s (%d bytes, %d assets)\n", dest, len(p.Bytes), p.Assets)
		}
	case "version", "-v", "--version":
		fmt.Println("lernactl", version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}

func parseBuildArgs(args []string) (out, dir string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-o" || a == "--output" {
			i++
			if i >= len(args) {
				return "", "", fmt.Errorf("%s needs a path", a)
			}
			if out != "" {
				return "", "", errors.New("output path given twice")
			}
			out = args[i]
			continue
		}
		if strings.HasPrefix(a, "-") {
			return "", "", fmt.Errorf("unknown flag %s", a)
		}
		if dir != "" {
			return "", "", errors.New("only one course directory is allowed")
		}
		dir = a
	}
	if dir == "" {
		return "", "", errors.New("course directory is required")
	}
	if out == "" {
		return "", "", errors.New("output path is required (-o)")
	}
	return out, dir, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  lernactl validate <course-dir>
  lernactl build <course-dir> -o <file.lern>
  lernactl version`)
}
