# Lesson 02 — Parsing directories

**Goal:** parse all `.go` files in a directory and group them into a package
view without using the deprecated `parser.ParseDir` / `ast.Package` APIs.

## Key APIs

- `os.ReadDir` — returns directory entries sorted by filename
- `parser.ParseFile` — parses each file
- `file.Name.Name` — the package clause used to group files
- `*ast.File`, `*ast.GenDecl`, `*ast.TypeSpec`, `*ast.ValueSpec`, `*ast.FuncDecl`

## Run

```sh
make run-02-parsing-directories
```

## What you'll see

A package `multipkg` built from `examples/multi/a.go` and `examples/multi/b.go`,
listing each file's declarations in deterministic order, followed by the total
file count (`2`).

## Notes

- Output is verified against `testdata/02-parsing-directories.golden`.
- `parseDir` is a small local helper: read the directory, parse each `*.go`
  file with `parser.ParseComments|parser.AllErrors|parser.SkipObjectResolution`,
  and group by package name. Each lesson is standalone, so the helper is
  duplicated rather than shared.
- `examples/multi/b.go` contains an unused unexported `helper` so Lesson 10 can
  demonstrate dead-code detection.
- For real package loading (modules, build tags, test variants), see
  Go-Packages-Tutorial Phases 1–2 and 6.
