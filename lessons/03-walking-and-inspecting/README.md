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

## Things to try

1. Change the `ast.Filter` predicate to keep only names starting with `G`
   (e.g. `Greet`) and observe `FilterDecl`'s return value; inspect what was
   trimmed from `Greet`'s `FuncDecl`.
2. In `callCounterVisitor.Visit`, return `nil` when the node is a
   `*ast.CallExpr` (after counting it). Confirm nested calls inside an argument
   are no longer visited, while sibling calls still are.
3. Use `ast.FilterFile` on a fresh parse of `examples/input.go` to keep only
   the top-level name `Add`, then print the remaining declarations.
4. Stretch: replace the `ast.Inspect` early-stop demo with an `ast.Walk`
   visitor that stops descent at the first `*ast.FuncDecl`.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-03-walking-and-inspecting
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
