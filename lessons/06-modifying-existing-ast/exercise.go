//go:build exercise

package main

import "go/ast"

// removeImport removes the import with the given unquoted path (e.g. "math")
// from both f.Imports and the import *ast.GenDecl's Specs. It reports whether
// an import was removed.
func removeImport(f *ast.File, path string) bool {
	// TODO: update f.Imports and f.Decls. Remember that the printer prints
	// declarations, not f.Imports.
	return false
}

// removeTopLevelFunc removes the top-level *ast.FuncDecl named name from
// f.Decls and reports whether one was removed.
func removeTopLevelFunc(f *ast.File, name string) bool {
	// TODO: filter f.Decls in place.
	return false
}
