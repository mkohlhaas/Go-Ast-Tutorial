//go:build exercise

package main

import "go/ast"

// declarationNames returns the top-level declared names in f in source order:
// every ValueSpec name, every TypeSpec name, and every FuncDecl name.
func declarationNames(f *ast.File) []string {
	// TODO: walk f.Decls and collect spec/decl names.
	return nil
}
