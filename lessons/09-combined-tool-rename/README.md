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
