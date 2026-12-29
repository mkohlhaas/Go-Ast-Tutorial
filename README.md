# Go-Ast-Tutorial

A focused tutorial on Go's [`go/ast`](https://pkg.go.dev/go/ast) package — standard library only.

This project walks through parsing, walking, inspecting, printing, building,
modifying, and generating Go source using `go/ast` together with
`go/token`, `go/parser`, `go/printer`, and `go/format`.

> **No `golang.org/x/tools`, no `go/types`, no `go/analysis`.**
> The sibling project **[Go-Packages-Tutorial]** covers `go/packages`,
> `go/types`, and `go/analysis`. This tutorial intentionally stays at the
> syntactic (`go/ast`) level so you can learn the AST itself before adding
> type information.

## Project structure

```
Go-Ast-Tutorial/
├── go.mod                          module github.com/schmidh/go-ast-tutorial, go 1.27
├── go.sum
├── README.md                       this file
├── examples/
│   ├── input.go                    sample Go source used across steps
│   └── multi/
│       ├── a.go                    multi-file package (package multipkg)
│       └── b.go
└── steps/
    ├── 01-setup-and-parsing/
    ├── 02-parsing-directories/
    ├── 03-walking-and-inspecting/
    ├── 04-printing-and-formatting/
    ├── 05-building-from-scratch/
    ├── 06-modifying-existing-ast/
    ├── 07-comments-and-comment-map/
    ├── 08-ast-objects-and-scopes/
    ├── 09-combined-tool-rename/
    ├── 10-combined-tool-deadcode/
    └── 11-combined-tool-codegen/
```

Each step is a standalone `go run ./steps/NN-name` program with inline comments
explaining the concepts and expected output shown in comments.

## Table of steps

| Step | File | What it covers |
|------|------|----------------|
| 01 | `steps/01-setup-and-parsing/main.go` | `token.FileSet`, `parser.ParseFile`, `ast.File`, positions |
| 02 | `steps/02-parsing-directories/main.go` | `parser.ParseDir`, multi-file package AST (`ast.Package`) |
| 03 | `steps/03-walking-and-inspecting/main.go` | `ast.Inspect`, `ast.Walk`, `ast.Visitor`, `ast.Filter`, common node types |
| 04 | `steps/04-printing-and-formatting/main.go` | `ast.Print`, `printer.Fprint`, `printer.Config`, `go/format.Source`, `go/format.Node`, `ast.CommentedNode` |
| 05 | `steps/05-building-from-scratch/main.go` | Constructing `ast.File`, `GenDecl`, `FuncDecl`, `ast.NewIdent`, `ast.NewObj`, `ast.IsExported` |
| 06 | `steps/06-modifying-existing-ast/main.go` | Mutating nodes, renaming identifiers, adding/removing imports and statements |
| 07 | `steps/07-comments-and-comment-map/main.go` | `ast.Comment`, `ast.CommentGroup`, `ast.NewCommentMap`, attaching/detaching comments |
| 08 | `steps/08-ast-objects-and-scopes/main.go` | `ast.Object`, `ast.Scope`, `ast.Package`, `ast.NewPackage`, symbol resolution (pure `go/ast`) |
| 09 | `steps/09-combined-tool-rename/main.go` | Rename an identifier across an AST, then format output |
| 10 | `steps/10-combined-tool-deadcode/main.go` | Find unexported identifiers with zero uses across a package |
| 11 | `steps/11-combined-tool-codegen/main.go` | Generate a `String()` method for a struct by inspecting the AST |

## How to run

From the repository root, using `make`:

```sh
# Build everything and run go vet
make

# Compile all steps
make build

# Run an individual step
make run-01-setup-and-parsing
make run-02-parsing-directories
# ... through run-11-combined-tool-codegen

# Run steps with arguments (steps 09-11 read from examples/)
make run-09-combined-tool-rename   # renames Add -> Sum in examples/input.go
make run-10-combined-tool-deadcode # scans examples/multi for dead code
make run-11-combined-tool-codegen  # generates a String() method

# Run all steps in sequence (sanity check)
make run-all

# Other utilities
make vet   # run go vet
make fmt   # run go fmt
make clean # clean build cache
```

All steps are standard-library only, so no `go get` or `go mod tidy` is required
(the `go.sum` is present for reproducibility).

## Key `go/ast` concepts

- **`ast.Node`** — interface implemented by every AST node; exposes `Pos()`.
- **`ast.File`** — root of a parsed file: `Name`, `Decls`, `Imports`, `Comments`.
- **`ast.Package`** — maps file name → `*ast.File` for a whole package; holds the package-level `Scope`.
- **`ast.GenDecl`** — groups `const`/`var`/`type`/`import` declarations (`Tok` + `Specs`).
- **`ast.FuncDecl`** — function declaration: `Recv`, `Name`, `Type`, `Body`.
- **`ast.FuncType`** — function type: `Params`, `Results`.
- **`ast.FieldList` / `ast.Field`** — parameter lists, results, struct fields.
- **`ast.Ident`** — an identifier; created with `ast.NewIdent(name)`.
- **`ast.BasicLit`** — a literal value (string, int, etc.).
- **`ast.Comment` / `ast.CommentGroup`** — single comments and groups of adjacent comments.
- **`ast.Object`** — symbol-table entry: `Name`, `Kind` (`ast.Var`, `ast.Fun`, `ast.Typ`, …), `Decl`, etc.
- **`ast.Scope`** — symbol table with `Objects`, `Parent`, `Children`, and `Lookup`.
- **`token.FileSet`** — maps `token.Pos` values to file:line:column positions.
- **`ast.Inspect`** — depth-first callback traversal; return `false` to stop descending.
- **`ast.Walk`** — traversal using an `ast.Visitor` (`Visit` returns next visitor or `nil`).
- **`ast.Filter`** — visitor that only visits nodes matching a predicate.
- **`ast.NewCommentMap`** — associates comments with the AST nodes they belong to.
- **`ast.NewPackage`** — builds an `ast.Package` from a map of files and its scope.
- **`ast.Print`** — debug dump of an AST node (not source code).
- **`printer.Fprint` / `printer.Config`** — pretty-print an AST, preserving comments.
- **`go/format.Source` / `go/format.Node`** — canonical Go source formatting.
- **`ast.CommentedNode`** — wraps a node with its comment group for `go/format.Node`.
- **`ast.IsExported`** — reports whether an identifier starts with a capital letter.

## Relationship to the sibling project

This tutorial covers **pure `go/ast` syntax trees**. For semantic analysis
(type checking, object resolution with types, SSA, diagnostics), see the
sibling project **[Go-Packages-Tutorial]**, which covers:

- `go/packages` — loading and analyzing packages
- `go/types` — type checking and type information
- `go/analysis` — analyzers and diagnostics

Together they show the full spectrum: AST manipulation here, type-aware
analysis in the sibling.

## License

MIT

[Go-Packages-Tutorial]: https://github.com/schmidh/Go-Packages-Tutorial
