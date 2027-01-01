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
