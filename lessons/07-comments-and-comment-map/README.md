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
