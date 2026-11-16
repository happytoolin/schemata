# Schemata

Fast JSON Schema validation for Go.

Schemata compiles JSON schemas and validates raw JSON bytes. It can check a document, return the first error, or collect a list of issues. The runtime uses safe Go and depends only on the standard library.

- **Strict JSON:** a streaming parser and exact decimal comparisons.
- **Full suite compliance:** every test of the official JSON Schema Test Suite for drafts 2020-12, 2019-09, 7, 6, 4, and 3.
- **Consistent errors:** JSON Pointer paths and keyword names, without rejected values.
- **Bounded work:** limits on schema size, nesting, and evaluation work stop hostile input.

Requires **Go 1.27.1 or later**. No experimental compiler flags are needed.

## Install

```sh
go get github.com/happytoolin/schemata@latest
```

The import path is `github.com/happytoolin/schemata`. The package name is `schemata`.

This project was named Velo. Its struct-tag validator and the `velogen` generator are archived at the [`struct-validator-archive`](https://github.com/happytoolin/schemata/tree/struct-validator-archive) tag.

## Validate JSON

Compile a schema, then validate JSON bytes with it:

```go
package main

import (
    "fmt"
    "log"

    "github.com/happytoolin/schemata"
)

func main() {
    schema, err := schemata.Compile([]byte(`{
      "type": "object",
      "properties": {
        "name": {"type": "string", "minLength": 3, "maxLength": 32},
        "age":  {"type": "integer", "minimum": 18, "maximum": 130}
      },
      "required": ["name", "age"],
      "additionalProperties": false
    }`))
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(schema.Validate([]byte(`{"name":"Ada","age":17}`)))
    fmt.Println(schema.IsValid([]byte(`{"name":"Ada","age":18.0}`)))
}
```

Output:

```text
/age: minimum
true
```

Compile once at startup, and share the immutable `Schema` across requests and goroutines. Schemata supports [JSON Schema 2020-12](docs/json-schema.md). By default, compilation rejects unknown keywords, so a misspelled keyword causes an error. `CompileOptions.IgnoreUnknown` ignores unknown keywords, as the specification says. Schemata also accepts [schemas of drafts 2019-09, 7, 6, 4, and 3, and of the unreleased v1 as a preview](docs/json-schema-drafts.md), and `$schema` selects the draft.

Schemata passes every test of the official JSON Schema Test Suite for drafts 2020-12, 2019-09, 7, 6, 4, and 3, including the optional and format tests. The [compliance comparison](docs/benchmarks/json-schema-compliance.md) runs the same suite on five other Go libraries:

![Official JSON Schema Test Suite: tests passed by library and draft](docs/images/json-schema-compliance-drafts.svg)

## Choose a result

| Result | Method |
|---|---|
| Boolean | `schema.IsValid(body)` |
| First issue as an error | `schema.Validate(body)` |
| All issues, or nil | `schema.ValidateAll(body)` |

All result modes accept the same documents and report the same first issue. Each issue is a `schemata.Issue` with a JSON Pointer `Path` and a `Rule` name:

```json
[{"path":"/age","rule":"minimum"}]
```

## Documentation

| Document | Content |
|---|---|
| [JSON Schema](docs/json-schema.md) | The supported keywords, references, exact numbers, and issue order. |
| [Other JSON Schema drafts](docs/json-schema-drafts.md) | The differences of drafts 2019-09, 7, 6, 4, and 3, and of the v1 preview, and their test suite results. |
| [API reference](docs/api.md) | Compiled schemas, issues, and typed errors. |
| [Architecture](docs/architecture.md) | How the schema compiler, the runtime, and the tests fit together. |
| [Benchmarks](docs/benchmarks/README.md) | The compliance and speed comparisons with other Go libraries. |

## Performance

In this comparison, each request parses strict JSON and validates it. Lower is better.

![JSON Schema: time per request compared with Schemata](docs/images/json-schema-speed.svg)

These are medians of five 200 ms samples on Apple M4, Go 1.27.1, with `GOMAXPROCS=1`, measured on 28 and 29 October 2026. They are synthetic workloads, not a general speed guarantee. The other libraries support features that Schemata does not. See the [speed comparison](docs/benchmarks/speed.md) for every case, the method, and the limits.

## Examples

Run these commands from a clone of the repository:

| Example | Command | Covers |
|---|---|---|
| [JSON Schema](examples/jsonschema/main.go) | `go run ./examples/jsonschema` | An embedded schema, exact numbers, arrays, and strict parsing. |
| [HTTP handler](examples/http/main.go) | `go run ./examples/http` | Startup compilation, body limits, and JSON error responses. |

The [example guide](examples/README.md) gives the expected output and HTTP requests.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow, the check and fuzz scripts, and the rules for speed changes.

## License

Schemata is licensed under the [Apache License 2.0](LICENSE). Vendored third-party files keep their own licenses. Each license file is next to those files, as in `testdata/json-schema-suite`. [NOTICE](NOTICE) lists the third-party data in the runtime, such as the Unicode tables and the embedded meta-schemas.
