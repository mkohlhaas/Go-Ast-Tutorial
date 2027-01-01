package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strconv"
)

func main() {
	// Lesson 06: Modifying an existing AST
	//
	// Key concepts:
	//   - AST nodes are mutable: you can change fields in place.
	//   - Renaming an identifier: change the .Name field of *ast.Ident.
	//     NOTE: ast.Ident is just a name token; it does not carry scope
	//     information, so renaming all uses of a name is textual/syntactic
	//     unless you resolve objects (see lesson 08).
	//   - Adding/removing imports: edit the import *ast.GenDecl's Specs (the
	//     printer prints Decls; f.Imports is only a convenience index).
	//   - Adding/removing statements: edit a *ast.BlockStmt.List []ast.Stmt.
	//   - After mutation, re-format with go/format.Node or go/format.Source.

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// --- 1. Rename an identifier everywhere it appears (syntactic rename) ---
	fmt.Println("=== Syntactic rename: debug -> verbose ===")
	renameIdent(f, "debug", "verbose")

	// Show the var block after rename.
	for _, decl := range f.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
			for _, spec := range gd.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for _, n := range vs.Names {
						fmt.Printf("  var name: %s\n", n.Name)
					}
				}
			}
		}
	}

	// --- 2. Add an import ---
	fmt.Println("\n=== Add import \"os\" ===")
	addImport(f, "os")
	fmt.Println("Imports after add:")
	for _, imp := range f.Imports {
		fmt.Printf("  %s\n", imp.Path.Value)
	}

	// --- 3. Add a statement to main's body ---
	fmt.Println("\n=== Add statement to main ===")
	addStatementToMain(f, "added statement")
	fmt.Println("main body statements:", len(findFunc(f, "main").Body.List))

	// --- 4. Remove a statement (remove the debug if-block) ---
	fmt.Println("\n=== Remove debug if-statement ===")
	removeDebugIf(f)
	fmt.Println("main body statements after removal:", len(findFunc(f, "main").Body.List))

	// --- Format and print the modified file ---
	fmt.Println("\n=== go/format.Node output (modified) ===")
	if err := format.Node(&stdoutWriter{}, fset, f); err != nil {
		fmt.Println("format error:", err)
		return
	}
	fmt.Println()

	// Expected output (excerpt):
	//   var name: version
	//   var name: verbose
	// Imports after add:
	//  "fmt"
	//  "math"
	//  "os"
	// main body statements: 7
	// main body statements after removal: 6
	// === go/format.Node output (modified) ===
	// package main
	// import (
	// 	"fmt"
	// 	"math"
	// 	"os"
	// )
	// ...
	// 	fmt.Println("added statement")
}

// renameIdent renames every *ast.Ident with the given old name to new name.
func renameIdent(f *ast.File, old, new string) {
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == old {
			id.Name = new
		}
		return true
	})
}

// addImport adds an import for the given package path if not already present.
// The import spec must live in a GenDecl in f.Decls; appending only to
// f.Imports updates the index but never reaches the printer.
func addImport(f *ast.File, path string) {
	for _, imp := range f.Imports {
		if imp.Path.Value == `"`+path+`"` {
			return // already imported
		}
	}
	spec := &ast.ImportSpec{
		Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(path)},
	}
	f.Imports = append(f.Imports, spec)

	// Insert into the existing import declaration, or create a new one.
	for _, decl := range f.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			gd.Specs = append(gd.Specs, spec)
			return
		}
	}
	f.Decls = append([]ast.Decl{&ast.GenDecl{
		Tok:   token.IMPORT,
		Specs: []ast.Spec{spec},
	}}, f.Decls...)
}

// findFunc returns the *ast.FuncDecl with the given name, or nil.
func findFunc(f *ast.File, name string) *ast.FuncDecl {
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Name.Name == name {
			return fd
		}
	}
	return nil
}

// addStatementToMain appends fmt.Println(msg) to main's body, building the
// string literal argument as a properly quoted BasicLit.
func addStatementToMain(f *ast.File, msg string) {
	mainFn := findFunc(f, "main")
	if mainFn == nil || mainFn.Body == nil {
		return
	}
	mainFn.Body.List = append(mainFn.Body.List, &ast.ExprStmt{
		X: &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent("fmt"),
				Sel: ast.NewIdent("Println"),
			},
			Args: []ast.Expr{
				&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(msg)},
			},
		},
	})
}

// removeDebugIf removes the if-statement that checks the (renamed) verbose var.
func removeDebugIf(f *ast.File) {
	mainFn := findFunc(f, "main")
	if mainFn == nil || mainFn.Body == nil {
		return
	}
	var kept []ast.Stmt
	for _, stmt := range mainFn.Body.List {
		ifStmt, ok := stmt.(*ast.IfStmt)
		if !ok {
			kept = append(kept, stmt)
			continue
		}
		// Check if the condition is an identifier named "verbose".
		if id, ok := ifStmt.Cond.(*ast.Ident); ok && id.Name == "verbose" {
			continue // drop it
		}
		kept = append(kept, stmt)
	}
	mainFn.Body.List = kept
}

// stdoutWriter is an io.Writer that writes to stdout.
type stdoutWriter struct{}

func (stdoutWriter) Write(p []byte) (int, error) {
	return fmt.Print(string(p))
}
