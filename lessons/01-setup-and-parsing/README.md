# Lesson 01 — Setup and parsing

**Goal:** parse a single Go source file into an `*ast.File` and inspect its
top-level structure and source positions.

## Key APIs

- `token.NewFileSet` — maps `token.Pos` offsets to file:line:column
- `parser.ParseFile` — parses a file into an `*ast.File`
- `parser.ParseComments` — keeps comments in the AST
- `parser.SkipObjectResolution` — modern flag: skip deprecated identifier resolution
- `ast.File`, `*ast.File.Imports`, `*ast.File.Decls`
- `FileSet.Position` — human-readable position for a `token.Pos`
- `ast.GenDecl`, `ast.FuncDecl`

## Run

```sh
make run-01-setup-and-parsing
```

## What you'll see

```text
=== ast.File ===
Package name: main
File position: examples/input.go:1:1
Number of declarations: 7
Number of imports: 2

=== Imports ===
  import "\"fmt\"" at examples/input.go:4:2
  ...
=== Top-level declarations ===
  GenDecl (tok=import) at examples/input.go:3:1
  ...
```

## Notes

- Output is verified against `testdata/01-setup-and-parsing.golden` by `make test`.
- `token.Pos` values are offsets; always resolve them through the `FileSet`
  that parsed the file.
- This tutorial parses with `parser.SkipObjectResolution` everywhere; real
  identifier resolution needs `go/types` (see Go-Types-Tutorial).
