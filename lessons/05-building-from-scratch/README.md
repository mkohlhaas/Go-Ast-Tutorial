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
