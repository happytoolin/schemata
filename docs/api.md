# API reference

This page lists the compiled schema API and the `Issue` type. Run `go doc github.com/happytoolin/velo/jsonschema` for the package documentation.

## Compiled schemas

Package `github.com/happytoolin/velo/jsonschema` holds the compiled schema API.

| Function or method | Result |
|---|---|
| `jsonschema.Compile(schemaJSON []byte) (*jsonschema.Schema, error)` | Compiles a supported schema, or returns a compile error. |
| `jsonschema.CompileOptions{...}.Compile(schemaJSON []byte) (*jsonschema.Schema, error)` | Compiles with options: `AssertFormat` checks `format` values, `AssertContent` checks the content keywords, `Loader` returns the remote documents that references and `$schema` name, `IgnoreUnknown` ignores unknown keywords and format names, `DefaultDialect` sets the draft of a document without `$schema`, and `PreviewV1` accepts the unreleased v1 dialect. See [JSON Schema](json-schema.md) and [Other JSON Schema drafts](json-schema-drafts.md). |
| `(*Schema).IsValid(body []byte) bool` | `true` when the body is valid JSON and satisfies the schema. |
| `(*Schema).Validate(body []byte) error` | The first `velo.Issue`, or `nil` on success. |
| `(*Schema).ValidateAll(body []byte) []velo.Issue` | All issues in validation order, or `nil` on success. |
| `(*Schema).ValidateContent(body []byte) []jsonschema.ContentIssue` | With `AssertContent`, the failures of the string-encoded documents in a valid body, or `nil`. From 2019-09, this result is apart from the instance result. See [Content results](json-schema.md#content-results). |

Compile once at startup or when the schema changes. Reuse the immutable `Schema` across requests and goroutines. Each call owns its parser state. Compilation does not retain the schema buffer, and validation does not retain the request body. Do not mutate a buffer while a call reads it.

A nil or zero-value `Schema` fails validation. Diagnostic calls report `schema` at the root path. See [schema issue order](json-schema.md#issues-and-order) for traversal and syntax errors.

## Issues

The validation methods return this issue type:

```go
type Issue struct {
    Path string `json:"path"`
    Rule string `json:"rule"`
}
```

| Method | Result |
|---|---|
| `(Issue).Error() string` | Formats `path: rule`, or just `rule` for a root issue. |

`Path` is a JSON Pointer, such as `/users/1/age`. An empty path refers to the root. Property names escape `~` as `~0` and `/` as `~1`. `Rule` is the schema keyword that failed. Issues contain no rejected values.

`ValidateAll` returns a new slice on each failed call. The caller owns it. A valid body returns `nil`. A compiled schema allocates for a valid body when it reads a value again, such as for `oneOf`. Input bytes must not change during validation.

Read the issue fields instead of parsing error text. You can encode issues directly as JSON:

```json
[{"path":"/age","rule":"minimum"}]
```

`ValidateContent` returns a `ContentIssue` for each failure in a string-encoded document:

```go
type ContentIssue struct {
    Path        string `json:"path"`
    ContentPath string `json:"contentPath"`
    Rule        string `json:"rule"`
}
```

`Path` is the JSON Pointer of the string in the body. `ContentPath` is the JSON Pointer in the decoded document, and `Rule` is the keyword that failed there.

## Typed errors

Use the issue fields for typed error handling. Do not parse the error text:

```go
if err := schema.Validate(body); err != nil {
    if issue, ok := errors.AsType[velo.Issue](err); ok {
        fmt.Printf("path=%q rule=%q
", issue.Path, issue.Rule)
    }
}
```

`Issue` is a value type. Use `velo.Issue`, not `*velo.Issue`, with `errors.AsType`.
