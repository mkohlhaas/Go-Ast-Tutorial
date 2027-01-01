//go:build exercise

package main

import "go/ast"

// unusedUnexported returns the sorted names of unexported top-level
// declarations in files that have zero identifier uses. Declaration
// identifiers must not count as uses, and methods are ignored.
func unusedUnexported(files []*ast.File) []string {
	// TODO: collect top-level decl idents, count uses excluding declaration
	// pointers, filter !ast.IsExported, sort.
	return nil
}
