//go:build exercise

package main

import "go/ast"

// docText returns the doc comment text of the top-level *ast.FuncDecl named
// name, joining comment lines with "\n" (raw text, e.g. "// Greet ...").
// It returns "" if the function or its doc comment is missing.
func docText(f *ast.File, name string) string {
	// TODO: find the FuncDecl, walk its Doc.List, join c.Text.
	return ""
}

// detachDoc clears Doc on the top-level *ast.FuncDecl named name and reports
// whether the function was found.
func detachDoc(f *ast.File, name string) bool {
	// TODO: locate the FuncDecl and set Doc = nil.
	return false
}
