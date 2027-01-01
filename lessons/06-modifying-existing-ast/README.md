# Lesson 06 — Modifying an existing AST

**Goal:** mutate a parsed AST: rename identifiers, add an import, add a
statement, remove a statement, then format the result.

## Key APIs

- `ast.Inspect` — walk identifiers for renaming
- `ast.GenDecl.Specs` / `ast.ImportSpec` — where imports must actually live
- `ast.BlockStmt.List` — statement list mutation
- `ast.BasicLit` + `strconv.Quote` — build string literal arguments
- `format.Node` — print mutated AST

## Run

```sh
make run-06-modifying-existing-ast
```

## What it does

1. Renames `debug` → `verbose` everywhere (syntactic, scope-blind)
2. Adds import `"os"` to the existing import `GenDecl` (and `f.Imports`)
3. Appends `fmt.Println("added statement")` to `main`
4. Removes the `if verbose { ... }` block
5. Formats the modified file

## Notes

- Output is verified against `testdata/06-modifying-existing-ast.golden`.
- `f.Imports` is an index; the printer prints declarations from `f.Decls`, so
  adding an import means adding an `ImportSpec` to the import `GenDecl`.
- `ast.Ident` carries only a name, so renaming is textual unless you resolve
  objects. For scope-aware edits see Go-Types-Tutorial lesson 02 and
  Go-Astutil-Tutorial (`Apply`/`Cursor`) lessons 08–12.
