# Guide

Velo has two entry points. Generated methods validate application structs. A compiled schema validates JSON bytes. Both return the same `velo.Issue` type. Use one result mode per call.

## Install

Use Go 1.27.1 or later. The repository is currently private, so Git must have credentials with access to `happytoolin/velo`. Set the private module path for this shell:

```sh
export GOPRIVATE=github.com/happytoolin/velo
```

If `GOPRIVATE` already contains other patterns, append Velo to that comma-separated list. Use the same setting in CI. This routes private module access through Git without asking a public proxy or checksum service to read the private repository. It does not grant repository access. See [Go private modules](https://go.dev/ref/mod#private-modules).

In an existing Go module:

```sh
go get github.com/happytoolin/velo@latest
```

For a new demo project, create the module first:

```sh
mkdir velo-demo
cd velo-demo
go mod init example.com/velo-demo
go get github.com/happytoolin/velo@latest
```

Commit `go.mod` and `go.sum`. They record the version you use. The generator commands below have no `@latest` suffix, so generation uses that same module version. See the [Go module reference](https://go.dev/ref/mod) for version selection.

## First application: native structs

Create `models.go`, or use another filename in your package:

```go
package main

//go:generate go run github.com/happytoolin/velo/cmd/velogen

type Signup struct {
    Name  string `json:"name" velo:"required,min=3,max=32,ascii_alnum"`
    Age   int    `json:"age" velo:"min=18,max=130"`
    Email string `json:"email" velo:"email"`
}
```

Create `main.go`:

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

The generator adds these methods to `Signup`:

```go
Check() bool
Validate() error
ValidateAll() []velo.Issue
AppendIssues(dst []velo.Issue, limit int) []velo.Issue
DecodeJSON(body []byte) error
```

`DecodeJSON` reads strict JSON into the model. It rejects unknown members, duplicate names, and invalid UTF-8. It replaces the model on success and leaves it unchanged on error. Call a validation method after it. For small, flat models, it can avoid the standard decoder's struct field lookup. It may use more memory because one decoded string can keep a copy of the whole small input alive. See the [measured cost](benchmarks/generated-decode.md).

Models and their nested types can use different files in the same package. The directive selects structs with `velo` tags automatically. Put the directive in only one file per package. Regenerate after changing fields or tags. Unsupported field types and tags in selected or nested models stop generation. Do not edit `velo.gen.go` by hand. The [request examples](../examples/requests) split models across `models.go`, `people.go`, and `config.go`.

## Optional scalar fields

Use a scalar pointer when zero is a supplied value:

```go
type Patch struct {
    Age *int `json:"age" velo:"min=0,max=130"`
    Enabled *bool `json:"enabled" velo:"required"`
}
```

A nil `Age` skips its bounds. A pointer to zero passes them. `Enabled` must be non-nil; a pointer to false passes `required`. Missing and null JSON fields both decode to nil. Use the schema API if those states must differ. The same pointer behavior applies to string, int64, and float64 rules. Rules keep their tag order. Sibling rules compare pointed values; a present left value with a nil sibling fails.

See the [consumer fixtures](../examples/consumer) for checkout, imported addresses, and partial updates.

## Generate across a package tree

To generate for many packages with one command, run `go run github.com/happytoolin/velo/cmd/velogen ./...`. The [generator reference](generator.md) describes model selection, build configuration, and flags.

## More native rules

Use familiar tags for common checks:

```go
type Account struct {
    Handle   string `json:"handle" velo:"alphanum,min=3,max=32"`
    Country  string `json:"country" velo:"len=2,uppercase"`
    Plan     string `json:"plan" velo:"ne=retired"`
    Route    string `json:"route" velo:"startswith=/api/,excludes=.."`
    MinSeats int    `json:"min_seats" velo:"gte=1"`
    MaxSeats int    `json:"max_seats" velo:"lte=1000,gtefield=MinSeats"`
}
```

`len` compares string code-point counts, slice lengths, or exact numeric values. `eq` and `ne` compare string content, scalar values, or slice lengths. String matching is case-sensitive. Unicode character rules do not normalize text. For example, a composed `é` passes `alphaunicode`; `e` followed by a combining accent does not.

The [struct rule reference](rules.md) defines the supported types and empty-value behavior. See the [runnable rule catalog](../examples/rules) and the [upstream matrix](benchmarks/upstream-matrix.md). For checks of your own, use [method rules](rules.md#method-rules), [function rules](rules.md#function-rules), [type rules](rules.md#type-rules), or [struct-level rules](rules.md#struct-level-rules). Velo has no rule registration.

## First application: JSON bytes

This is a complete `main.go`. It needs no generated file:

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
      "properties": {"age": {"type": "integer", "minimum": 18}},
      "required": ["age"],
      "additionalProperties": false
    }`))
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(schema.ValidateJSON([]byte(`{"age":17}`)))
    fmt.Println(schema.CheckJSON([]byte(`{"age":18.0}`)))
}
```

Output:

```text
/age: minimum
true
```

Compile during startup or when a schema changes. A compile error means that the schema is invalid or uses a keyword that Velo does not know. See the [keyword list](json-schema.md#keywords). Do not discard that error. Reuse the compiled schema for requests. The [JSON Schema example](../examples/jsonschema) embeds its schema from a separate JSON file.

## Choose the result you need

| Result | Native struct | JSON bytes |
|---|---|---|
| Boolean | `request.Check()` | `schema.CheckJSON(body)` |
| First issue as an error | `request.Validate()` | `schema.ValidateJSON(body)` |
| All issues | `request.ValidateAll()` | `schema.ValidateAllJSON(body)` |
| Up to eight issues in a reusable slice | `request.AppendIssues(dst, 8)` | `schema.AppendIssues(dst, body, 8)` |

For typed error handling, use the issue fields. Do not parse the error text:

```go
if err := schema.ValidateJSON(body); err != nil {
    if issue, ok := errors.AsType[velo.Issue](err); ok {
        fmt.Printf("path=%q rule=%q\n", issue.Path, issue.Rule)
    }
}
```

This snippet uses the standard `errors` and `fmt` packages. `Issue` is a value type. Use `velo.Issue`, not `*velo.Issue`, with `errors.AsType`.

An issue can be encoded directly as JSON:

```json
{"path":"/users/1/age","rule":"minimum"}
```

Paths are JSON Pointers. The empty path means the root. Array indexes start at zero. Property names escape `~` as `~0` and `/` as `~1`. Issues contain no rejected values. Native rule names follow tags, such as `min`; schema rule names follow keywords, such as `minimum`.

## Collect and reuse issues

For sequential calls, reuse a caller-owned slice:

```go
issues := make([]velo.Issue, 0, 8)
issues = schema.AppendIssues(issues[:0], body, 8)
for _, issue := range issues {
    fmt.Println(issue.Path, issue.Rule)
}
```

The limit counts only new issues. Existing destination entries remain in place. Zero means unlimited. A negative limit returns the destination unchanged. A result with exactly eight issues can have further failures; the API does not return a total failure count.

Reusing the slice can overwrite entries from an earlier call. Copy the slice if you need to keep that earlier result. Share a compiled `Schema` across goroutines. Each concurrent call must own its issue buffer. Input data can be shared if no caller mutates it while Velo reads it.

## Validate an HTTP request

Run the [HTTP example](../examples/http):

```sh
go run ./examples/http
```

In another terminal:

```sh
curl -i http://127.0.0.1:8080/signup \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","age":17}'
```

The response has status `422` and this JSON body:

```json
[{"path":"/age","rule":"minimum"}]
```

The handler compiles once, limits bodies to 64 KiB, and returns at most eight issues. Valid bodies get `204`. Malformed JSON, duplicate names, and invalid UTF-8 get `400`. Oversized bodies get `413`. These HTTP status choices belong to the example; Velo returns issues and does not set HTTP policy. The example validates requests only. It does not create or save accounts.

## Choose presence semantics explicitly

| Case | Generated rules | JSON Schema rules |
|---|---|---|
| `required` | Requires a nonzero Go value. | Requires the property to exist. |
| Present `false`, `0`, or `""` | Fails scalar `required`; passes pointer `required` when non-nil. | Satisfies schema `required`; other rules can still fail. |
| JSON `null` | Decoding may produce a zero value. | Is a distinct type, checked by `type`. |
| Unknown JSON properties | Call generated `DecodeJSON`, or set `json.RejectUnknownMembers(true)` with the standard decoder. | Use `additionalProperties: false`. |
| Numeric comparisons | Use the Go field type. | Use exact decimal semantics, including mathematical integers. |

The native API checks already-decoded structs. The schema API checks syntax and values together. Choose the schema API when property presence or exact JSON numbers are part of the input contract. Neither API performs coercion or inserts defaults.

## Keep generated code current

Commit generated files with their models. This CI command checks every package and fails if generated output is missing, stale, or obsolete:

```sh
go run github.com/happytoolin/velo/cmd/velogen -check ./...
go test ./...
```
