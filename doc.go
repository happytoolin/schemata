// Package velo validates Go structs and JSON documents.
//
// Velo has two entry points that return the same [Issue] type:
//
//   - The velogen command generates IsValid, Validate, ValidateAll, and
//     DecodeJSON methods from velo struct tags. Add
//     //go:generate go run github.com/happytoolin/velo/cmd/velogen to a
//     package with tagged structs and run go generate.
//   - [Compile] builds a [Schema] from a JSON Schema document of draft
//     2020-12, 2019-09, 7, 6, 4, or 3, or of the v1 preview. A Schema validates
//     raw JSON bytes and is safe for concurrent use.
//
// Each API can report a boolean result, the first issue as an error, or all
// issues. All result modes accept the same values and report the same first
// issue. The [Validator] interface holds the three generated methods. An issue holds a JSON
// Pointer path and a rule name; it never holds the rejected value.
//
// The exported check functions, such as [Email], [UUID], and [Unique], are the
// helpers that generated code calls. Each one can also be called directly.
//
// See https://github.com/happytoolin/velo for the rule reference and the
// guide.
package velo
