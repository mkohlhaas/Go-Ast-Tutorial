# Go AST API by Lesson

A lesson-ordered reference to the `go/ast`, `go/parser`, `go/token`, `go/printer`, and `go/format` symbols used across the 11 lessons, grouped by lesson. It covers the lesson programs plus their `exercise.go` stubs and `exercise_test.go` tests; comment-only and README-only mentions are excluded.

## Quick index

| Lesson | Topic | APIs |
|--------|-------|-----:|
| [01](#lesson-01--setup-and-parsing) | Setup and Parsing | 23 |
| [02](#lesson-02--parsing-directories) | Parsing Directories | 21 |
| [03](#lesson-03--walking-and-inspecting) | Walking and Inspecting | 23 |
| [04](#lesson-04--printing-and-formatting) | Printing and Formatting | 25 |
| [05](#lesson-05--building-from-scratch) | Building from Scratch | 57 |
| [06](#lesson-06--modifying-an-existing-ast) | Modifying an Existing AST | 44 |
| [07](#lesson-07--comments-and-comment-map) | Comments and Comment Map | 24 |
| [08](#lesson-08--ast-objects-and-scopes) | AST Objects and Scopes | 30 |
| [09](#lesson-09--combined-tool-rename) | Combined Tool: Rename | 23 |
| [10](#lesson-10--combined-tool-deadcode) | Combined Tool: Deadcode | 25 |
| [11](#lesson-11--combined-tool-codegen) | Combined Tool: Codegen | 55 |

## Lesson 01 — Setup and Parsing

**23 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.BasicLit.Value` | Node field | Literal text exactly as written (including quotes for strings) |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Comments` | Node field | All comment groups in the file (populated by `parser.ParseComments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.File.Imports` | Node field | Convenience index of import specs (the printer uses `GenDecl.Specs`) |
| `ast.File.Name` | Node field | Package name as an `*ast.Ident` |
| `ast.File.Pos` | Node method | Position of the file's `package` clause |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.FuncDecl.Pos` | Node method | Position of the function declaration's `func` keyword |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Pos` | Node method | Position of the declaration keyword (`import`, `const`, `var`, `type`) |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.GenDecl.Tok` | Node field | Declaration keyword token (`IMPORT`, `TYPE`, `CONST`, `VAR`) |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.ImportSpec` | Node type | One import path, optionally named, with its position |
| `ast.ImportSpec.Path` | Node field | Import path as a `*ast.BasicLit` string literal |
| `ast.ImportSpec.Pos` | Node method | Position of the import spec (its name or path) |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.FileSet.Position` | Positions | Converts a `token.Pos` into a `token.Position` (filename, line, column) |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |

## Lesson 02 — Parsing Directories

**21 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.File.Name` | Node field | Package name as an `*ast.Ident` |
| `ast.File.Pos` | Node method | Position of the file's `package` clause |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Name` | Node field | Declared type name |
| `ast.ValueSpec` | Node type | One `const`/`var` declaration inside a `GenDecl` (`Names`, `Type`, `Values`) |
| `ast.ValueSpec.Names` | Node field | Declared variable or constant names |
| `parser.AllErrors` | Parser flag | Parser flag: report all parse errors instead of stopping after the first few |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.FileSet` | Positions | Maps `token.Pos` offsets to source files and line/column positions |
| `token.FileSet.Position` | Positions | Converts a `token.Pos` into a `token.Position` (filename, line, column) |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |
| `token.Position.Filename` | Positions | Source file name |

## Lesson 03 — Walking and Inspecting

**23 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.CallExpr` | Node type | Function call expression (`Fun`, `Args`, optional ellipsis) |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.Filter` | Traversal | Predicate type `func(name string) bool` used with `FilterDecl`/`FilterFile`/`FilterPackage` to filter names |
| `ast.FilterDecl` | Traversal | Trims declared names in one declaration in place using a `Filter` predicate and reports whether any names remain |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.Ident.Pos` | Node method | Position of the identifier |
| `ast.Inspect` | Traversal | Depth-first traversal calling the callback for each node; return false to stop descending into that node's children |
| `ast.Node` | Traversal | Interface implemented by every AST node; exposes `Pos()` and `End()` |
| `ast.StructType` | Node type | Struct type node with a `Fields` list |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.ValueSpec` | Node type | One `const`/`var` declaration inside a `GenDecl` (`Names`, `Type`, `Values`) |
| `ast.Visitor` | Traversal | Interface used by `ast.Walk`; `Visit` is called for each node and returns the next visitor or nil |
| `ast.Walk` | Traversal | Walks the AST by calling `Visitor.Visit` on each node; a nil returned visitor stops descending |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.FileSet.Position` | Positions | Converts a `token.Pos` into a `token.Position` (filename, line, column) |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |

## Lesson 04 — Printing and Formatting

**25 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.CommentGroup` | Comments | Group of adjacent comments stored in `List` |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Doc` | Node field | Doc comment group attached to the declaration |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.Print` | Debug printing | Writes a debug dump of an AST node and its positions to stdout (not source code) |
| `format.Node` | Formatting | Formats an AST node into canonical gofmt-style source, keeping comments where available |
| `format.Source` | Formatting | Formats raw Go source bytes into canonical gofmt-style source |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `printer.CommentedNode` | Printing | Wraps a node with comment groups so a partial node prints with its comments |
| `printer.CommentedNode.Comments` | Printing | Comment groups printed with the wrapped node |
| `printer.CommentedNode.Node` | Printing | The wrapped AST node |
| `printer.Config` | Printing | Printer configuration (`Mode`, `Tabwidth`, `Indent`) with an `Fprint` method |
| `printer.Config.Fprint` | Printing | Prints an AST node using this printer configuration |
| `printer.Config.Mode` | Printing | Bitmask of printer modes (for example `UseSpaces` combined with `TabIndent`) |
| `printer.Config.Tabwidth` | Printing | Tab width used for indentation and alignment |
| `printer.Fprint` | Printing | Pretty-prints an AST node to an `io.Writer` using the default printer |
| `printer.TabIndent` | Printer flag | Printer mode: indent with tabs (using `Tabwidth` for alignment) |
| `printer.UseSpaces` | Printer flag | Printer mode: use spaces instead of tabs for indentation |
| `token.FileSet` | Positions | Maps `token.Pos` offsets to source files and line/column positions |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |

## Lesson 05 — Building from Scratch

**57 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.BasicLit` | Node type | Literal node (`Kind` token and `Value` text) |
| `ast.BasicLit.Kind` | Node field | Token kind of the literal (`token.INT`, `token.STRING`, ...) |
| `ast.BasicLit.Value` | Node field | Literal text exactly as written (including quotes for strings) |
| `ast.BinaryExpr` | Node type | Binary expression `X Op Y` |
| `ast.BinaryExpr.Op` | Node field | Operator token (for example `token.ADD`) |
| `ast.BinaryExpr.X` | Node field | Left operand expression |
| `ast.BinaryExpr.Y` | Node field | Right operand expression |
| `ast.BlockStmt` | Node type | Braced statement block with a `List` of statements |
| `ast.BlockStmt.List` | Node field | Statements in the block, in source order |
| `ast.Decl` | Node type | Interface implemented by every declaration node |
| `ast.Expr` | Node type | Interface implemented by every expression node |
| `ast.Field` | Node type | Group of named fields (`Names`) or an embedded field sharing one `Type` |
| `ast.Field.Names` | Node field | Declared field names; nil for an embedded field |
| `ast.Field.Type` | Node field | Type shared by the field names (or the embedded type) |
| `ast.FieldList` | Node type | List of fields used for parameters, results, or struct fields |
| `ast.FieldList.List` | Node field | Fields in the list |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.File.Name` | Node field | Package name as an `*ast.Ident` |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Body` | Node field | Function body block; nil for bodyless declarations |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.FuncDecl.Type` | Node field | Function signature (parameters and results) |
| `ast.FuncType` | Node type | Function signature type (`Params` and `Results` field lists) |
| `ast.FuncType.Params` | Node field | Parameter field list |
| `ast.FuncType.Results` | Node field | Result field list (nil if none) |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.GenDecl.Tok` | Node field | Declaration keyword token (`IMPORT`, `TYPE`, `CONST`, `VAR`) |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.ImportSpec` | Node type | One import path, optionally named, with its position |
| `ast.ImportSpec.Path` | Node field | Import path as a `*ast.BasicLit` string literal |
| `ast.IsExported` | AST helper | Reports whether a name starts with an uppercase letter (is exported) |
| `ast.NewIdent` | Construction | Creates a new `*ast.Ident` with the given name |
| `ast.Print` | Debug printing | Writes a debug dump of an AST node and its positions to stdout (not source code) |
| `ast.ReturnStmt` | Node type | Return statement with a `Results` expression list |
| `ast.ReturnStmt.Results` | Node field | Returned expression list |
| `ast.Spec` | Node type | Interface implemented by every declaration spec (`ImportSpec`, `ValueSpec`, `TypeSpec`) |
| `ast.Stmt` | Node type | Interface implemented by every statement node |
| `ast.StructType` | Node type | Struct type node with a `Fields` list |
| `ast.StructType.Fields` | Node field | `FieldList` of struct fields |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Name` | Node field | Declared type name |
| `ast.TypeSpec.Type` | Node field | Underlying type expression |
| `ast.ValueSpec` | Node type | One `const`/`var` declaration inside a `GenDecl` (`Names`, `Type`, `Values`) |
| `ast.ValueSpec.Names` | Node field | Declared variable or constant names |
| `ast.ValueSpec.Type` | Node field | Optional explicit type |
| `ast.ValueSpec.Values` | Node field | Optional initializer expressions |
| `format.Node` | Formatting | Formats an AST node into canonical gofmt-style source, keeping comments where available |
| `token.ADD` | Token constant | Token constant for the `+` operator (`BinaryExpr.Op`) |
| `token.CONST` | Token constant | Token constant for the `const` declaration keyword |
| `token.IMPORT` | Token constant | Token constant for the `import` declaration keyword |
| `token.INT` | Token constant | Token constant for an integer literal |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |
| `token.STRING` | Token constant | Token constant for a string literal |
| `token.TYPE` | Token constant | Token constant for the `type` declaration keyword |
| `token.VAR` | Token constant | Token constant for the `var` declaration keyword |

## Lesson 06 — Modifying an Existing AST

**44 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.BasicLit` | Node type | Literal node (`Kind` token and `Value` text) |
| `ast.BasicLit.Kind` | Node field | Token kind of the literal (`token.INT`, `token.STRING`, ...) |
| `ast.BasicLit.Value` | Node field | Literal text exactly as written (including quotes for strings) |
| `ast.BlockStmt.List` | Node field | Statements in the block, in source order |
| `ast.CallExpr` | Node type | Function call expression (`Fun`, `Args`, optional ellipsis) |
| `ast.CallExpr.Args` | Node field | Argument expressions passed to the call |
| `ast.CallExpr.Fun` | Node field | Expression naming the called function |
| `ast.Decl` | Node type | Interface implemented by every declaration node |
| `ast.Expr` | Node type | Interface implemented by every expression node |
| `ast.ExprStmt` | Node type | Expression used as a statement (`X`) |
| `ast.ExprStmt.X` | Node field | The expression used as a statement |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.File.Imports` | Node field | Convenience index of import specs (the printer uses `GenDecl.Specs`) |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Body` | Node field | Function body block; nil for bodyless declarations |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.GenDecl.Tok` | Node field | Declaration keyword token (`IMPORT`, `TYPE`, `CONST`, `VAR`) |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.IfStmt` | Node type | If statement with a condition (`Cond`) and body |
| `ast.IfStmt.Cond` | Node field | Condition expression |
| `ast.ImportSpec` | Node type | One import path, optionally named, with its position |
| `ast.ImportSpec.Path` | Node field | Import path as a `*ast.BasicLit` string literal |
| `ast.Inspect` | Traversal | Depth-first traversal calling the callback for each node; return false to stop descending into that node's children |
| `ast.NewIdent` | Construction | Creates a new `*ast.Ident` with the given name |
| `ast.Node` | Traversal | Interface implemented by every AST node; exposes `Pos()` and `End()` |
| `ast.SelectorExpr` | Node type | Selector expression `X.Sel` |
| `ast.SelectorExpr.Sel` | Node field | Selected identifier (field or method name) |
| `ast.SelectorExpr.X` | Node field | Receiver or package expression before the dot |
| `ast.Spec` | Node type | Interface implemented by every declaration spec (`ImportSpec`, `ValueSpec`, `TypeSpec`) |
| `ast.Stmt` | Node type | Interface implemented by every statement node |
| `ast.ValueSpec` | Node type | One `const`/`var` declaration inside a `GenDecl` (`Names`, `Type`, `Values`) |
| `ast.ValueSpec.Names` | Node field | Declared variable or constant names |
| `format.Node` | Formatting | Formats an AST node into canonical gofmt-style source, keeping comments where available |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.IMPORT` | Token constant | Token constant for the `import` declaration keyword |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |
| `token.STRING` | Token constant | Token constant for a string literal |
| `token.VAR` | Token constant | Token constant for the `var` declaration keyword |

## Lesson 07 — Comments and Comment Map

**24 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.Comment` | Comments | Single line or block comment with `Text` and position |
| `ast.Comment.Pos` | Node method | Position of the comment's opening `//` or `/*` |
| `ast.Comment.Text` | Comments | Raw comment text including `//` or `/* */` delimiters |
| `ast.CommentGroup` | Comments | Group of adjacent comments stored in `List` |
| `ast.CommentGroup.List` | Comments | Comments in the group |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Comments` | Node field | All comment groups in the file (populated by `parser.ParseComments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Doc` | Node field | Doc comment group attached to the declaration |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Doc` | Node field | Doc comment group attached to the declaration |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.GenDecl.Tok` | Node field | Declaration keyword token (`IMPORT`, `TYPE`, `CONST`, `VAR`) |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.NewCommentMap` | Comments | Builds a map from AST nodes to the comment groups associated with them |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Name` | Node field | Declared type name |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.FileSet.Position` | Positions | Converts a `token.Pos` into a `token.Position` (filename, line, column) |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |

## Lesson 08 — AST Objects and Scopes

**30 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.AssignStmt` | Node type | Assignment or short declaration; has `Tok`, `Lhs`, and `Rhs` |
| `ast.AssignStmt.Lhs` | Node field | Left-hand side expressions being assigned or declared |
| `ast.AssignStmt.Tok` | Node field | Assignment token (for example `token.DEFINE` or `token.ASSIGN`) |
| `ast.Expr` | Node type | Interface implemented by every expression node |
| `ast.Field` | Node type | Group of named fields (`Names`) or an embedded field sharing one `Type` |
| `ast.Field.Names` | Node field | Declared field names; nil for an embedded field |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Name` | Node field | Package name as an `*ast.Ident` |
| `ast.ForStmt` | Node type | Traditional `for` statement with init, condition, post, and body |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.Ident.Pos` | Node method | Position of the identifier |
| `ast.Inspect` | Traversal | Depth-first traversal calling the callback for each node; return false to stop descending into that node's children |
| `ast.Node` | Traversal | Interface implemented by every AST node; exposes `Pos()` and `End()` |
| `ast.RangeStmt` | Node type | Range loop with `Tok`, `Key`, `Value`, range expression, and body |
| `ast.SelectorExpr` | Node type | Selector expression `X.Sel` |
| `ast.SelectorExpr.Sel` | Node field | Selected identifier (field or method name) |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Name` | Node field | Declared type name |
| `ast.ValueSpec` | Node type | One `const`/`var` declaration inside a `GenDecl` (`Names`, `Type`, `Values`) |
| `ast.ValueSpec.Names` | Node field | Declared variable or constant names |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.DEFINE` | Token constant | Token constant for the `:=` short variable declaration operator |
| `token.FileSet.Position` | Positions | Converts a `token.Pos` into a `token.Position` (filename, line, column) |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |
| `token.Position.Column` | Positions | 1-based column number |
| `token.Position.Line` | Positions | 1-based line number |

## Lesson 09 — Combined Tool: Rename

**23 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.CompositeLit` | Node type | Composite literal with a `Type` and element list (`Elts`) |
| `ast.CompositeLit.Elts` | Node field | Elements of the composite literal |
| `ast.Field.Names` | Node field | Declared field names; nil for an embedded field |
| `ast.FieldList.List` | Node field | Fields in the list |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.Inspect` | Traversal | Depth-first traversal calling the callback for each node; return false to stop descending into that node's children |
| `ast.KeyValueExpr` | Node type | `Key: Value` pair inside a composite literal |
| `ast.KeyValueExpr.Key` | Node field | Key expression of a `key: value` pair |
| `ast.Node` | Traversal | Interface implemented by every AST node; exposes `Pos()` and `End()` |
| `ast.SelectorExpr` | Node type | Selector expression `X.Sel` |
| `ast.SelectorExpr.Sel` | Node field | Selected identifier (field or method name) |
| `ast.StructType` | Node type | Struct type node with a `Fields` list |
| `ast.StructType.Fields` | Node field | `FieldList` of struct fields |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Type` | Node field | Underlying type expression |
| `format.Node` | Formatting | Formats an AST node into canonical gofmt-style source, keeping comments where available |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.FileSet` | Positions | Maps `token.Pos` offsets to source files and line/column positions |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |

## Lesson 10 — Combined Tool: Deadcode

**25 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.File.Name` | Node field | Package name as an `*ast.Ident` |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.FuncDecl.Recv` | Node field | Receiver field list for methods; nil for plain functions |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.Ident.Pos` | Node method | Position of the identifier |
| `ast.Inspect` | Traversal | Depth-first traversal calling the callback for each node; return false to stop descending into that node's children |
| `ast.IsExported` | AST helper | Reports whether a name starts with an uppercase letter (is exported) |
| `ast.Node` | Traversal | Interface implemented by every AST node; exposes `Pos()` and `End()` |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Name` | Node field | Declared type name |
| `ast.ValueSpec` | Node type | One `const`/`var` declaration inside a `GenDecl` (`Names`, `Type`, `Values`) |
| `ast.ValueSpec.Names` | Node field | Declared variable or constant names |
| `parser.AllErrors` | Parser flag | Parser flag: report all parse errors instead of stopping after the first few |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.FileSet` | Positions | Maps `token.Pos` offsets to source files and line/column positions |
| `token.FileSet.Position` | Positions | Converts a `token.Pos` into a `token.Position` (filename, line, column) |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |

## Lesson 11 — Combined Tool: Codegen

**55 APIs**

| API | Category | What it does |
|-----|----------|--------------|
| `ast.BasicLit` | Node type | Literal node (`Kind` token and `Value` text) |
| `ast.BasicLit.Kind` | Node field | Token kind of the literal (`token.INT`, `token.STRING`, ...) |
| `ast.BasicLit.Value` | Node field | Literal text exactly as written (including quotes for strings) |
| `ast.BlockStmt` | Node type | Braced statement block with a `List` of statements |
| `ast.BlockStmt.List` | Node field | Statements in the block, in source order |
| `ast.CallExpr` | Node type | Function call expression (`Fun`, `Args`, optional ellipsis) |
| `ast.CallExpr.Args` | Node field | Argument expressions passed to the call |
| `ast.CallExpr.Fun` | Node field | Expression naming the called function |
| `ast.Decl` | Node type | Interface implemented by every declaration node |
| `ast.Expr` | Node type | Interface implemented by every expression node |
| `ast.Field` | Node type | Group of named fields (`Names`) or an embedded field sharing one `Type` |
| `ast.Field.Names` | Node field | Declared field names; nil for an embedded field |
| `ast.Field.Type` | Node field | Type shared by the field names (or the embedded type) |
| `ast.FieldList` | Node type | List of fields used for parameters, results, or struct fields |
| `ast.FieldList.List` | Node field | Fields in the list |
| `ast.File` | Node type | Root of a parsed Go source file (`Name`, `Decls`, `Imports`, `Comments`) |
| `ast.File.Decls` | Node field | Top-level declarations in source order |
| `ast.File.Name` | Node field | Package name as an `*ast.Ident` |
| `ast.FuncDecl` | Node type | Function or method declaration (`Recv`, `Name`, `Type`, `Body`, `Doc`) |
| `ast.FuncDecl.Body` | Node field | Function body block; nil for bodyless declarations |
| `ast.FuncDecl.Name` | Node field | Function or method name |
| `ast.FuncDecl.Recv` | Node field | Receiver field list for methods; nil for plain functions |
| `ast.FuncDecl.Type` | Node field | Function signature (parameters and results) |
| `ast.FuncType` | Node type | Function signature type (`Params` and `Results` field lists) |
| `ast.FuncType.Results` | Node field | Result field list (nil if none) |
| `ast.GenDecl` | Node type | Grouped `const`/`var`/`type`/`import` declaration (`Tok`, `Specs`) |
| `ast.GenDecl.Specs` | Node field | Declaration specs (`ImportSpec`, `TypeSpec`, `ValueSpec`) |
| `ast.GenDecl.Tok` | Node field | Declaration keyword token (`IMPORT`, `TYPE`, `CONST`, `VAR`) |
| `ast.Ident` | Node type | Identifier node; its `Name` is the identifier text |
| `ast.Ident.Name` | Node field | Identifier text |
| `ast.ImportSpec` | Node type | One import path, optionally named, with its position |
| `ast.ImportSpec.Path` | Node field | Import path as a `*ast.BasicLit` string literal |
| `ast.Inspect` | Traversal | Depth-first traversal calling the callback for each node; return false to stop descending into that node's children |
| `ast.NewIdent` | Construction | Creates a new `*ast.Ident` with the given name |
| `ast.Node` | Traversal | Interface implemented by every AST node; exposes `Pos()` and `End()` |
| `ast.ReturnStmt` | Node type | Return statement with a `Results` expression list |
| `ast.ReturnStmt.Results` | Node field | Returned expression list |
| `ast.SelectorExpr` | Node type | Selector expression `X.Sel` |
| `ast.SelectorExpr.Sel` | Node field | Selected identifier (field or method name) |
| `ast.SelectorExpr.X` | Node field | Receiver or package expression before the dot |
| `ast.Spec` | Node type | Interface implemented by every declaration spec (`ImportSpec`, `ValueSpec`, `TypeSpec`) |
| `ast.Stmt` | Node type | Interface implemented by every statement node |
| `ast.StructType` | Node type | Struct type node with a `Fields` list |
| `ast.StructType.Fields` | Node field | `FieldList` of struct fields |
| `ast.TypeSpec` | Node type | One type declaration inside a `GenDecl` (`Name`, `Type`) |
| `ast.TypeSpec.Name` | Node field | Declared type name |
| `ast.TypeSpec.Type` | Node field | Underlying type expression |
| `format.Node` | Formatting | Formats an AST node into canonical gofmt-style source, keeping comments where available |
| `parser.ParseComments` | Parser flag | Parser flag: keep comments in the AST (`File.Comments` and `Doc` fields) |
| `parser.ParseFile` | Parsing | Parses one source file into an `*ast.File` using the given `FileSet` and mode flags |
| `parser.SkipObjectResolution` | Parser flag | Parser flag: skip deprecated, type-blind `ast.Object` resolution and keep syntax only |
| `token.IMPORT` | Token constant | Token constant for the `import` declaration keyword |
| `token.NewFileSet` | Positions | Creates an empty `FileSet` for resolving `token.Pos` values to files and line/column positions |
| `token.STRING` | Token constant | Token constant for a string literal |
| `token.TYPE` | Token constant | Token constant for the `type` declaration keyword |

---

**Total:** 120 distinct APIs used across the 11 lessons.
