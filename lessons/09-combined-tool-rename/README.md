# Lesson 09 — Combined tool: rename an identifier

**Goal:** a mini refactoring tool that renames every `*ast.Ident` with matching
text in a file and formats the result.

## Key APIs

- `parser.ParseFile` with `parser.SkipObjectResolution`
- `ast.Inspect` — find and rewrite `*ast.Ident.Name`
- `format.Node` — print the modified AST
- `os.Args` — CLI arguments

## Run

```sh
make run-09-combined-tool-rename
```

Arguments: `<file> <old> <new>`.

## What you'll see

```text
Renamed "debug" -> "verbose": 2 identifier(s) before, 2 after

=== Formatted output ===
package main
...
var (
	version = "1.0.0"
	verbose = false
)
...
```

## Notes

- Output is verified against `testdata/09-combined-tool-rename.golden`.
- The count includes declaration identifiers as well as uses.
- This is a **syntactic** rename: it matches by name text, ignoring scope, so
  it would also rename a shadowing local or a selector field. Scope-aware
  rename uses `go/types.Info.ObjectOf(ident) == target` (Go-Types-Tutorial
  lesson 02) combined with a tree rewrite (Go-Astutil-Tutorial `Apply`/`Cursor`).

## Things to try

1. In the Makefile, change `LESSON_ARGS_09-combined-tool-rename` to rename
   `Greet` → `Welcome` (or rename a type like `Circle` → `Disk`). Update the
   golden with `make update-golden` only after you've inspected the output.
2. Rename `Radius` → `R` and notice that both the struct field declaration and
   every selector `.Radius` are renamed syntactically.
3. Restrict the rename to skip `SelectorExpr.Sel` identifiers (e.g. by
   checking the parent node during traversal) and compare results on `Radius`.
4. Stretch: make the tool refuse to rename if the new name already occurs in
   the file, printing a clear error instead of producing duplicate names.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-09-combined-tool-rename
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
