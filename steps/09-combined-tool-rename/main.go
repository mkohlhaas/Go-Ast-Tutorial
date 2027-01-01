package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
)

func main() {
	// Step 09: Combined tool - rename an identifier across an AST
	//
	// This is a mini refactoring tool: it renames an identifier (syntactic
	// rename across all *ast.Ident nodes with matching name) in a package,
	// then prints the formatted result.
	//
	// NOTE: This is a purely syntactic rename — it renames every identifier
	// with the matching text, regardless of scope. For a scope-aware rename
	// you'd need go/types (see sibling Go-Packages-Tutorial).

	if len(osArgs()) < 3 {
		fmt.Println("Usage: go run ./steps/09-combined-tool-rename <file> <old> <new>")
		fmt.Println("Example: go run ./steps/09-combined-tool-rename examples/input.go debug verbose")
		return
	}
	args := osArgs()
	filePath, oldName, newName := args[0], args[1], args[2]

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// Count occurrences before rename.
	before := countIdent(f, oldName)

	// Rename every identifier matching oldName.
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == oldName {
			id.Name = newName
		}
		return true
	})

	after := countIdent(f, newName)

	// The counts include declaration identifiers as well as uses.
	fmt.Printf("Renamed %q -> %q: %d identifier(s) before, %d after\n",
		oldName, newName, before, after)

	// Print formatted output.
	fmt.Println("\n=== Formatted output ===")
	if err := format.Node(&stdoutWriter{}, fset, f); err != nil {
		fmt.Println("format error:", err)
		return
	}

	// Expected output (example):
	// Renamed "debug" -> "verbose": 2 identifier(s) before, 2 after
	// === Formatted output ===
	// package main
	// ...
	// 	verbose   = false
	// ...
	// 	if verbose {
	// 		fmt.Println("debug mode on")
	// 	}
}

// countIdent counts the number of *ast.Ident nodes with the given name.
func countIdent(f *ast.File, name string) int {
	n := 0
	ast.Inspect(f, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && id.Name == name {
			n++
		}
		return true
	})
	return n
}

// osArgs returns the command-line arguments without the program path.
// os is part of the standard library.
func osArgs() []string {
	return os.Args[1:]
}

// stdoutWriter is an io.Writer that writes to stdout.
type stdoutWriter struct{}

func (stdoutWriter) Write(p []byte) (int, error) {
	return fmt.Print(string(p))
}
