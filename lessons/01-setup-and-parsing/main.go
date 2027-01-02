package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// Lesson 01: Setup and parsing
	//
	// Key concepts:
	//   - token.FileSet: tracks file positions (line/column/offset) across one or more files.
	//   - parser.ParseFile: parses a single Go source file into an *ast.File.
	//   - ast.File: the root of a Go AST; contains Name, Decl (decls), Imports, etc.
	//   - Positions: every AST node has Pos/End of type token.Pos, resolved via FileSet.
	//   - parser.SkipObjectResolution: modern parser flag that skips the
	//     deprecated, type-blind identifier resolution and keeps only syntax.

	// 1. Create a FileSet. It maps token.Pos values to actual file:line:column positions.
	fset := token.NewFileSet()

	// 2. Parse the sample file.
	// parser.ParseFile(fset, filename, src, mode) returns (*ast.File, error).
	// mode controls parser features (e.g., parser.ParseComments to keep comments).
	// SkipObjectResolution is the modern default for tooling: no deprecated
	// ast.Object resolution is attached to identifiers.
	src := "examples/input.go"
	f, err := parser.ParseFile(fset, src, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// 3. Inspect the top-level AST file node.
	fmt.Println("=== ast.File ===")
	fmt.Println("Package name:", f.Name.Name)             // main
	fmt.Println("File position:", fset.Position(f.Pos())) // examples/input.go:1:1
	fmt.Println("Number of declarations:", len(f.Decls))  // 7
	fmt.Println("Number of imports:", len(f.Imports))     // 2

	// 4. List imports with their positions.
	fmt.Println("\n=== Imports ===")
	for _, imp := range f.Imports {
		path := imp.Path.Value                                            // includes quotes, e.g. "fmt"
		fmt.Printf("  import %q at %s\n", path, fset.Position(imp.Pos())) // ["fmt", 'math']
	}

	// 5. List top-level declarations with their kind.
	fmt.Println("\n=== Top-level declarations ===")
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			// GenDecl groups const/var/type/import declarations.
			fmt.Printf("  GenDecl (tok=%s) at %s\n", d.Tok, fset.Position(d.Pos()))
			for _, spec := range d.Specs {
				fmt.Printf("    spec: %T\n", spec)
			}
		case *ast.FuncDecl:
			fmt.Printf("  FuncDecl %s at %s\n", d.Name.Name, fset.Position(d.Pos()))
		}
	}

	// === Top-level declarations ===
	//   GenDecl (tok=import) at examples/input.go:3:1
	//     spec: *ast.ImportSpec
	//     spec: *ast.ImportSpec
	//   GenDecl (tok=type) at examples/input.go:9:1
	//     spec: *ast.TypeSpec
	//   FuncDecl Area at examples/input.go:14:1
	//   FuncDecl Greet at examples/input.go:19:1
	//   GenDecl (tok=const) at examples/input.go:23:1
	//     spec: *ast.ValueSpec
	//     spec: *ast.ValueSpec
	//   GenDecl (tok=var) at examples/input.go:28:1
	//     spec: *ast.ValueSpec
	//     spec: *ast.ValueSpec
	//   FuncDecl main at examples/input.go:33:1

	// 6. Positions: convert token.Pos to human-readable file:line:column.
	// token.Pos is an int offset; fset.Position(p) resolves it.
	fmt.Println("\n=== Position example ===")
	fmt.Println("f.Pos() =", f.Pos())
	fmt.Println("Resolved:", fset.Position(f.Pos()))

	// === Position example ===
	// f.Pos() = 1
	// Resolved: examples/input.go:1:1
}
