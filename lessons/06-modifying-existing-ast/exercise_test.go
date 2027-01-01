//go:build exercise

package main

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestExercise06(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../../examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if !removeImport(f, "math") {
		t.Error("removeImport(f, \"math\") = false, want true")
	}
	if removeImport(f, "math") {
		t.Error("second removeImport(f, \"math\") = true, want false")
	}
	if len(f.Imports) != 1 || f.Imports[0].Path.Value != `"fmt"` {
		t.Errorf("f.Imports after removal = %v, want only \"fmt\"", f.Imports)
	}

	if !removeTopLevelFunc(f, "Greet") {
		t.Error("removeTopLevelFunc(f, \"Greet\") = false, want true")
	}
	if removeTopLevelFunc(f, "Greet") {
		t.Error("second removeTopLevelFunc(f, \"Greet\") = true, want false")
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	src := buf.String()
	if strings.Contains(src, `"math"`) {
		t.Errorf("formatted output still imports math:\n%s", src)
	}
	if strings.Contains(src, "func Greet(") {
		t.Errorf("formatted output still contains Greet:\n%s", src)
	}
	if !strings.Contains(src, `"fmt"`) {
		t.Errorf("formatted output lost fmt import:\n%s", src)
	}
}
