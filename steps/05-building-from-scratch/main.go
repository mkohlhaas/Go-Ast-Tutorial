package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
)

func main() {
	// Step 05: Building an AST from scratch
	//
	// Key concepts:
	//   - ast.File: root node (Name, Decls, Imports).
	//   - ast.GenDecl: generic declaration (const/var/type/import), with Tok
	//     token and Specs []ast.Spec.
	//   - ast.FuncDecl: function declaration (Recv, Name, Type, Body).
	//   - ast.FuncType: function type (Params, Results).
	//   - ast.FieldList / ast.Field: parameters, results, struct fields.
	//   - ast.Ident: identifier; ast.NewIdent(name) creates one.
	//   - ast.Object / ast.NewObj: symbol table entries (used in scopes).
	//   - ast.NewPackage: builds an ast.Package from a map of files.

	fset := token.NewFileSet()

	// --- Build a package clause: package main ---
	name := ast.NewIdent("main")

	// --- Build an import: import "fmt" ---
	importDecl := &ast.GenDecl{
		Tok: token.IMPORT,
		Specs: []ast.Spec{
			&ast.ImportSpec{
				Path: &ast.BasicLit{
					Kind:  token.STRING,
					Value: `"fmt"`,
				},
			},
		},
	}

	// --- Build a var declaration: var x int = 42 ---
	varDecl := &ast.GenDecl{
		Tok: token.VAR,
		Specs: []ast.Spec{
			&ast.ValueSpec{
				Names: []*ast.Ident{ast.NewIdent("x")},
				Type:  ast.NewIdent("int"),
				Values: []ast.Expr{
					&ast.BasicLit{Kind: token.INT, Value: "42"},
				},
			},
		},
	}

	// --- Build a type declaration: type Point struct { X, Y int } ---
	typeDecl := &ast.GenDecl{
		Tok: token.TYPE,
		Specs: []ast.Spec{
			&ast.TypeSpec{
				Name: ast.NewIdent("Point"),
				Type: &ast.StructType{
					Fields: &ast.FieldList{
						List: []*ast.Field{
							{
								Names: []*ast.Ident{ast.NewIdent("X"), ast.NewIdent("Y")},
								Type:  ast.NewIdent("int"),
							},
						},
					},
				},
			},
		},
	}

	// --- Build a function: func Add(a, b int) int { return a + b } ---
	addFunc := &ast.FuncDecl{
		Name: ast.NewIdent("Add"),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					{
						Names: []*ast.Ident{ast.NewIdent("a"), ast.NewIdent("b")},
						Type:  ast.NewIdent("int"),
					},
				},
			},
			Results: &ast.FieldList{
				List: []*ast.Field{
					{Type: ast.NewIdent("int")},
				},
			},
		},
		Body: &ast.BlockStmt{
			List: []ast.Stmt{
				&ast.ReturnStmt{
					Results: []ast.Expr{
						&ast.BinaryExpr{
							X:   ast.NewIdent("a"),
							Op:  token.ADD,
							Y:   ast.NewIdent("b"),
						},
					},
				},
			},
		},
	}

	// --- Assemble the file ---
	file := &ast.File{
		Name:  name,
		Decls: []ast.Decl{importDecl, varDecl, typeDecl, addFunc},
	}

	// Print the AST for debugging.
	fmt.Println("=== ast.Print (built-from-scratch file) ===")
	ast.Print(fset, file)

	// Format the file into Go source.
	fmt.Println("\n=== go/format.Node output ===")
	if err := format.Node(&stdoutWriter{}, fset, file); err != nil {
		fmt.Println("format error:", err)
		return
	}
	fmt.Println()

	// --- ast.NewObj / ast.Object example ---
	fmt.Println("=== ast.Object / ast.NewObj ===")
	// ast.Object is a symbol-table entry; ast.NewObj(kind, name) creates one.
	obj := ast.NewObj(ast.Var, "x")
	fmt.Println("Object kind:", obj.Kind)      // ast.Var
	fmt.Println("Object name:", obj.Name)      // x
	fmt.Println("Object is exported:", ast.IsExported(obj.Name))

	// ast.IsExported reports whether an identifier starts with a capital letter.
	fmt.Println("IsExported(Add):", ast.IsExported("Add"))
	fmt.Println("IsExported(add):", ast.IsExported("add"))

	// Expected output (excerpt):
	// === ast.Print (built-from-scratch file) ===
	// 0: *ast.File {
	//   1: .  Name: *ast.Ident {
	//   ...
	// === go/format.Node output ===
	// package main
	//
	// import "fmt"
	//
	// var x int = 42
	//
	// type Point struct {
	// 	X int
	// 	Y int
	// }
	//
	// func Add(a int, b int) int {
	// 	return a + b
	// }
}

// stdoutWriter is an io.Writer that writes to stdout.
type stdoutWriter struct{}

func (stdoutWriter) Write(p []byte) (int, error) {
	return fmt.Print(string(p))
}
