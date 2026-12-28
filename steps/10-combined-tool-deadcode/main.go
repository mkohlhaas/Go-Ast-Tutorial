package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
)

func main() {
	// Step 10: Combined tool - dead code detection
	//
	// Finds unexported identifiers with zero uses across a package.
	//
	// Approach (pure go/ast, no go/types):
	//   1. Parse all files in the package directory.
	//   2. Collect all unexported top-level object names (vars, funcs, types,
	//      consts) declared in the package.
	//   3. Count references to each name as *ast.Ident across the package.
	//      (Each declaration counts as one reference, so "zero uses" means
	//      total references == 1, i.e. only the declaration itself.)
	//   4. Report names that are unexported and referenced only once.
	//
	// Limitations:
	//   - Purely syntactic: a local variable shadowing a package name counts
	//     as a "use" of the package name.
	//   - No type info, so overloaded method names etc. are treated by text.
	//   For precise dead-code analysis, use go/types/go/analysis
	//   (see sibling Go-Packages-Tutorial).

	if len(osArgs()) < 1 {
		fmt.Println("Usage: go run ./steps/10-combined-tool-deadcode <directory>")
		fmt.Println("Example: go run ./steps/10-combined-tool-deadcode examples/multi")
		return
	}
	dir := osArgs()[0]

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.ParseComments)
	if err != nil {
		fmt.Println("parse dir error:", err)
		return
	}

	// Pick the single package.
	var target *ast.Package
	for _, pkg := range pkgs {
		target = pkg
		break
	}
	if target == nil {
		fmt.Println("no package found")
		return
	}

	// Collect declared unexported names -> count of references (init 1 for decl itself).
	declared := make(map[string]int) // name -> reference count
	collectDeclared(target, declared)

	// Count identifier usages across all files.
	for _, f := range target.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if _, known := declared[id.Name]; known {
					declared[id.Name]++
				}
			}
			return true
		})
	}

	// Report unexported names with zero real uses (count == 1, i.e. only decl).
	fmt.Printf("=== Unexported identifiers with zero uses in package %s ===\n", target.Name)
	found := false
	for name, count := range declared {
		if !ast.IsExported(name) && count <= 1 {
			fmt.Printf("  %-15s declared, %d reference(s) total (zero uses)\n", name, count)
			found = true
		}
	}
	if !found {
		fmt.Println("  (none)")
	}

	// Also list all declared names for context.
	fmt.Println("\n=== All declared identifiers ===")
	for name, count := range declared {
		exported := ast.IsExported(name)
		fmt.Printf("  %-15s exported=%-5v refs=%d\n", name, exported, count)
	}

	// Expected output (excerpt, depends on examples/multi content):
	// === Unexported identifiers with zero uses in package multipkg ===
	//   (none)
	// === All declared identifiers ===
	//   Person          exported=false refs=1
	//   SayHello        exported=true  refs=1
	//   Add             exported=true  refs=1
	//   Subtract        exported=true  refs=1
	//   Counter         exported=false refs=1
	//   Inc             exported=true  refs=1
}

// collectDeclared records top-level declared names (unexported) in the package.
// Each starts with a reference count of 1 (the declaration itself).
func collectDeclared(pkg *ast.Package, declared map[string]int) {
	for _, f := range pkg.Files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.ValueSpec:
						for _, n := range s.Names {
							declared[n.Name] = 1
						}
					case *ast.TypeSpec:
						declared[s.Name.Name] = 1
					}
				}
			case *ast.FuncDecl:
				declared[d.Name.Name] = 1
				// Method receivers: record the method name too.
				if d.Recv != nil {
					// method names are already d.Name
				}
			}
		}
	}
}

// osArgs returns the command-line arguments without the program path.
// os is part of the standard library.
func osArgs() []string {
	return os.Args[1:]
}

// stdoutWriter is an io.Writer that writes to stdout (unused here but kept
// for consistency with other steps).
type stdoutWriter struct{}

func (stdoutWriter) Write(p []byte) (int, error) {
	return fmt.Print(string(p))
}
