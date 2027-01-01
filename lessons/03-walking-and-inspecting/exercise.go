//go:build exercise

package main

import "go/ast"

// countCalls returns the number of *ast.CallExpr nodes in f.
func countCalls(f *ast.File) int {
	// TODO: use ast.Inspect or a custom ast.Visitor.
	return 0
}

// identifierNames returns all *ast.Ident names in ast.Inspect traversal order.
func identifierNames(f *ast.File) []string {
	// TODO: collect names during traversal.
	return nil
}
