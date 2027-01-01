//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

func TestExercise02(t *testing.T) {
	fset := token.NewFileSet()
	a, err := parser.ParseFile(fset, "../../examples/multi/a.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	wantA := []string{"Person", "SayHello", "Add"}
	if got := declarationNames(a); !reflect.DeepEqual(got, wantA) {
		t.Errorf("declarationNames(a.go) = %v, want %v", got, wantA)
	}

	pkgs, err := parseDir(fset, "../../examples/multi")
	if err != nil {
		t.Fatal(err)
	}
	files := pkgs["multipkg"]
	if len(files) != 2 {
		t.Fatalf("parseDir returned %d files for multipkg, want 2", len(files))
	}
	var b *ast.File
	for _, f := range files {
		if fset.Position(f.Pos()).Filename[len(fset.Position(f.Pos()).Filename)-4:] == "b.go" {
			b = f
		}
	}
	if b == nil {
		t.Fatal("b.go not found in multipkg")
	}
	wantB := []string{"Subtract", "Counter", "Inc", "helper"}
	if got := declarationNames(b); !reflect.DeepEqual(got, wantB) {
		t.Errorf("declarationNames(b.go) = %v, want %v", got, wantB)
	}
}
