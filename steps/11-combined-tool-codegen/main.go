package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

func main() {
	// Step 11: Combined tool - code generation
	//
	// Generates a String() method for a struct by inspecting the AST.
	//
	// Given a struct type, it generates:
	//   func (s StructName) String() string {
	//      return fmt.Sprintf("StructName{Field1: %v, Field2: %v}", s.Field1, s.Field2)
	//   }
	//
	// It reads the target file from examples/, finds the named struct, and
	// prints the generated method formatted with go/format.Node.

	if len(osArgs()) < 2 {
		fmt.Println("Usage: go run ./steps/11-combined-tool-codegen <file> <structName>")
		fmt.Println("Example: go run ./steps/11-combined-tool-codegen examples/input.go Circle")
		return
	}
	filePath, structName := osArgs()[0], osArgs()[1]

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// Find the struct type declaration.
	var structType *ast.StructType
	ast.Inspect(f, func(n ast.Node) bool {
		if gd, ok := n.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.Name == structName {
					if st, ok := ts.Type.(*ast.StructType); ok {
						structType = st
					}
				}
			}
		}
		return true
	})

	if structType == nil {
		fmt.Printf("struct %s not found in %s\n", structName, filePath)
		return
	}

	// Build the field list for the Sprintf format string and args.
	// e.g. "Circle{Radius: %v}" and s.Radius
	var fields []*ast.Field
	if structType.Fields != nil {
		fields = structType.Fields.List
	}

	// Build format string: "StructName{Field1: %v, Field2: %v}"
	formatStr := structName + "{"
	argsList := []ast.Expr{}
	for i, field := range fields {
		names := field.Names
		if len(names) == 0 {
			// Anonymous/embedded field - skip for simplicity
			continue
		}
		for _, nm := range names {
			formatStr += nm.Name + ":%v"
			// argument: s.Field
			argsList = append(argsList, &ast.SelectorExpr{
				X:   ast.NewIdent("s"), // receiver variable name
				Sel: ast.NewIdent(nm.Name),
			})
			if !(i == len(fields)-1 && len(names) == 1) {
				formatStr += ", "
			}
		}
	}
	if len(fields) == 0 {
		formatStr += "}"
	} else {
		formatStr += "}"
	}

	// Receiver: (s StructName)
	recvVar := ast.NewIdent("s")
	recvType := ast.NewIdent(structName)

	// Build: return fmt.Sprintf(formatStr, args...)
	callArgs := []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `"` + formatStr + `"`}}
	callArgs = append(callArgs, argsList...)

	body := &ast.BlockStmt{
		List: []ast.Stmt{
			&ast.ReturnStmt{
				Results: []ast.Expr{
					&ast.CallExpr{
						Fun: &ast.SelectorExpr{
							X:   ast.NewIdent("fmt"),
							Sel: ast.NewIdent("Sprintf"),
						},
						Args: callArgs,
					},
				},
			},
		},
	}

	method := &ast.FuncDecl{
		Recv: &ast.FieldList{
			List: []*ast.Field{
				{Names: []*ast.Ident{recvVar}, Type: recvType},
			},
		},
		Name: ast.NewIdent("String"),
		Type: &ast.FuncType{
			Results: &ast.FieldList{
				List: []*ast.Field{{Type: ast.NewIdent("string")}},
			},
		},
		Body: body,
	}

	fmt.Printf("=== Generated String() method for %s ===\n", structName)
	// Wrap the method in a complete file so go/format applies full gofmt
	// styling (formatting a single partial node can wrap oddly).
	genFile := &ast.File{
		Name:  ast.NewIdent("gen"),
		Decls: []ast.Decl{method},
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, genFile); err != nil {
		fmt.Println("format error:", err)
		return
	}
	// Print only the generated method declaration (skip the package line).
	genSrc := buf.String()
	afterPkg := false
	for _, line := range strings.Split(genSrc, "\n") {
		if strings.HasPrefix(line, "package") {
			continue
		}
		if line == "" && !afterPkg {
			continue
		}
		afterPkg = true
		fmt.Println(line)
	}

	// Expected output (for Circle with Radius float64):
	// func (s Circle) String() string {
	// 	return fmt.Sprintf("Circle{Radius:%v}", s.Radius)
	// }
}

// osArgs returns the command-line arguments without the program path.
// os is part of the standard library.
func osArgs() []string {
	return os.Args[1:]
}
