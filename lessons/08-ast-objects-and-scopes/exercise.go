//go:build exercise

package main

import "go/ast"

// rangeDeclNames returns the names declared with := by a RangeStmt
// (Key and/or Value when the RangeStmt's Tok is token.DEFINE).
func rangeDeclNames(stmt *ast.RangeStmt) []string {
	// TODO: check stmt.Tok == token.DEFINE and collect Key/Value idents.
	return nil
}

// forInitNames returns the names declared with := in a ForStmt's Init
// (a *ast.AssignStmt with Tok == token.DEFINE).
func forInitNames(stmt *ast.ForStmt) []string {
	// TODO: type-assert stmt.Init and collect Lhs idents.
	return nil
}
