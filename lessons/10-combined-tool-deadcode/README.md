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
