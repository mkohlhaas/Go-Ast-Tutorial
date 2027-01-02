//go:build exercise

package main

import (
	"go/ast"
	"log"
	"strconv"
)

// countFuncDecls returns the number of top-level *ast.FuncDecl nodes in f.
func countFuncDecls(f *ast.File) int {
	var count int
	for _, decl := range f.Decls {
		if _, ok := decl.(*ast.FuncDecl); ok {
			count = count + 1
		}
	}
	return count
}

// e.g. `"fmt"` -> `fmt`.
func importPath(spec *ast.ImportSpec) string {
	p, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		log.Fatal(err)
	}
	return p
}
