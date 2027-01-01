# Lesson 08 — What syntax alone can (and can't) resolve

**Goal:** show what identifier information `go/ast` gives you (structure and
syntactic context) and what it cannot give you (meaning and scope resolution).

## Key APIs

- `parser.ParseFile` with `parser.SkipObjectResolution`
- `ast.Inspect` + a parent stack built from the enter/exit (`nil`) callbacks
- `*ast.Ident`, `*ast.ValueSpec`, `*ast.TypeSpec`, `*ast.FuncDecl`, `*ast.Field`,
  `*ast.AssignStmt`, `*ast.SelectorExpr`, `*ast.File`

## Run

```sh
make run-08-ast-objects-and-scopes
```

## What you'll see

For a small inline source file, each identifier is printed with its position and
a context-only role guess: `declaration (package)`, `declaration (var/const)`,
`declaration (type)`, `declaration (func)`, `declaration (field/param)`,
`declaration (:=)`, `selector (.field)`, or `reference (unresolved)`.

Then it lists the ambiguities:

- package `var x` vs local `x :=` — nothing links a later `x` use to one of them
- `K` in `T{K: 0}` — struct field key looks like an ordinary reference
- `fmt` — could be an imported package name or a variable
- `param` — only a scope knows which declaration a use belongs to

## Notes

- Output is verified against `testdata/08-ast-objects-and-scopes.golden`.
- `ast.Object` / `ast.Scope` / `ast.Package` / `ast.NewPackage` are deprecated:
  correct resolution needs type information.
- For real resolution see Go-Types-Tutorial lessons 02 (identifiers), 04
  (objects/scopes), and 09 (running `types.Config.Check` yourself); package
  loading is covered by Go-Packages-Tutorial.

## Things to try

1. Add a `for i := 0; i < 3; i++` loop and a `for k := range []int{1}` loop to
   `demo`; extend `identRole` with `*ast.ForStmt`/`*ast.RangeStmt` cases so `i`
   and `k` classify as `:=` declarations.
2. Change `demo` to include `type S struct{ X, Y int }` with multiple field
   names in one `*ast.Field`; confirm both `X` and `Y` are classified as
   field/param declarations.
3. Add a call like `T{K: 0}.K`; see how the selector `.K` and composite-literal
   key `K` still differ (and notice the literal `K` remains unresolved).
4. Stretch: print a summary of how many identifiers are declarations vs
   references, then argue which of those counts would change with `go/types`.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-08-ast-objects-and-scopes
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
