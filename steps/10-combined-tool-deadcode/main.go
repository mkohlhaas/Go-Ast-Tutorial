package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	// Step 10: Combined tool - dead code detection
	//
	// Finds unexported top-level identifiers with zero uses across a package.
	//
	// Approach (pure go/ast, no go/types):
	//   1. Parse all files in the package directory (grouped by package name).
	//   2. Collect unexported/exported top-level object names (vars, consts,
	//      types, funcs — not methods) and remember their declaration
	//      *ast.Ident nodes.
	//   3. Count references to each name as *ast.Ident across the package,
	//      skipping the declaration identifier itself (matched by pointer).
	//   4. Report unexported names with zero references.
	//
	// Limitations:
	//   - Purely syntactic: a local variable shadowing a package name counts
	//     as a "use" of the package name, and selector fields with the same
	//     text count too.
	//   - No type info, so method names are not analyzed here.
	//   For precise dead-code analysis, use go/types/go/analysis
	//   (see sibling Go-Packages-Tutorial, Phase 9).

	if len(osArgs()) < 1 {
		fmt.Println("Usage: go run ./steps/10-combined-tool-deadcode <directory>")
		fmt.Println("Example: go run ./steps/10-combined-tool-deadcode examples/multi")
		return
	}
	dir := osArgs()[0]

	fset := token.NewFileSet()
	pkgs, err := parseDir(fset, dir)
	if err != nil {
		fmt.Println("parse dir error:", err)
		return
	}
	if len(pkgs) == 0 {
		fmt.Println("no package found")
		return
	}

	// Pick the single package (sorted for determinism).
	pkgNames := make([]string, 0, len(pkgs))
	for name := range pkgs {
		pkgNames = append(pkgNames, name)
	}
	sort.Strings(pkgNames)
	pkgName := pkgNames[0]
	files := pkgs[pkgName]

	// Collect top-level declared names and their declaration identifiers.
	declIdents := make(map[string]*ast.Ident)
	collectDeclared(files, declIdents)

	// Count identifier occurrences across all files, excluding declaration ids.
	uses := make(map[string]int)
	isDecl := make(map[*ast.Ident]bool, len(declIdents))
	for _, id := range declIdents {
		isDecl[id] = true
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && !isDecl[id] {
				if _, known := declIdents[id.Name]; known {
					uses[id.Name]++
				}
			}
			return true
		})
	}

	names := make([]string, 0, len(declIdents))
	for name := range declIdents {
		names = append(names, name)
	}
	sort.Strings(names)

	// Report unexported names with zero uses.
	fmt.Printf("=== Unexported identifiers with zero uses in package %s ===\n", pkgName)
	found := false
	for _, name := range names {
		if !ast.IsExported(name) && uses[name] == 0 {
			pos := fset.Position(declIdents[name].Pos())
			fmt.Printf("  %-15s declared at %s, 0 references\n", name, pos)
			found = true
		}
	}
	if !found {
		fmt.Println("  (none)")
	}

	// Also list all declared names for context.
	fmt.Println("\n=== All declared identifiers ===")
	for _, name := range names {
		exported := ast.IsExported(name)
		fmt.Printf("  %-15s exported=%-5v refs=%d\n", name, exported, uses[name])
	}

	// Expected output (excerpt) for examples/multi:
	// === Unexported identifiers with zero uses in package multipkg ===
	//   helper          declared at examples/multi/b.go:17:6, 0 references
	//
	// === All declared identifiers ===
	//   Add             exported=true  refs=0
	//   Counter         exported=true  refs=1
	//   Person          exported=true  refs=1
	//   Subtract        exported=true  refs=0
	//   helper          exported=false refs=0
}

// collectDeclared records top-level package-level declarations (vars, consts,
// types, funcs) mapped to their declaration identifier. Methods are skipped.
func collectDeclared(files []*ast.File, declIdents map[string]*ast.Ident) {
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.ValueSpec:
						for _, n := range s.Names {
							declIdents[n.Name] = n
						}
					case *ast.TypeSpec:
						declIdents[s.Name.Name] = s.Name
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil {
					declIdents[d.Name.Name] = d.Name
				}
			}
		}
	}
}

// parseDir parses every .go file directly inside dir and groups the resulting
// files by package name. os.ReadDir returns entries sorted by filename.
func parseDir(fset *token.FileSet, dir string) (map[string][]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pkgs := make(map[string][]*ast.File)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		filename := filepath.Join(dir, entry.Name())
		f, err := parser.ParseFile(fset, filename, nil,
			parser.ParseComments|parser.AllErrors|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		pkgs[f.Name.Name] = append(pkgs[f.Name.Name], f)
	}
	return pkgs, nil
}

// osArgs returns the command-line arguments without the program path.
// os is part of the standard library.
func osArgs() []string {
	return os.Args[1:]
}
