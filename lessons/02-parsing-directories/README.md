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

## Things to try

1. Add `examples/multi/c.go` with `package multipkg` and a `const Max = 10`;
   run again and find it in the sorted declaration output.
2. Add a filter in `parseDir` that skips files starting with `_` (or skips
   `*_test.go`) and verify the total file count.
3. Create a second package in the same directory (e.g. a file with
   `package other`) and observe that `pkgs` now has two groups; extend the
   output to print each package's file count.
4. Stretch: sort declaration names within each file before printing them.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-02-parsing-directories
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
