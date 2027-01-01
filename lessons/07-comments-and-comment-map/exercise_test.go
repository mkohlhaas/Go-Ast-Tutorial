//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestExercise07(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../../examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	got := docText(f, "Greet")
	if !strings.Contains(got, "// Greet returns a greeting for the given name.") {
		t.Errorf("docText(Greet) = %q, want it to contain the Greet doc comment", got)
	}
	if got := docText(f, "Missing"); got != "" {
		t.Errorf("docText(Missing) = %q, want empty", got)
	}

	if !detachDoc(f, "Greet") {
		t.Error("detachDoc(Greet) = false, want true")
	}
	if got := docText(f, "Greet"); got != "" {
		t.Errorf("docText(Greet) after detach = %q, want empty", got)
	}
	if detachDoc(f, "Missing") {
		t.Error("detachDoc(Missing) = true, want false")
	}
}
