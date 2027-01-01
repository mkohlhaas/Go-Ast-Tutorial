package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

const demo = `package demo

var x = 1

type T struct{ K int }

func f(param string) {
	x := param
	fmt.Println(x, T{K: 0})
}
`

func main() {
	// Lesson 08: What syntax alone can (and can't) resolve
	//
	// Key points:
	//   - go/ast gives you identifiers, positions, and structure — not meaning.
	//   - Modern tooling parses with parser.SkipObjectResolution; the old
	//     ast.Object/ast.Scope/ast.Package resolution APIs are deprecated
	//     because identifier resolution cannot be computed correctly without
	//     type information.
	//   - This lesson only *guesses* an identifier's syntactic role from its
	//     parent node. It does not build a scope stack or resolve uses.
	//   - Real resolution lives in go/types (types.Info.Defs, Uses, Scopes,
	//     ObjectOf). See Go-Types-Tutorial lessons 02, 04, 09; package loading
	//     is covered by Go-Packages-Tutorial.

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "demo.go", demo, parser.SkipObjectResolution)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// Walk with a parent stack (ast.Inspect calls the callback with nil on exit).
	fmt.Println("=== Identifiers and their syntactic role (context only) ===")
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok {
			var parent ast.Node
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			pos := fset.Position(id.Pos())
			fmt.Printf("  %-8s %d:%-2d %s\n", id.Name, pos.Line, pos.Column, identRole(id, parent))
		}
		stack = append(stack, n)
		return true
	})

	fmt.Println("\n=== What the syntax cannot tell you ===")
	fmt.Println("  - Both 'x' declarations (package var and local :=) show up as")
	fmt.Println("    declarations, but nothing links a later 'x' use to one of them;")
	fmt.Println("    without scopes/types you cannot tell which 'x' a use refers to.")
	fmt.Println("  - 'K' in T{K: 0} is a struct field key, but syntactically it looks")
	fmt.Println("    like an ordinary reference (T could be a map or a struct).")
	fmt.Println("  - 'fmt' could be an imported package name or a local variable.")
	fmt.Println("  - 'param' in the function body is resolved only by knowing the")
	fmt.Println("    function's parameter scope, not by its identifier text.")

	fmt.Println("\n=== Where to go next ===")
	fmt.Println("  go/types: types.Info{Defs, Uses, Scopes}, ObjectOf")
	fmt.Println("  Go-Types-Tutorial: lessons 02 (identifiers), 04 (objects/scopes),")
	fmt.Println("                     09 (running the type checker yourself)")
	fmt.Println("  Go-Packages-Tutorial: loading real packages")
}

// identRole guesses an identifier's syntactic role from its immediate parent
// node. It is intentionally shallow: no scope stack, no type information.
func identRole(id *ast.Ident, parent ast.Node) string {
	switch p := parent.(type) {
	case *ast.File:
		if p.Name == id {
			return "declaration (package)"
		}
	case *ast.AssignStmt:
		if p.Tok == token.DEFINE && containsExpr(p.Lhs, id) {
			return "declaration (:=)"
		}
	case *ast.ValueSpec:
		if containsIdent(p.Names, id) {
			return "declaration (var/const)"
		}
	case *ast.TypeSpec:
		if p.Name == id {
			return "declaration (type)"
		}
	case *ast.FuncDecl:
		if p.Name == id {
			return "declaration (func)"
		}
	case *ast.Field:
		if containsIdent(p.Names, id) {
			return "declaration (field/param)"
		}
	case *ast.SelectorExpr:
		if p.Sel == id {
			return "selector (.field)"
		}
	}
	return "reference (unresolved)"
}

func containsIdent(list []*ast.Ident, target *ast.Ident) bool {
	for _, id := range list {
		if id == target {
			return true
		}
	}
	return false
}

func containsExpr(list []ast.Expr, target *ast.Ident) bool {
	for _, expr := range list {
		if id, ok := expr.(*ast.Ident); ok && id == target {
			return true
		}
	}
	return false
}
