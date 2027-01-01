package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	// Lesson 02: Parsing directories
	//
	// Key concepts:
	//   - A Go package is a set of files sharing the same package clause
	//     (e.g. "package multipkg"), usually in one directory.
	//   - There is no modern stdlib "ParseDir": collect the .go files yourself
	//     with os.ReadDir and parse each with parser.ParseFile.
	//   - parser.SkipObjectResolution keeps the parse purely syntactic.
	//   - Grouping *ast.File values by f.Name.Name gives you the package view
	//     without using the deprecated ast.Package type.

	fset := token.NewFileSet()

	// Parse the examples/multi directory (package multipkg).
	pkgs, err := parseDir(fset, "examples/multi")
	if err != nil {
		fmt.Println("parse dir error:", err)
		return
	}

	// pkgs is keyed by package name -> []*ast.File.
	// Normally there is exactly one package per directory; sort for stable output.
	pkgNames := make([]string, 0, len(pkgs))
	for name := range pkgs {
		pkgNames = append(pkgNames, name)
	}
	sort.Strings(pkgNames)

	for _, pkgName := range pkgNames {
		files := pkgs[pkgName]
		fmt.Printf("=== Package: %s ===\n", pkgName)

		for _, f := range files {
			fmt.Printf("  File: %s\n", fset.Position(f.Pos()).Filename)
			fmt.Printf("    Name: %s\n", f.Name.Name)
			fmt.Printf("    Declarations: %d\n", len(f.Decls))

			// List each declaration across all files.
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							fmt.Printf("    type %s\n", s.Name.Name)
						case *ast.ValueSpec:
							for _, n := range s.Names {
								fmt.Printf("    value %s\n", n.Name)
							}
						}
					}
				case *ast.FuncDecl:
					fmt.Printf("    func %s\n", d.Name.Name)
				}
			}
		}
	}

	// Combine all files' declarations into one logical view.
	fmt.Println("\n=== Total files parsed ===")
	total := 0
	for _, files := range pkgs {
		total += len(files)
	}
	fmt.Println(total)

	// Expected output:
	// === Package: multipkg ===
	//   File: examples/multi/a.go
	//     Name: multipkg
	//     Declarations: 4
	//     type Person
	//     func SayHello
	//     func Add
	//   File: examples/multi/b.go
	//     Name: multipkg
	//     Declarations: 4
	//     func Subtract
	//     type Counter
	//     func Inc
	//     func helper
	// === Total files parsed ===
	// 2
}

// parseDir parses every .go file directly inside dir and groups the resulting
// files by package name. os.ReadDir returns entries sorted by filename, so the
// per-package file order is deterministic.
func parseDir(fset *token.FileSet, dir string) (map[string][]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pkgs := make(map[string][]*ast.File)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		filename := filepath.Join(dir, entry.Name())
		f, err := parser.ParseFile(fset, filename, nil,
			parser.ParseComments|parser.AllErrors|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		pkgs[f.Name.Name] = append(pkgs[f.Name.Name], f)
	}
	return pkgs, nil
}
