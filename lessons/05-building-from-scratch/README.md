# Lesson 05 — Building an AST from scratch

**Goal:** construct a complete `*ast.File` programmatically (package clause,
import, var, struct type, function) and print formatted Go source from it.

## Key APIs

- `ast.File`, `ast.NewIdent`
- `ast.GenDecl` with `token.IMPORT`, `token.VAR`, `token.TYPE`
- `ast.ImportSpec`, `ast.ValueSpec`, `ast.TypeSpec`
- `ast.StructType`, `ast.FieldList`, `ast.Field`
- `ast.FuncDecl`, `ast.FuncType`, `ast.BlockStmt`, `ast.ReturnStmt`, `ast.BinaryExpr`
- `ast.BasicLit`
- `format.Node`, `ast.Print`, `ast.IsExported`

## Run

```sh
make run-05-building-from-scratch
```

## What you'll see

An `ast.Print` dump of the hand-built tree (all positions show `-` because the
nodes were created without a `FileSet`), followed by `format.Node` output:

```go
package main

import "fmt"

var x int = 42

type Point struct {
	X int
	Y int
}

func Add(a int, b int) int {
	return a + b
}
```

Then `ast.IsExported("Add") == true` and `ast.IsExported("add") == false`.

## Notes

- Output is verified against `testdata/05-building-from-scratch.golden`.
- `ast.NewObj` / `ast.Object` are deprecated; this lesson no longer
  demonstrates them. Identifier resolution belongs in `go/types`.

## Things to try

1. Add a `const Pi = 3.14` declaration (`token.CONST`, `*ast.ValueSpec`) and
   append it to `file.Decls`; rebuild the output with `format.Node`.
2. Add a method `func (p Point) Sum() int { return p.X + p.Y }` by setting
   `Recv` on a `*ast.FuncDecl` and referencing `p` in a `SelectorExpr`.
3. Change `addFunc`'s result list to multiple results or add an unnamed
   parameter; observe how `format.Node` prints it.
4. Stretch: give one node a real position (parse a snippet and reuse its
   `token.FileSet`/position) and see the `ast.Print` dump change from `-` to a
   file:line:column location.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-05-building-from-scratch
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
