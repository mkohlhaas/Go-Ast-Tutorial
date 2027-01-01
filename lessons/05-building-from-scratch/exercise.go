//go:build exercise

package main

import "go/ast"

// buildConstDecl returns a `const <name> = <value>` declaration as a GenDecl
// holding one ValueSpec with an int BasicLit value (e.g. name "Pi", "3").
func buildConstDecl(name, value string) *ast.GenDecl {
	// TODO: construct GenDecl/ValueSpec/Ident/BasicLit.
	return nil
}
