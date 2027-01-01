//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

func TestExercise08(t *testing.T) {
	const src = `package p

func f() {
	for i := 0; i < 3; i++ {
		_ = i
	}
	for k, v := range []int{1, 2} {
		_, _ = k, v
	}
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	var forStmt *ast.ForStmt
	var rangeStmt *ast.RangeStmt
	ast.Inspect(f, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.ForStmt:
			forStmt = s
		case *ast.RangeStmt:
			rangeStmt = s
		}
		return true
	})
	if forStmt == nil || rangeStmt == nil {
		t.Fatal("test source did not contain ForStmt and RangeStmt")
	}

	if got, want := forInitNames(forStmt), []string{"i"}; !reflect.DeepEqual(got, want) {
		t.Errorf("forInitNames = %v, want %v", got, want)
	}
	if got, want := rangeDeclNames(rangeStmt), []string{"k", "v"}; !reflect.DeepEqual(got, want) {
		t.Errorf("rangeDeclNames = %v, want %v", got, want)
	}
}
