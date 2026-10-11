# Using Velo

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

`DecodeJSON` reads strict JSON into the model. It rejects unknown members, duplicate names, and invalid UTF-8. It replaces the model on success and leaves it unchanged on error. Call a validation method after it. For small, flat models, it can avoid the standard decoder's struct field lookup. It may use more memory because one decoded string can keep a copy of the whole small input alive. See the [measured cost](native-generated-json-decode-2026-09-26.md).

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

You can also run the generator directly. No directives are needed for this command:

```sh
go run github.com/happytoolin/velo/cmd/velogen ./...
```

This scans packages below the current directory and writes `velo.gen.go` in each package that has tagged structs. For only the current package, omit `./...`. For selected packages, pass paths such as `./internal/account ./internal/config`. Package patterns follow `go list`. Generation is limited to the main module or modules in the active workspace; it does not write into dependencies.

For example, these files can stay separate:

```text
internal/account/
  signup.go       # Signup has velo tags and an Address field.
  address.go      # Address has its own tags.
  handler.go      # Untagged handler types are not selected.
  velo.gen.go     # Generated methods for Signup and Address.
internal/config/
  config.go       # Config has velo tags.
  velo.gen.go     # Generated methods for Config.
```

Every package-level struct with a `velo` field tag is selected, including `velo:""` or `velo:"-"`. Use an empty tag on a nested field to select a wrapper that has no rules of its own. Untagged nested structs are still validated when reached from a selected model. Unrelated untagged structs can use private fields, maps, and other types outside Velo's model subset.

Only active, non-test source files are scanned. Build selection uses `GOFLAGS`, `GOOS`, and `GOARCH`. The generated file reflects that build configuration; regenerate if it changes. Existing methods in another source file are detected as conflicts. Unsupported rules still fail generation. Imported ordinary structs are supported in package mode. Their tags are expanded into the caller's checks; they need no generated methods. Build selection also applies to imported sources. Regenerate callers after imported models change. Aliases, generics, and dot-imported models remain unsupported. Single-file `-input` mode cannot resolve imports.

The generator validates all selected packages and output ownership before it writes any files. Unchanged output is left in place. If all tagged models are removed from a package, the generator removes its old output. `-check` reports that obsolete file as stale and does not remove it. Handwritten files are never replaced or removed.

Optional flags:

| Flag | Use |
|---|---|
| `-check` | Fail if output is missing, stale, or obsolete; write nothing. |
| `-type Signup,Payload` | Select named roots explicitly instead of discovering tagged structs. Each name must exist in each selected package. |
| `-output validation.gen.go` | Change the output filename in each package. |
| `-input models.go` | Use the original single-file mode; cannot be combined with package patterns. |
| `-runtime import/path` | Override the Velo runtime import for a fork. |

Put flags before package patterns. Keep one Velo output file per package. When switching from several legacy outputs, remove the old generated files before generating the combined file.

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

The [README rule table](../README.md#rules-in-this-version) defines the supported types and empty-value behavior. See the [runnable rule catalog](../examples/rules) and the [go-playground comparison](validator-comparison.md). Existing email, URL, and UUID policies have not changed. Custom callbacks and rule registration remain unsupported.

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

Compile during startup or when a schema changes. A compile error means the schema is invalid or outside the [supported subset](../README.md#supported-subset). Do not discard that error. Reuse the compiled schema for requests. The [JSON Schema example](../examples/jsonschema) embeds its schema from a separate JSON file.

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

The [CI workflow](../.github/workflows/ci.yml) runs tests, race tests, vet, and module-file checks in the root and all three benchmark modules. It also checks generated output in the root and the approaches module. A separate job runs bounded fuzz tests, including parity between the validation approaches. Timing is run separately.

For this repository, run `go generate ./...` and `go test ./...`. The request model tests also compare generated output with the generator. Runnable example output is checked by Go example tests. HTTP tests cover valid requests, schema issues, malformed JSON, duplicate keys, and the body limit.

## Update from the early local module

If you used the earlier `module velo` checkout, change imports from `velo` to `github.com/happytoolin/velo`. Update generator directives to `github.com/happytoolin/velo/cmd/velogen`. Remove the old local `require velo` and `replace velo` entries from your `go.mod`, if present. Install the module from GitHub, regenerate, and run `go mod tidy` after generated imports exist. Method signatures and validation rules are unchanged.
