//go:build exercise

package main

import (
	"go/token"
	"reflect"
	"testing"
)

func TestExercise10(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parseDir(fset, "../../examples/multi")
	if err != nil {
		t.Fatal(err)
	}
	files := pkgs["multipkg"]
	if len(files) == 0 {
		t.Fatal("parseDir did not find package multipkg")
	}
	if got, want := unusedUnexported(files), []string{"helper"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unusedUnexported = %v, want %v", got, want)
	}
}
