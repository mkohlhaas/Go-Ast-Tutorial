package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// Step 08: AST objects and scopes (pure go/ast, NO go/types)
	//
	// Key concepts:
	//   - ast.Object: a symbol table entry (Name, Kind, Decl, Data, Type,
	//     etc.). Kinds: ast.Pkg, ast.Typ, ast.Var, ast.Con, ast.Fun, ast.Bad,
	//     ast.Lbl.
	//   - ast.Scope: a symbol table linking objects; has Objects map,
	//     Parent/Child scopes, and a lookup method.
	//   - ast.Package: top-level container (Name, Files map, Scope).
	//   - ast.NewPackage: builds an ast.Package from a map of files and
	//     creates the package-level scope from all files' declarations.
	//     Note: it requires an importer to resolve imported identifiers,
	//     which needs go/types; this tutorial builds the package scope
	//     manually to stay strictly at the go/ast level.
	//   - Symbol resolution: scope.Lookup(name) walks up the scope chain
	//     (local -> package -> universe) to find an object.
	//   - NOTE: go/ast only gives syntactic/object info, not type info.
	//     For type checking you need go/types (covered in the sibling
	//     Go-Packages-Tutorial).

	// --- Parse the multi-file package ---
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, "examples/multi", nil, parser.ParseComments)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}

	// There should be exactly one package: multipkg.
	var target *ast.Package
	for _, pkg := range pkgs {
		target = pkg
		break
	}
	if target == nil {
		fmt.Println("no package found")
		return
	}

	fmt.Printf("Package name: %s\n", target.Name)
	fmt.Printf("Files: ")
	for fname := range target.Files {
		fmt.Printf("%s ", fname)
	}
	fmt.Println()

	// --- Build an ast.Package explicitly from the files ---
	// ast.NewPackage(fset, files, importer, universe) also builds a package
	// scope, but it requires an importer to resolve imported identifiers
	// (e.g. "fmt", "string"), which needs go/types. To keep this tutorial
	// strictly at the go/ast level, we build the package scope manually from
	// each file's top-level declarations.
	//
	// ast.Package groups files by package name and exposes the package-level
	// Scope whose Objects are the top-level declared symbols.
	files := make(map[string]*ast.File)
	for fname, f := range target.Files {
		files[fname] = f
	}
	builtPkg := &ast.Package{
		Name:  target.Name,
		Files: files,
		Scope: ast.NewScope(nil),
	}
	// Populate the package scope with each file's top-level objects.
	for _, f := range files {
		for _, obj := range f.Scope.Objects {
			builtPkg.Scope.Insert(obj)
		}
	}
	fmt.Println("\n=== Package-level objects (built from file scopes) ===")
	fmt.Printf("Package: %s\n", builtPkg.Name)
	fmt.Printf("Scope objects at package level: %d\n", len(builtPkg.Scope.Objects))

	// --- List package-level objects ---
	fmt.Println("\n=== Package-level objects ===")
	for name, obj := range builtPkg.Scope.Objects {
		fmt.Printf("  %-12s kind=%-6s decl=%T\n", name, obj.Kind, obj.Decl)
	}

	// --- ast.Object kinds ---
	fmt.Println("\n=== ast.Object kind constants ===")
	fmt.Println("ast.Bad  =", ast.Bad)
	fmt.Println("ast.Pkg  =", ast.Pkg)
	fmt.Println("ast.Con  =", ast.Con)
	fmt.Println("ast.Typ  =", ast.Typ)
	fmt.Println("ast.Var  =", ast.Var)
	fmt.Println("ast.Fun  =", ast.Fun)
	fmt.Println("ast.Lbl  =", ast.Lbl)

	// --- Symbol resolution: scope.Lookup ---
	fmt.Println("\n=== scope.Lookup examples ===")
	// Look up a type declared in the package.
	if obj := builtPkg.Scope.Lookup("Person"); obj != nil {
		fmt.Printf("Lookup Person: %s (kind=%v)\n", obj.Name, obj.Kind)
	}
	if obj := builtPkg.Scope.Lookup("Add"); obj != nil {
		fmt.Printf("Lookup Add: %s (kind=%v)\n", obj.Name, obj.Kind)
	}
	if obj := builtPkg.Scope.Lookup("Counter"); obj != nil {
		fmt.Printf("Lookup Counter: %s (kind=%v)\n", obj.Name, obj.Kind)
	}
	// Not found returns nil.
	if obj := builtPkg.Scope.Lookup("DoesNotExist"); obj == nil {
		fmt.Println("Lookup DoesNotExist: not found (nil)")
	}

	// --- Inspect a single object's fields ---
	fmt.Println("\n=== Object field details ===")
	if obj := builtPkg.Scope.Lookup("Person"); obj != nil {
		fmt.Printf("Name: %s\n", obj.Name)
		fmt.Printf("Kind: %v\n", obj.Kind)
		if obj.Decl != nil {
			fmt.Printf("Decl type: %T\n", obj.Decl)
		}
	}

	// --- Note about scope hierarchy ---
	fmt.Println("\n=== Scope hierarchy note ===")
	fmt.Println("Package scope has no parent in this simple model.")
	fmt.Println("In full programs, each function body creates a child scope,")
	fmt.Println("and the universe scope (ast.Univ) is the ultimate parent.")

	// Expected output (excerpt):
	// Package name: multipkg
	// Files: examples/multi/a.go examples/multi/b.go
	// ...
	// Package-level objects:
	//   Person        kind=typ   decl=*ast.TypeSpec
	//   SayHello      kind=fun   decl=*ast.FuncDecl
	//   Add           kind=fun   decl=*ast.FuncDecl
	//   Subtract      kind=fun   decl=*ast.FuncDecl
	//   Counter       kind=typ   decl=*ast.TypeSpec
	//   Inc           kind=fun   decl=*ast.FuncDecl
}
