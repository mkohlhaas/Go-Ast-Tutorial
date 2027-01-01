# Lesson 04 — Printing and formatting

**Goal:** turn ASTs back into text: debug dumps, configurable pretty-printing,
and canonical gofmt-style source.

## Key APIs

- `ast.Print` — indented debug dump of an AST node (not source code)
- `printer.Fprint` — pretty-print a node, preserving comments
- `printer.Config` — control indentation/mode/tab width
- `format.Source` — format raw source bytes
- `format.Node` — format an AST node; for a whole `*ast.File`, comments from
  `f.Comments` are kept
- `printer.CommentedNode` — wraps a partial node with its comment groups for
  `format.Node`

## Run

```sh
make run-04-printing-and-formatting
```

## What you'll see

1. `ast.Print` dump of `examples/input.go` (truncated in the comment, full in output)
2. `printer.Fprint` and 2-space `printer.Config` renderings, comments included
3. `format.Source` normalizing messy source
4. `format.Node` on `Greet` wrapped in `printer.CommentedNode`, keeping its doc comment

## Notes

- Output is verified against `testdata/04-printing-and-formatting.golden`.
- `printer.CommentedNode` is in `go/printer`, not `go/ast`.
- The golden file includes the full `ast.Print` dump, so it is larger than the
  other goldens.

## Things to try

1. Change `printer.Config` to `Tabwidth: 4` and `Mode: printer.UseSpaces`
   (without `TabIndent`) and compare the indentation.
2. Print `Greet` with `printer.Fprint` directly and with `printer.CommentedNode`
   without setting `Comments`; observe when the doc comment is lost.
3. Feed `format.Source` invalid Go (e.g. missing closing brace) and print the
   error; then feed unformatted Go and notice what changes.
4. Stretch: locate the `Circle` type declaration and format its `StructType`
   alone with `format.Node`; compare the result with the full declaration.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-04-printing-and-formatting
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
