// Package velo validates Go structs and JSON documents.
//
// Velo has two entry points that return the same [Issue] type:
//
//   - The velogen command generates IsValid, Validate, ValidateAll, and
//     DecodeJSON methods from velo struct tags. Add
//     //go:generate go run github.com/happytoolin/velo/cmd/velogen to a
//     package with tagged structs and run go generate.
//   - Package [github.com/happytoolin/velo/jsonschema] compiles a JSON Schema
//     document and validates raw JSON bytes.
//
// Each API can report a boolean result, the first issue as an error, or all
// issues. All result modes accept the same values and report the same first
// issue. The [Validator] interface holds the three generated methods. An
// issue holds a JSON Pointer path and a rule name; it never holds the rejected
// value.
//
// The exported check functions, such as [Email], [UUID], and [Unique], are the
// helpers that generated code calls. Each one can also be called directly.
//
// See https://github.com/happytoolin/velo for the rule reference and the
// guide.
package velo
