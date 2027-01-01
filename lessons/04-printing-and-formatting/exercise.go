//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// formatSnippet formats arbitrary Go source bytes with go/format.Source.
func formatSnippet(src string) (string, error) {
	// TODO: wrap format.Source.
	return "", nil
}

// formatGreet formats only the Greet FuncDecl from f, preserving its doc
// comment with printer.CommentedNode and go/format.Node.
func formatGreet(f *ast.File, fset *token.FileSet) (string, error) {
	// TODO: find Greet, wrap it, and render to a bytes.Buffer.
	return "", nil
}
