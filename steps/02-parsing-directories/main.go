package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// Step 02: Parsing directories
	//
	// Key concepts:
	//   - parser.ParseDir: parses all .go files in a directory into a package AST.
	//   - ast.Package: maps file name -> *ast.File for all files in a package.
	//   - parser.ParseDir returns only files belonging to the same package
	//     (as declared by their package clause); files with other package names
	//     are reported in the FirstError (or ignored with parser.AllErrors).

	fset := token.NewFileSet()

	// Parse the examples/multi directory (package multipkg).
	// parser.AllErrors makes it return all parse errors instead of stopping at the first.
	pkgs, err := parser.ParseDir(fset, "examples/multi", nil, parser.ParseComments|parser.AllErrors)
	if err != nil {
		fmt.Println("parse dir error:", err)
		return
	}

	// pkgs is a map keyed by package name -> *ast.Package.
	// Normally there is exactly one package per directory.
	for pkgName, pkg := range pkgs {
		fmt.Printf("=== Package: %s ===\n", pkgName)

		// pkg.Files maps file name -> *ast.File.
		for fname, f := range pkg.Files {
			fmt.Printf("  File: %s\n", fname)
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
	// ast.NewPackage (used in step 08) builds an ast.Package from an existing map.
	fmt.Println("\n=== Total files parsed ===")
	total := 0
	for _, pkg := range pkgs {
		total += len(pkg.Files)
	}
	fmt.Println(total)

	// Expected output (order of files may vary):
	// === Package: multipkg ===
	//   File: examples/multi/a.go
	//     Name: multipkg
	//     Declarations: 4
	//     type Person
	//     func SayHello
	//     func Add
	//   File: examples/multi/b.go
	//     Name: multipkg
	//     Declarations: 3
	//     func Subtract
	//     type Counter
	//     func Inc
	// === Total files parsed ===
	// 2
}
