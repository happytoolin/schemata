// Package velo holds the [Issue] type that the JSON Schema validator returns.
//
// Package [github.com/happytoolin/velo/jsonschema] compiles a JSON Schema
// document and validates raw JSON bytes. It can report a boolean result, the
// first issue as an error, or all issues. All result modes accept the same
// values and report the same first issue. An issue holds a JSON Pointer path
// and a rule name; it never holds the rejected value.
//
// See https://github.com/happytoolin/velo for the JSON Schema reference.
package velo
