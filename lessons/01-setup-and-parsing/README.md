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

## Key concepts

A `token.FileSet` is best thought of as **a coordinate system for source
positions**, not as a filesystem or an AST.

### The core idea

Go AST nodes store positions as `token.Pos` — a single integer, not a
`file:line:column` struct. That integer is an address inside a `FileSet`’s
virtual address space.

```text
FileSet
├── file "a.go": interval [base=1,   base+size)
├── file "b.go": interval [base=..., base+size)
└── file "c.go": interval [base=..., base+size)
```

Each parsed file gets a **disjoint interval** in that space. A `token.Pos`
points into one of those intervals:

- `FileSet` — registry of all source files and their interval bases
- `token.File` — metadata for one file: name, size, base, line table
- `token.Pos` — integer address into the `FileSet` space
- `token.Position` — resolved `{Filename, Offset, Line, Column}`

So the conversion is:

```text
token.Pos  --(FileSet.Position)-->  token.Position
```

### Layers

| Thing | Mental model |
|---|---|
| `token.FileSet` | The coordinate system / registry owning all file intervals |
| `token.File` | One file’s slot in that coordinate system, plus its line table |
| `token.Pos` | An integer address inside one slot; compact, stored in AST nodes |
| `token.Position` | Human-readable location resolved from a `Pos` |
| `*ast.File` | The syntax tree root — unrelated to `*token.File` |

### Important consequences

1. **A `token.Pos` is only meaningful with the `FileSet` that created it.**
   Parse into `fsetA`, then resolve with `fsetB`, and you get wrong or empty
   positions.
2. **One `FileSet` can hold many files.** When parsing a directory, using one
   shared `FileSet` gives all files a common coordinate space and lets
   `fset.Position(pos)` work for nodes from any of them.
3. **The AST does not store line/column info.** Nodes hold only compact
   `token.Pos` integers. `FileSet` holds the line-offset tables needed to
   translate them.
4. **Synthesized nodes have `token.NoPos` (0).** Nodes built by hand — as in
   Lesson 05 — have no valid position, so `ast.Print` shows `-` and
   `fset.Position` cannot resolve them.
5. **`FileSet` is not the source text.** `token.File` stores a name, size, and
   line table, not the file contents.

**One-sentence version:** a `FileSet` is a shared address space that assigns
every parsed source file a disjoint range of `token.Pos` values and translates
those integers back into `file:line:column` positions.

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
