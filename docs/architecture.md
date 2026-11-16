# Architecture

The root `schemata` package compiles and validates JSON Schema documents, and has no dependencies. The `benchmarks/schema` module compares it with other Go libraries and runs the external test suites.

## Package

The `schemata` package compiles each draft to the same immutable schema nodes, so validation uses one code path for all drafts.

| File | Job |
|---|---|
| `schema.go` | The public API and `CompileOptions`. Start each validation call. |
| `issue.go` | The `Issue` type and its error text. |
| `compile.go` | Check keywords and build the schema nodes. |
| `draft.go` | The keywords, vocabularies, format names, and format checks of each draft. |
| `vocab.go` | `$schema`, custom meta-schemas, `$vocabulary`, and the embedded meta-schemas in `metaschema/`. |
| `refs.go` | Base URIs, `$id`, anchors, `$ref` resolution, Loader calls, and reference cycles. |
| `dynamic.go` | Bind `$dynamicRef` and `$recursiveRef` at compile time. |
| `json.go` | Visit JSON tokens, check the draft 7 content keywords, and record failures. |
| `content.go` | Find the content annotations of a valid body, and check each string-encoded document. |
| `values.go` | Read and compare `const` and `enum` values. |
| `unevaluated.go` | Find the members and items for `unevaluatedProperties` and `unevaluatedItems`. |
| `decimal.go`, `multiple.go` | Compare numbers and check `multipleOf` without conversion to `float64`. |
| `format.go` | The asserted formats. |
| `limits.go` | The work budget. Fail the value and stop the check when a pattern match or the walk reaches a limit. |
| `internal/idna` | IDNA2008 for `hostname`, `idn-hostname`, and `idn-email`: `idna.go`, `punycode.go`, and `tables.go`. `benchmarks/schema/cmd/idna-tables` generates the tables. |
| `internal/regexdfa` | A table of states for a regular expression, built from its `regexp/syntax` program. It gives the `regexp` result in time linear in the text. |
| `internal/ecmaregex/parse.go` | Parse ECMA-262 patterns and translate them to Go `regexp`. |
| `internal/ecmaregex/engine.go` | The backtracking engine for the patterns that Go `regexp` cannot express, with its step and memory limits. |
| `internal/ecmaregex/set.go`, `internal/ecmaregex/tables.go` | Code point sets and Unicode property tables. `benchmarks/schema/cmd/ecma-property-tables` generates the tables. |

## Tests

The package tests run the official JSON Schema Test Suite in `testdata/json-schema-suite`, and compare `IsValid`, `Validate`, and `ValidateAll` for each case. The `benchmarks/schema` module runs the other suites, the compliance and speed comparisons, and the table generators. See its [README](../benchmarks/schema/README.md).
