# Lesson 03 — Walking and inspecting the AST

**Goal:** traverse an AST with `ast.Inspect`, `ast.Walk`/`ast.Visitor`, and
trim declarations with `ast.Filter`.

## Key APIs

- `ast.Inspect` — depth-first callback traversal; return `false` to stop descending
- `ast.Walk` + `ast.Visitor` — visitor-based traversal
- `ast.Filter`, `ast.FilterDecl` — predicate `func(name string) bool` that trims
  declared names in place and reports whether names remain
- Common nodes: `*ast.Ident`, `*ast.FuncDecl`, `*ast.GenDecl`, `*ast.TypeSpec`,
  `*ast.ValueSpec`, `*ast.StructType`, `*ast.CallExpr`

## Run

```sh
make run-03-walking-and-inspecting
```

## What you'll see

- All 45 identifiers in `examples/input.go` with positions
- Early-stop `ast.Inspect` hitting three `FuncDecl`s
- `ast.Walk` visitor count of 3 functions
- `ast.FilterDecl` keeping the `Greet` declaration
- `CallExpr count: 6`
- A listing of common node types

## Notes

- Output is verified against `testdata/03-walking-and-inspecting.golden`.
- A `Visitor.Visit` returning `nil` stops descent — remember to return the
  visitor itself when counting descendants.
- `ast.Filter` filters *names*, not node kinds.
