# Lesson 10 — Combined tool: dead-code detection

**Goal:** find unexported top-level identifiers with zero uses across a
package, using only `go/ast`.

## Key APIs

- `os.ReadDir` + `parser.ParseFile` — local `parseDir` helper
- `ast.GenDecl` (`ValueSpec`, `TypeSpec`) and `ast.FuncDecl` — collect declarations
- `ast.Inspect` + `*ast.Ident` pointer identity — count uses, skipping declaration sites
- `ast.IsExported` — filter unexported names
- `sort.Strings` — deterministic output

## Run

```sh
make run-10-combined-tool-deadcode
```

## What you'll see

```text
=== Unexported identifiers with zero uses in package multipkg ===
  helper          declared at examples/multi/b.go:17:6, 0 references

=== All declared identifiers ===
  Add             exported=true  refs=0
  Counter         exported=true  refs=1
  Person          exported=true  refs=1
  Subtract        exported=true  refs=0
  helper          exported=false refs=0
```

## Notes

- Output is verified against `testdata/10-combined-tool-deadcode.golden`.
- Declaration identifiers are excluded by pointer identity, not by position or
  text; methods are not treated as package-level symbols.
- Purely syntactic: a local shadowing a package name or a selector field with
  the same text counts as a use. For precise analysis use `go/types`
  (`Info.Uses`) — see Go-Packages-Tutorial Phase 9.

## Things to try

1. Remove `helper` from `examples/multi/b.go`; the zero-use report becomes
   `(none)`. (Also update the Lesson 02 golden since the declaration list
   changes.)
2. Add an exported unused function `func Unused() {}` and an unexported one
   `func unused() {}`; confirm only the unexported one is reported.
3. Add `func helper() int { return 2 }` used from another file via a function
   call; confirm its `refs` count becomes 1 and it disappears from the report.
4. Stretch: detect an unused **method** too by collecting method names and
   counting selector uses — and note where this naive approach breaks (same
   method name on another type).

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-10-combined-tool-deadcode
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
