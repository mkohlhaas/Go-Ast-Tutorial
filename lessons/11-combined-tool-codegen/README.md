# Lesson 11 — Combined tool: code generation

**Goal:** inspect a named struct type in a file and generate a `String()`
method for it, formatted with `go/format`.

## Key APIs

- `parser.ParseFile` with `parser.SkipObjectResolution`
- `ast.Inspect` — find the `TypeSpec` matching the struct name
- `ast.StructType` / `ast.FieldList` / `ast.Field` — collect field names
- AST construction: `ast.FuncDecl`, `ast.BlockStmt`, `ast.CallExpr`,
  `ast.SelectorExpr`, `ast.BasicLit`
- `strconv.Quote` — build a safe format-string literal
- `format.Node` — format the generated declaration

## Run

```sh
make run-11-combined-tool-codegen
# or with your own struct:
```

Arguments: `<file> <structName>`.

## What you'll see

```go
import "fmt"

func (s Circle) String() string {
	return fmt.Sprintf("Circle{Radius:%v}", s.Radius)
}
```

## Notes

- Output is verified against `testdata/11-combined-tool-codegen.golden`.
- Embedded fields (no `Names`) are skipped; fields are joined with `", "` so
  skipped fields don't leave trailing separators.
- The generated method uses a value receiver; use a pointer receiver if needed
  for your type's `fmt.Stringer` semantics.
- For type-driven code generation (formatting by field type: strings, slices,
  pointers, interfaces) see Go-Types-Tutorial lesson 10.

## Things to try

1. Add `type Rect struct { Width, Height float64 }` to `examples/input.go` and
   set `LESSON_ARGS_11-combined-tool-codegen` in the Makefile to
   `examples/input.go Rect`; check the generated format string has both fields.
2. Add an embedded field (`type Box struct { Circle }`) to `examples/input.go`
   and generate `String()` for `Box`; observe the embedded field is skipped,
   and try including its promoted field `Radius` via selector `s.Radius`.
3. Switch the generated method to a pointer receiver (`Recv` type
   `*ast.StarExpr{X: recvType}`) and compare the printed signature.
4. Stretch: generate a format verb based on the field's syntactic type
   (`string` → `%q`, otherwise `%v`) after finding the matching `*ast.Field.Type`.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-11-combined-tool-codegen
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
