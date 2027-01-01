package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// Lesson 03: Walking and inspecting the AST
	//
	// Key concepts:
	//   - ast.Node: interface implemented by every AST node (Pos() method).
	//   - ast.Inspect: calls a callback for each node in depth-first order;
	//     returning false stops traversal of that node's children.
	//   - ast.Walk: walks the AST using an ast.Visitor (Visit method returns
	//     the next visitor or nil to stop).
	//   - ast.Filter: a predicate func(name string) bool used with
	//     ast.FilterDecl/ast.FilterFile/ast.FilterPackage. It trims declared
	//     names (fields, methods, top-level names) in place; it filters names,
	//     not node kinds.
	//   - Common node types: *ast.File, *ast.FuncDecl, *ast.GenDecl,
	//     *ast.TypeSpec, *ast.ValueSpec, *ast.Ident, *ast.CallExpr,
	//     *ast.SelectorExpr, *ast.BinaryExpr, *ast.StructType, etc.

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "examples/input.go", nil,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// --- ast.Inspect ---
	fmt.Println("=== ast.Inspect: all identifiers ===")
	count := 0
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			count++
			fmt.Printf("  ident %q at %s\n", id.Name, fset.Position(id.Pos()))
		}
		// Return true to keep visiting children.
		return true
	})
	fmt.Println("Total identifiers visited:", count)

	// --- ast.Inspect with early stop ---
	fmt.Println("\n=== ast.Inspect: stop after first FuncDecl ===")
	ast.Inspect(f, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncDecl); ok {
			fmt.Println("  found a FuncDecl, stopping traversal of this subtree")
			return false // don't walk into the function body
		}
		return true
	})

	// --- ast.Walk with a custom Visitor ---
	fmt.Println("\n=== ast.Walk: custom visitor counting FuncDecls ===")
	// ast.Visitor requires a Visit(node ast.Node) ast.Visitor method.
	// Returning the visitor continues traversal of children; returning nil stops.
	fc := &funcCounter{}
	ast.Walk(fc, f)
	fmt.Println("FuncDecl count via ast.Walk:", fc.count)

	// --- Filtering with ast.Filter ---
	fmt.Println("\n=== ast.Filter: FilterDecl keeping only the name Greet ===")
	// ast.Filter is a predicate func(name string) bool used with ast.FilterDecl/
	// ast.FilterFile/ast.FilterPackage. It trims declared names in place and
	// reports whether any declared names remain. Here the only top-level name
	// in Greet's FuncDecl is "Greet", so the declaration is kept unchanged.
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Name.Name == "Greet" {
			kept := ast.FilterDecl(fd, ast.Filter(func(name string) bool {
				return name == "Greet"
			}))
			fmt.Println("FilterDecl kept declaration:", kept)
		}
	}

	// Count CallExpr nodes using a simple visitor.
	callCount := 0
	ast.Walk(callCounterVisitor{count: &callCount}, f)
	fmt.Println("CallExpr count:", callCount)

	// --- Common node type examples ---
	fmt.Println("\n=== Common node types ===")
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncDecl:
			fmt.Println("  FuncDecl")
		case *ast.GenDecl:
			fmt.Println("  GenDecl")
		case *ast.TypeSpec:
			fmt.Println("  TypeSpec")
		case *ast.ValueSpec:
			fmt.Println("  ValueSpec")
		case *ast.StructType:
			fmt.Println("  StructType")
		case *ast.CallExpr:
			fmt.Println("  CallExpr")
		}
		return true
	})

	// Expected output (excerpt):
	// === ast.Inspect: all identifiers ===
	//   ident "fmt" at ...
	//   ident "math" at ...
	//   ...
	// Total identifiers visited: 45
	// ...
	// CallExpr count: 6
}

// funcCounter implements ast.Visitor, counting FuncDecl nodes.
type funcCounter struct {
	count int
}

func (fc *funcCounter) Visit(n ast.Node) ast.Visitor {
	if _, ok := n.(*ast.FuncDecl); ok {
		fc.count++
	}
	return fc // continue walking children
}

// callCounterVisitor counts CallExpr nodes.
type callCounterVisitor struct {
	count *int
}

func (v callCounterVisitor) Visit(n ast.Node) ast.Visitor {
	if _, ok := n.(*ast.CallExpr); ok {
		*v.count++
	}
	return v // keep walking children
}
