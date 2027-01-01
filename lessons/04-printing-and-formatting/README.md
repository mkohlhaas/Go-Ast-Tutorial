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
