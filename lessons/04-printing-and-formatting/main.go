package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
)

func main() {
	// Lesson 04: Printing and formatting
	//
	// Key concepts:
	//   - ast.Print: writes a debug dump of an AST node (for debugging).
	//   - printer.Fprint / printer.Config: pretty-print an AST node to an
	//     io.Writer, preserving comments.
	//   - go/format.Source: format source bytes into canonical Go source.
	//   - go/format.Node: format an AST node into canonical gofmt-style
	//     source. For a whole *ast.File, comments from f.Comments are kept;
	//     for a partial node, wrap it in printer.CommentedNode with the
	//     comment groups to include.
	//   - printer.CommentedNode: wraps a node with its comment groups so
	//     comments are printed when formatting a partial node with go/format.Node.

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// --- ast.Print: debug dump of the whole file AST ---
	fmt.Println("=== ast.Print (truncated) ===")
	ast.Print(fset, f)
	// ast.Print output goes to stdout directly; it shows the tree structure.
	// It's intended for debugging, not for producing source code.

	// --- printer.Fprint: pretty print preserving comments ---
	fmt.Println("\n=== printer.Fprint (with comments) ===")
	printer.Fprint(&stdoutWriter{}, fset, f)
	// Note: printer.Fprint writes to an io.Writer. We use a small helper
	// below. Comments are preserved by the printer.

	// --- printer.Config: control mode, tab indent, tab width ---
	fmt.Println("\n=== printer.Config (tab indent=2) ===")
	cfg := printer.Config{
		Mode:     printer.UseSpaces | printer.TabIndent,
		Tabwidth: 2,
	}
	cfg.Fprint(&stdoutWriter{}, fset, f)

	// --- go/format.Source: format raw source bytes ---
	fmt.Println("\n=== go/format.Source ===")
	src := `package main

func main( ) {
	fmt.Println( "hello" )
}`
	out, err := format.Source([]byte(src))
	if err != nil {
		fmt.Println("format error:", err)
		return
	}
	fmt.Print(string(out))

	// --- go/format.Node: format an AST node ---
	fmt.Println("\n=== go/format.Node (function declaration) ===")
	// Find the Greet function and format just it.
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Name.Name == "Greet" {
			// Wrap in printer.CommentedNode to preserve the doc comment.
			cn := &printer.CommentedNode{Node: fd}
			if fd.Doc != nil {
				cn.Comments = []*ast.CommentGroup{fd.Doc}
			}
			format.Node(&stdoutWriter{}, fset, cn)
			fmt.Println()
		}
	}

	// Expected output (excerpt):
	// === go/format.Source ===
	// package main
	//
	// func main() {
	// 	fmt.Println("hello")
	// }
	// ...
}

// stdoutWriter is an io.Writer that writes to stdout.
type stdoutWriter struct{}

func (stdoutWriter) Write(p []byte) (int, error) {
	return fmt.Print(string(p))
}
