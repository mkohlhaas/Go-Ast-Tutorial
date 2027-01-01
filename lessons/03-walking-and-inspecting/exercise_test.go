//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestExercise03(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../../examples/input.go", nil,
		parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := countCalls(f); got != 6 {
		t.Errorf("countCalls = %d, want 6", got)
	}
	names := identifierNames(f)
	if len(names) != 45 {
		t.Errorf("len(identifierNames) = %d, want 45", len(names))
	}
	if len(names) > 0 && names[0] != "main" {
		t.Errorf("identifierNames[0] = %q, want %q", names[0], "main")
	}
	circles := 0
	for _, name := range names {
		if name == "Circle" {
			circles++
		}
	}
	if circles != 2 {
		t.Errorf("number of Circle identifiers = %d, want 2", circles)
	}
}
