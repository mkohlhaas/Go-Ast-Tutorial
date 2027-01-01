//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestExercise04(t *testing.T) {
	got, err := formatSnippet("package main\nfunc main( ) {}\n")
	if err != nil {
		t.Fatalf("formatSnippet: %v", err)
	}
	want := "package main\n\nfunc main() {}\n"
	if got != want {
		t.Errorf("formatSnippet = %q, want %q", got, want)
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../../examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	src, err := formatGreet(f, fset)
	if err != nil {
		t.Fatalf("formatGreet: %v", err)
	}
	wantGreet := `// Greet returns a greeting for the given name.
func Greet(name string) string {
	return "Hello, " + name
}`
	if strings.TrimSpace(src) != wantGreet {
		t.Errorf("formatGreet =\n%s\nwant:\n%s", strings.TrimSpace(src), wantGreet)
	}
}
