//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestExercise01(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../../examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := countFuncDecls(f); got != 3 {
		t.Errorf("countFuncDecls = %d, want 3", got)
	}
	if got := len(f.Imports); got != 2 {
		t.Errorf("len(f.Imports) = %d, want 2", got)
	}
	if got := importPath(f.Imports[0]); got != "fmt" {
		t.Errorf("importPath(f.Imports[0]) = %q, want %q", got, "fmt")
	}
	if got := importPath(f.Imports[1]); got != "math" {
		t.Errorf("importPath(f.Imports[1]) = %q, want %q", got, "math")
	}
	if got := len(f.Comments); got != 3 {
		t.Errorf("len(f.Comments) = %d, want 3", got)
	}
}
