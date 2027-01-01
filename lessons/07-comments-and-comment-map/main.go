package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// Lesson 07: Comments and comment map
	//
	// Key concepts:
	//   - ast.Comment: a single comment line/block (Text string, Pos/End).
	//   - ast.CommentGroup: a group of adjacent comments (List []*Comment).
	//   - ast.File.Comments: all comment groups in the file (decls carry their
	//     own Doc comments via .Doc field).
	//   - ast.NewCommentMap: builds a map from ast.Node -> []*ast.CommentGroup
	//     by associating comments with the nodes they precede/follow.
	//   - Attaching/detaching comments: set/clear .Doc on declarations or
	//     manipulate the CommentMap directly.

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// --- 1. Inspect comment groups attached to declarations ---
	fmt.Println("=== Declaration doc comments ===")
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Doc != nil {
				fmt.Printf("GenDecl doc (%s):\n", d.Tok)
				for _, c := range d.Doc.List {
					fmt.Printf("  %s at %s\n", c.Text, fset.Position(c.Pos()))
				}
			}
		case *ast.FuncDecl:
			if d.Doc != nil {
				fmt.Printf("FuncDecl %s doc:\n", d.Name.Name)
				for _, c := range d.Doc.List {
					fmt.Printf("  %s at %s\n", c.Text, fset.Position(c.Pos()))
				}
			}
		}
	}

	// --- 2. File-level comments ---
	fmt.Println("\n=== File-level comments (f.Comments) ===")
	for i, g := range f.Comments {
		fmt.Printf("Comment group %d:\n", i)
		for _, c := range g.List {
			fmt.Printf("  %s at %s\n", c.Text, fset.Position(c.Pos()))
		}
	}

	// --- 3. ast.NewCommentMap: associate comments with nodes ---
	fmt.Println("\n=== ast.NewCommentMap ===")
	cm := ast.NewCommentMap(fset, f, f.Comments)
	// The map keys are AST nodes; values are comment groups associated with them.
	// Iterate f.Decls (not the map) so the output order is deterministic.
	for _, decl := range f.Decls {
		if groups, ok := cm[decl]; ok {
			fmt.Printf("Node %T has %d comment group(s)\n", decl, len(groups))
		}
	}

	// Find comments associated with the Circle type declaration.
	for _, decl := range f.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.Name == "Circle" {
					if groups, ok := cm[ts]; ok {
						fmt.Printf("\nComments for type %s:\n", ts.Name.Name)
						for _, g := range groups {
							for _, c := range g.List {
								fmt.Printf("  %s\n", c.Text)
							}
						}
					}
				}
			}
		}
	}

	// --- 4. Attaching / detaching comments ---
	fmt.Println("\n=== Attaching/detaching comments ===")
	// Detach: clear the Doc comment from the Greet function.
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Name.Name == "Greet" {
			fmt.Println("Before detach - Greet doc:", fd.Doc != nil)
			fd.Doc = nil // detach
			fmt.Println("After detach - Greet doc:", fd.Doc != nil)
		}
	}

	// Attach: create a new comment group and set it as the doc of a decl.
	// Note: a synthesized comment has no source position (token.NoPos) and is
	// not in f.Comments, so this only attaches it to the AST node's Doc field;
	// printing it as source would additionally require valid positions and
	// adding it to f.Comments.
	newGroup := &ast.CommentGroup{
		List: []*ast.Comment{
			{Text: "// Added by tutorial lesson 07"},
		},
	}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Name.Name == "Area" {
			fd.Doc = newGroup // attach
			fmt.Println("Attached new doc comment to Area")
		}
	}

	// Expected output (excerpt):
	// === Declaration doc comments ===
	// GenDecl doc (type):
	//   // Circle represents a circle with a given radius.
	// ...
}
