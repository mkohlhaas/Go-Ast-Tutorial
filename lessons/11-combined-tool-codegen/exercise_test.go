//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

func TestExercise11(t *testing.T) {
	const src = `package p

type Rect struct {
	Width, Height float64
	Circle
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := structFieldNames(f, "Rect"), []string{"Width", "Height"}; !reflect.DeepEqual(got, want) {
		t.Errorf("structFieldNames(Rect) = %v, want %v", got, want)
	}
	if got, want := stringFormat("Rect", []string{"Width", "Height"}), "Rect{Width:%v, Height:%v}"; got != want {
		t.Errorf("stringFormat = %q, want %q", got, want)
	}
	if got, want := stringFormat("Empty", nil), "Empty{}"; got != want {
		t.Errorf("stringFormat(Empty, nil) = %q, want %q", got, want)
	}
}
