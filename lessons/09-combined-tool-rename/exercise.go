//go:build exercise

package main

import "go/ast"

// renameIdentifiers renames every *ast.Ident named oldName to newName and
// returns the number of identifiers changed.
func renameIdentifiers(f *ast.File, oldName, newName string) int {
	// TODO: walk all identifiers with ast.Inspect.
	return 0
}

// renameExceptSelectors renames identifiers named oldName to newName but
// leaves SelectorExpr.Sel identifiers untouched. It returns the number
// changed. Parent context is needed to tell a selector field from other
// identifiers.
func renameExceptSelectors(f *ast.File, oldName, newName string) int {
	// TODO: track parents (e.g. with an enter/exit stack in ast.Inspect)
	// and skip ids that are the Sel of a *ast.SelectorExpr.
	return 0
}
