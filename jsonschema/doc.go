// Package jsonschema validates JSON documents with a JSON Schema.
//
// [Compile] builds a [Schema] from a JSON Schema document of draft 2020-12,
// 2019-09, 7, 6, 4, or 3, or of the v1 preview. [CompileOptions] changes how
// Compile reads the document. A Schema validates raw JSON bytes and is safe for
// concurrent use.
//
// A Schema reports a boolean result, the first issue as an error, or all
// issues, with the [velo.Issue] type that generated models also use. All result
// modes accept the same documents and report the same first issue.
//
// See docs/json-schema.md for the supported keywords and the differences from
// the specification.
package jsonschema
