//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func parseInput(t *testing.T) (*ast.File, *token.FileSet) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../../examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return f, fset
}

func TestExercise09RenameAll(t *testing.T) {
	f, _ := parseInput(t)
	if got := renameIdentifiers(f, "debug", "verbose"); got != 2 {
		t.Errorf("renameIdentifiers(debug->verbose) = %d, want 2", got)
	}
	var sawOld, sawNew bool
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if id.Name == "debug" {
				sawOld = true
			}
			if id.Name == "verbose" {
				sawNew = true
			}
		}
		return true
	})
	if sawOld || !sawNew {
		t.Errorf("after rename: sawOld=%v, sawNew=%v; want false, true", sawOld, sawNew)
	}
}

func TestExercise09SkipSelectors(t *testing.T) {
	f, _ := parseInput(t)
	if got := renameExceptSelectors(f, "Radius", "R"); got == 0 {
		t.Fatal("renameExceptSelectors changed no identifiers, want >0")
	}

	selectorsWithRadius, fieldNamedR, keyNamedR := 0, false, false
	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.SelectorExpr:
			if node.Sel.Name == "Radius" {
				selectorsWithRadius++
			}
		case *ast.TypeSpec:
			if st, ok := node.Type.(*ast.StructType); ok {
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						if name.Name == "R" {
							fieldNamedR = true
						}
					}
				}
			}
		case *ast.CompositeLit:
			for _, elt := range node.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "R" {
						keyNamedR = true
					}
				}
			}
		}
		return true
	})
	if selectorsWithRadius != 2 {
		t.Errorf("selector fields named Radius = %d, want 2 (selectors must be untouched)", selectorsWithRadius)
	}
	if !fieldNamedR {
		t.Error("struct field Radius was not renamed to R")
	}
	if !keyNamedR {
		t.Error("composite literal key Radius was not renamed to R")
	}
}
