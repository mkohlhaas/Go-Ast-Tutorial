//go:build exercise

package main

import "go/ast"

// countFuncDecls returns the number of top-level *ast.FuncDecl nodes in f.
func countFuncDecls(f *ast.File) int {
	// TODO: inspect f.Decls (or walk with ast.Inspect).
	return 0
}

// importPath returns the unquoted import path of spec,
// e.g. `"fmt"` -> `fmt`.
func importPath(spec *ast.ImportSpec) string {
	// TODO: use strconv.Unquote or trim the surrounding quotes.
	return ""
}
