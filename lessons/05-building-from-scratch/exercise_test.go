//go:build exercise

package main

import (
	"bytes"
	"go/format"
	"go/token"
	"strings"
	"testing"
)

func TestExercise05(t *testing.T) {
	decl := buildConstDecl("Pi", "3")
	if decl == nil {
		t.Fatal("buildConstDecl returned nil")
	}
	if decl.Tok != token.CONST {
		t.Errorf("Tok = %v, want token.CONST", decl.Tok)
	}
	if len(decl.Specs) != 1 {
		t.Fatalf("len(Specs) = %d, want 1", len(decl.Specs))
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, token.NewFileSet(), decl); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.TrimSpace(buf.String()), "const Pi = 3"; got != want {
		t.Errorf("formatted decl = %q, want %q", got, want)
	}
}
