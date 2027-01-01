# Go-Ast-Tutorial

A focused tutorial on Go's [`go/ast`](https://pkg.go.dev/go/ast) package — standard library only.

This project walks through parsing, walking, inspecting, printing, building,
modifying, and generating Go source using `go/ast` together with
`go/token`, `go/parser`, `go/printer`, and `go/format`.

> **No `golang.org/x/tools`, no `go/types`.**
> This tutorial uses only syntax-level APIs and sets
> `parser.SkipObjectResolution` (the modern default for tooling) on every
> parse, so it avoids the deprecated `ast.Object`/`ast.Scope`/`ast.Package`
> resolution APIs. Real identifier/scope resolution lives in `go/types`; see
> the sibling projects below.

## Project structure

```
Go-Ast-Tutorial/
├── go.mod                          module github.com/schmidh/go-ast-tutorial, go 1.27
├── README.md                       this file
├── Makefile                        build/vet/run/golden-test targets
├── steps_test.go                   golden-output tests for every step
├── testdata/                       golden stdout files (one per step)
├── examples/
│   ├── input.go                    sample Go source used across steps
│   └── multi/
│       ├── a.go                    multi-file package (package multipkg)
│       └── b.go                    includes an unused unexported helper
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
| 01 | `steps/01-setup-and-parsing/main.go` | `token.FileSet`, `parser.ParseFile`, `ast.File`, positions, `parser.SkipObjectResolution` |
| 02 | `steps/02-parsing-directories/main.go` | Manual directory parsing (`os.ReadDir` + `ParseFile`), grouping files by package clause |
| 03 | `steps/03-walking-and-inspecting/main.go` | `ast.Inspect`, `ast.Walk`, `ast.Visitor`, `ast.Filter`, common node types |
| 04 | `steps/04-printing-and-formatting/main.go` | `ast.Print`, `printer.Fprint`, `printer.Config`, `go/format.Source`, `go/format.Node`, `printer.CommentedNode` |
| 05 | `steps/05-building-from-scratch/main.go` | Constructing `ast.File`, `GenDecl`, `FuncDecl`, `ast.NewIdent`, `ast.IsExported` |
| 06 | `steps/06-modifying-existing-ast/main.go` | Mutating nodes, renaming identifiers, adding/removing imports and statements |
| 07 | `steps/07-comments-and-comment-map/main.go` | `ast.Comment`, `ast.CommentGroup`, `ast.NewCommentMap`, attaching/detaching comments |
| 08 | `steps/08-ast-objects-and-scopes/main.go` | Syntactic identifier roles based on context, and what syntax cannot resolve |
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

# Run the golden-output tests for every step
make test

# Regenerate golden files after an intentional output change
make update-golden

# Run an individual step
make run-01-setup-and-parsing
make run-02-parsing-directories
# ... through run-11-combined-tool-codegen

# Run steps with arguments (steps 09-11 read from examples/)
make run-09-combined-tool-rename   # renames debug -> verbose in examples/input.go
make run-10-combined-tool-deadcode # scans examples/multi for dead code
make run-11-combined-tool-codegen  # generates a String() method for Circle

# Run all steps in sequence (sanity check)
make run-all

# Other utilities
make vet   # run go vet
make fmt   # run go fmt
make clean # clean build cache
```

All steps are standard-library only, so no `go get` or `go mod tidy` is required.

## Key `go/ast` concepts

- **`ast.Node`** — interface implemented by every AST node; exposes `Pos()`.
- **`ast.File`** — root of a parsed file: `Name`, `Decls`, `Imports`, `Comments`.
- **`parser.SkipObjectResolution`** — modern parser flag that skips the
  deprecated, type-blind identifier resolution and keeps only syntax.
- **`ast.GenDecl`** — groups `const`/`var`/`type`/`import` declarations (`Tok` + `Specs`).
- **`ast.FuncDecl`** — function declaration: `Recv`, `Name`, `Type`, `Body`.
- **`ast.FuncType`** — function type: `Params`, `Results`.
- **`ast.FieldList` / `ast.Field`** — parameter lists, results, struct fields.
- **`ast.Ident`** — an identifier; created with `ast.NewIdent(name)`.
- **`ast.BasicLit`** — a literal value (string, int, etc.).
- **`ast.Comment` / `ast.CommentGroup`** — single comments and groups of adjacent comments.
- **`token.FileSet`** — maps `token.Pos` values to file:line:column positions.
- **`ast.Inspect`** — depth-first callback traversal; return `false` to stop descending.
- **`ast.Walk`** — traversal using an `ast.Visitor` (`Visit` returns next visitor or `nil`).
- **`ast.Filter`** — predicate `func(name string) bool` used with
  `ast.FilterDecl`/`ast.FilterFile`/`ast.FilterPackage` to trim declared names
  in place (it filters names, not node kinds).
- **`ast.NewCommentMap`** — associates comments with the AST nodes they belong to.
- **`ast.Print`** — debug dump of an AST node (not source code).
- **`printer.Fprint` / `printer.Config`** — pretty-print an AST, preserving comments.
- **`go/format.Source` / `go/format.Node`** — canonical Go source formatting.
- **`printer.CommentedNode`** — wraps a node with its comment groups for
  printing comments when formatting a partial node with `go/format.Node`.
- **`ast.IsExported`** — reports whether an identifier starts with a capital letter.

There is no modern syntax-only replacement for `ast.Object`/`ast.Scope`/
`ast.Package`/`ast.NewPackage`; they are deprecated because correct identifier
resolution requires type information. Step 08 demonstrates the gap they used to
paper over; real resolution lives in `go/types`.

## Sibling projects

| Project | Focus |
|---------|-------|
| **Go-Ast-Tutorial** (this repo) | Pure `go/ast` syntax mechanics, standard library only |
| **Go-Astutil-Tutorial** | `golang.org/x/tools/go/ast/astutil`: import management (`AddImport`, `DeleteImport`, `RewriteImport`, `UsesImport`, `Imports`) and safe tree rewriting (`Apply`, `Cursor` replace/delete/insert, `PathEnclosingInterval`, `NodeDescription`) |
| **Go-Types-Tutorial** | `go/types` deep dive: identifiers (`Info.Defs`/`Uses`), objects/scopes (`Info.Scopes`), type system, structs/methods, interfaces, selections, generics, running `types.Config.Check` with an importer, type-driven codegen |
| **Go-Packages-Tutorial** | `golang.org/x/tools/go/packages`: loading real packages/modules (`./...`, build tags, load modes), import graphs, diagnostics, cross-package analysis, unused-unexported linter sketch |

Go-Packages is `go/packages`-first; Go-Types is the place for core `go/types`.
None of the four teaches `go/analysis` or SSA yet.

### Go deeper from specific steps

- Step 02/10 — loading real packages: Go-Packages-Tutorial Phases 1–2, 6.
- Step 06 — import editing and AST mutation: Go-Astutil-Tutorial steps 01–12.
- Step 08 — objects/scopes: Go-Types-Tutorial lessons 02, 04, 09.
- Step 09 — scope-aware rename: Go-Types-Tutorial lesson 02 (`ObjectOf`) +
  Go-Astutil-Tutorial `Apply`/`Cursor` for the rewrite.
- Step 10 — unused code: Go-Packages-Tutorial Phase 9.
- Step 11 — code generation: Go-Types-Tutorial lesson 10.

## License

MIT
