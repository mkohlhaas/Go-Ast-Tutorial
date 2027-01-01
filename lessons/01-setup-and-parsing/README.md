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

## Things to try

1. Print `len(f.Comments)` with and without `parser.ParseComments`; confirm
   comments disappear from the AST.
2. Count top-level `*ast.FuncDecl`s in `f.Decls` and print the count (compare
   with the total declaration count).
3. Parse a different file (e.g. `examples/multi/a.go`) and check that the
   package name and declaration list change accordingly.
4. Stretch: resolve `imp.Pos()` and print the import path without the extra
   `%q` quoting (note `Path.Value` already includes quotes).

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-01-setup-and-parsing
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
