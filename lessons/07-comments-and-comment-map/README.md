# Lesson 07 — Comments and comment map

**Goal:** inspect doc/file comments, associate comments with nodes using
`ast.NewCommentMap`, and detach/attach doc comments.

## Key APIs

- `ast.Comment`, `ast.CommentGroup`
- `*ast.File.Comments`, `GenDecl.Doc`, `FuncDecl.Doc`
- `ast.NewCommentMap`
- `FileSet.Position` — comment positions

## Run

```sh
make run-07-comments-and-comment-map
```

## What you'll see

- Doc comments for `Circle` (GenDecl), `Area`, and `Greet`
- All three file-level comment groups from `f.Comments`
- Comment-map entries listed in declaration order (deterministic)
- `Greet`'s doc detached (true → false), then a new doc attached to `Area`

## Notes

- Output is verified against `testdata/07-comments-and-comment-map.golden`.
- The synthesized comment has `Slash == token.NoPos` and is not added to
  `f.Comments`, so it is attached to the `Doc` field only; printing it as source
  would require valid positions and adding it to `f.Comments`.
- Iterate `f.Decls` and look up `cm[decl]` instead of ranging the map to keep
  output deterministic.

## Things to try

1. Change the detach target from `Greet` to `Area` and the attach target from
   `Area` to `Greet`; confirm the booleans flip and the new doc is set.
2. Print the comment groups associated with the `Circle` type declaration from
   `cm` (look up both the `GenDecl` and its `TypeSpec` and compare).
3. Remove `parser.ParseComments` and observe that doc comments and `f.Comments`
   become empty.
4. Stretch: synthesize a comment with a valid `Slash` position copied from
   `Greet`'s existing doc, append it to `f.Comments`, attach it as `Area.Doc`,
   and print the file with `format.Node` to see the comment survive.

## Exercises

Implement the stubs in `exercise.go`; `exercise_test.go` verifies them. Run:

```sh
make exercise-07-comments-and-comment-map
```

Exercise files use the `exercise` build tag, so `make test` ignores them until
you opt in.
