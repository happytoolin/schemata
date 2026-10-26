# Velo

Fast validation for Go structs and JSON documents.

Velo generates validation methods from struct tags and compiles JSON schemas for use at runtime. Both APIs can check a value, return the first error, or collect a list of issues. The runtime uses safe Go and depends only on the standard library.

- **Struct validation:** typed checks generated with `go generate`. Tags follow [go-playground/validator](https://github.com/go-playground/validator).
- **JSON validation:** a strict streaming parser and exact decimal comparisons, with no code generation.
- **Consistent errors:** JSON Pointer paths and rule names, without rejected values.
- **Standard Go workflow:** commit generated files and use normal `go build` and `go test` commands.

Requires **Go 1.27.1 or later**. No experimental compiler flags are needed.

## Install

The repository is currently private. Configure Git credentials with repository access and add `github.com/happytoolin/velo` to `GOPRIVATE`. See the [guide](docs/guide.md#install) for setup and CI instructions.

```sh
go get github.com/happytoolin/velo@latest
```

The import path is `github.com/happytoolin/velo`. The package name is `velo`.

## Validate structs

Add a generation directive and validation tags to a model, for example in `models.go`:

```go
package main

//go:generate go run github.com/happytoolin/velo/cmd/velogen

type Signup struct {
    Name  string `json:"name" velo:"required,min=3,max=32,ascii_alnum"`
    Age   int    `json:"age" velo:"min=18,max=130"`
    Email string `json:"email" velo:"email"`
}
```

Call the generated methods from your application, for example in `main.go`:

```go
package main

import "fmt"

func main() {
    request := Signup{Name: "Ada123", Age: 17, Email: "ada@example.com"}
    fmt.Println(request.Validate())
}
```

Generate and run:

```sh
go generate ./...
go run .
```

Output:

```text
/age: min
```

Velo writes `velo.gen.go` beside your models. Run `go generate ./...` after you change models or tags, and commit the generated file with those changes. Normal builds use the committed code. Do not edit generated files by hand.

## Validate JSON

Use a compiled schema when your input is JSON bytes or your schema is supplied at runtime. This program needs no generated files:

```go
package main

import (
    "fmt"
    "log"

    "github.com/happytoolin/velo"
)

func main() {
    schema, err := velo.Compile([]byte(`{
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

    fmt.Println(schema.ValidateJSON([]byte(`{"name":"Ada","age":17}`)))
    fmt.Println(schema.CheckJSON([]byte(`{"name":"Ada","age":18.0}`)))
}
```

Output:

```text
/age: minimum
true
```

Compile once at startup, and share the immutable `Schema` across requests and goroutines. Velo supports [JSON Schema 2020-12](docs/json-schema.md) and passes every required test of the official test suite. By default, compilation rejects unknown keywords, so a misspelled keyword causes an error. `CompileOptions.IgnoreUnknown` ignores unknown keywords, as the specification says. Velo also accepts [schemas of drafts 2019-09, 7, 6, 4, and 3, and of the unreleased v1 as a preview](docs/json-schema-drafts.md), and `$schema` selects the draft.

Velo passes every test of the official JSON Schema Test Suite for drafts 2020-12, 2019-09, 7, 6, 4, and 3, also the optional and format tests. The [compliance comparison](docs/benchmarks/json-schema-compliance.md) runs the same suite on five other Go libraries:

![Official JSON Schema Test Suite: tests passed by library and draft](docs/images/json-schema-compliance-drafts.svg)

## Choose a result

| Result | Generated method | Compiled schema |
|---|---|---|
| Boolean | `request.Check()` | `schema.CheckJSON(body)` |
| First issue as an error | `request.Validate()` | `schema.ValidateJSON(body)` |
| All issues | `request.ValidateAll()` | `schema.ValidateAllJSON(body)` |
| Up to `n` issues in a reused slice | `request.AppendIssues(dst, n)` | `schema.AppendIssues(dst, body, n)` |

All result modes accept the same values and report the same first issue. Each issue is a `velo.Issue` with a JSON Pointer `Path` and a `Rule` name:

```json
[{"path":"/age","rule":"minimum"}]
```

## Documentation

| Document | Content |
|---|---|
| [Guide](docs/guide.md) | Installation, first programs, optional fields, HTTP requests, and presence semantics. |
| [Struct rules](docs/rules.md) | Every supported tag, its types, and its empty-value behavior. |
| [JSON Schema](docs/json-schema.md) | The supported keywords, references, exact numbers, and issue order. |
| [Other JSON Schema drafts](docs/json-schema-drafts.md) | The differences of drafts 2019-09, 7, 6, 4, and 3, and of the v1 preview, and their test suite results. |
| [API reference](docs/api.md) | Generated methods, compiled schemas, issues, limits, and helper functions. |
| [Generator](docs/generator.md) | Model discovery, `velogen` flags, strict JSON decoding, and CI checks. |
| [Architecture](docs/architecture.md) | How the generator, the schema runtime, and the upstream comparison fit together. |
| [Benchmarks](docs/benchmarks/README.md) | Measured comparisons, the upstream rule matrix, and the performance log. |

## Performance

The following request cases include strict JSON decoding and collection of all issues. Both validators return the same ordered paths and rules.

| Valid request | Velo ns/op | go-playground ns/op | Speed ratio | Allocations: Velo / go-playground |
|---|---:|---:|---:|---:|
| Text, 12 fields | 976.5 | 2,791.0 | 2.86× | 1 / 13 |
| Bounds, 13 fields | 956.9 | 2,269.0 | 2.37× | 1 / 22 |
| Batch, 3 nested entries | 2,191.0 | 4,160.0 | 1.90× | 4 / 40 |

These are medians of five 200 ms samples on Apple M4, Go 1.27.1, darwin/arm64, with `GOMAXPROCS=1`, measured on 26 September 2026 against go-playground/validator v10.30.5. They are synthetic workloads, not a general speed guarantee, and go-playground supports more features. See the [benchmark reports](docs/benchmarks/README.md) for every case, the method, and the limits.

## Examples

Run these commands from a clone of the repository:

| Example | Command | Covers |
|---|---|---|
| [Native structs](examples/native/main.go) | `go run ./examples/native` | Generated methods, sibling comparisons, and typed errors. |
| [JSON Schema](examples/jsonschema/main.go) | `go run ./examples/jsonschema` | An embedded schema, exact numbers, arrays, and strict parsing. |
| [HTTP handler](examples/http/main.go) | `go run ./examples/http` | Startup compilation, body limits, and JSON error responses. |

The [example guide](examples/README.md) lists more examples, expected output, and HTTP requests.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow, the check and fuzz scripts, and the rules for speed changes.

## License

Velo is licensed under the [Apache License 2.0](LICENSE). Vendored third-party files keep their own licenses. Each license file is next to those files, as in `testdata/json-schema-suite`. [NOTICE](NOTICE) lists the third-party data in the runtime, such as the Unicode tables and the embedded meta-schemas.
