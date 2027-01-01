//go:build exercise

package main

import "go/ast"

// structFieldNames returns the declared field names of the named struct type
// in f in source order, skipping embedded fields (fields with no Names).
func structFieldNames(f *ast.File, structName string) []string {
	// TODO: find the TypeSpec/StructType and collect field.Names.
	return nil
}

// stringFormat returns the Sprintf format string for structName and fields,
// e.g. "Circle{Radius:%v}" or "Rect{Width:%v, Height:%v}".
func stringFormat(structName string, fields []string) string {
	// TODO: join field fragments with ", " inside structName + "{" + "}" .
	return ""
}
