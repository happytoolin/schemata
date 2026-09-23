# Velo

Fast validation for Go structs and JSON documents. Generate checks from struct tags, or compile a limited JSON Schema subset once. Validation uses safe Go and the standard library. There is no global validator registry or experimental compiler flag. Go 1.27.1 or later is required.

## Start here

The repository is currently private. Use Git credentials with repository access. Install Velo in your Go module with its path in `GOPRIVATE`:

```sh
GOPRIVATE=github.com/happytoolin/velo go get github.com/happytoolin/velo@latest
```

If you already use `GOPRIVATE`, add Velo to that comma-separated list. Set it in CI as well. See the [installation guide](docs/usage.md#install). Import Velo with `import "github.com/happytoolin/velo"`. The package name is `velo`. Keep the resolved version in your `go.mod` and `go.sum`.

| Your input | Use | Prepare once |
|---|---|---|
| Application structs | Generated `Check`, `Validate`, `AppendIssues` methods | Run `go generate` after changing models or tags. |
| JSON request bytes or runtime schemas | `Schema.CheckJSON`, `ValidateJSON`, `AppendIssues` | Call `velo.Compile` at startup. |

Use `Validate` or `ValidateJSON` when you need the first error. Use `Check` or `CheckJSON` when you need only a boolean. Use `AppendIssues` for a form or API response with several errors. One mode is enough for each validation call.

**[Usage guide](docs/usage.md)** · **[Runnable examples](examples/README.md)** · [Native rules](#rules-in-this-version) · [Schema subset](#supported-subset) · [Benchmarks](docs/json-schema-baseline.md)

The examples run from a clone of this repository:

```sh
go run ./examples/native
go run ./examples/jsonschema
go run ./examples/http
```

The HTTP example serves `POST /signup` on `127.0.0.1:8080`. It compiles the schema at startup, limits request size, and returns structured issues. The other two commands print results and exit.

## Generate checks for structs

Put models and their nested types in one Go file:

```go
package account

//go:generate go run github.com/happytoolin/velo/cmd/velogen -input models.go -type Signup -output velo.gen.go

type Signup struct {
    Name  string `json:"name" velo:"required,min=3,max=32,ascii_alnum"`
    Age   int    `json:"age" velo:"min=18,max=130"`
    Email string `json:"email" velo:"email"`
}
```

Generate once, outside the request path. Use the generated methods:

```go
ok := request.Check()                         // Boolean; stops at the first failure.
err := request.Validate()                     // First velo.Issue, or nil.
issues := request.AppendIssues(dst[:0], 16)   // At most 16 new issues.
```

An issue contains `Path` and `Rule`. Paths are JSON Pointers, for example `/users/1/address/country`. Field paths use the `json` name, or the Go field name if no JSON name is given. Rejected values are not copied into errors. `Error()` formats text only when requested.

`AppendIssues` preserves existing entries in `dst`. Its limit counts only newly appended entries. Zero means unlimited. A negative limit appends nothing. Rules run in field declaration order and then tag order. All failed rules can produce issues, so one field can have more than one issue. Nil roots fail with `required` at the empty path. Validation reads caller data; callers must not mutate that data concurrently.

The generator uses the Velo version in your module. Its default runtime import is `github.com/happytoolin/velo`; `-runtime` can override it for a fork. Commit generated files so normal builds do not need to run the generator. Use `-check` in CI to detect stale output. In this repository:

```sh
go generate ./...
go test ./...
go run ./cmd/velogen -input examples/requests/models.go \
  -type Signup,Payload,Config -output examples/requests/velo.gen.go -check
```

## Rules in this version

| Rule | Meaning |
|---|---|
| `required` | Nonzero value: nonempty string/slice, non-nil struct pointer, nonzero number, or true boolean. |
| `min=N`, `max=N` | Inclusive number bounds, slice length, or valid UTF-8 code-point length. |
| `oneof=a\|b\|c` | Exact string alternatives. |
| `eqfield=Name` | Equal to a sibling field with the same supported scalar type. |
| `gtefield=Name`, `gtfield=Name` | Compare sibling numbers of the same type. |
| `finite` | Reject NaN and infinities in float64. |
| `unique` | Unique slice elements; strings, int, int64, or bool. Does not sort or mutate input. |
| `dive` | Apply the following rules to each slice element; nested structs use their own tags. |
| `ascii_alnum`, `hex`, `slug` | Explicit ASCII character rules. |
| `uuid4`, `date`, `datetime` | Canonical UUIDv4, Gregorian YYYY-MM-DD, or Go RFC3339 parser behavior. |
| `email`, `http_url`, `ipv4`, `ipv6` | The documented parser policies in [checks.go](checks.go). |
| `-` | Explicitly skip the field, including nested checks. |

Example: `velo:"min=1,max=8,unique,dive,oneof=go|api|simd"` checks the slice before its items. Nested value structs are always visited. Nested struct pointers are visited when non-nil; add `required` to require the pointer. Slices of structs require `dive`.

The generator supports string, int, int64, float64, bool, slices, and nested ordinary structs declared in the same input file. Pointers are supported for nested structs. Unsupported field types, rules, invalid bounds, and recursive models stop generation. It does not inspect other files or resolve imported model types. Embedded fields, aliases, generics, maps, fixed arrays, custom callbacks, regex tags, JSON inline/unknown or quoted-name tags, and cross-file models are not supported yet. Bounds are literals; tag arguments cannot contain a comma or `|` within an enum alternative. Generated methods must not already exist.

`ASCIIAlnum` accepts empty input, so combine it with `required` or `min` if needed. `Hex` is nonempty and permits odd lengths and either letter case. `Slug` allows lowercase letters/digits and single internal hyphens, with no implicit length bound. Unicode length counts code points, not displayed characters. `Email` accepts some international addresses and local domains. URL checks do not perform network calls. These policies are explicit; they are not claims of full JSON Schema format support.

## JSON Schema

Compile once. Share the result across concurrent requests:

```go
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
    return err
}
ok := schema.CheckJSON(body)
err = schema.ValidateJSON(body)
issues := schema.AppendIssues(dst[:0], body, 16)
```

The public API adds one type, `Schema`, and one constructor, `Compile([]byte) (*Schema, error)`. Each validation call owns its parser state. The schema is immutable. Compile does not retain the caller's schema buffer. Validation does not retain the body. Do not mutate either input buffer during its call. A nil or zero `Schema` returns a root `schema` issue.

### Supported subset

Rules follow JSON Schema 2020-12 for the features below. This is not a complete dialect implementation.

| Keyword | Supported behavior |
|---|---|
| Boolean schemas | `true` accepts any strict JSON value. `false` rejects every value. |
| `type` | `object`, `array`, `string`, `number`, `integer`, `boolean`, `null`; or a nonempty array of distinct type names. |
| `properties` | Named child schemas. Names compare after JSON decoding, with case preserved. |
| `required` | Unique property names. Tests presence, including properties with null, false, zero, or empty values. |
| `additionalProperties` | Boolean only. `false` closes the object to names declared in `properties`. Defaults to `true`. |
| `items` | One schema for every array element. Boolean schemas are allowed. |
| `minimum`, `maximum` | Inclusive exact numeric bounds. |
| `exclusiveMinimum`, `exclusiveMaximum` | Exclusive exact numeric bounds. Values must be numbers. |
| `minLength`, `maxLength` | Unicode code-point counts after decoding escapes. Reuses `RuneLength`. |
| `minItems`, `maxItems` | Array lengths. |
| `minProperties`, `maxProperties` | Object member counts. |
| `enum` | Scalar alternatives: string, number, boolean, or null. Exact numeric equality. An empty enum rejects everything. |

Length and count bounds must be nonnegative mathematical integers. Decimal spellings such as `2.0` are allowed. Keywords apply only to their matching instance type. For example, `minimum` alone does not reject a string; add `type` to require a number. There is no coercion, default insertion, string normalization, or implicit nonempty constraint. Contradictory bounds compile and reject values of the affected type.

The compiler accepts these annotations: `$comment`, `title`, `description`, `default`, `examples`, `deprecated`, `readOnly`, and `writeOnly`. They do not change acceptance. `$schema`, when present, must be `https://json-schema.org/draft/2020-12/schema`.

**Every other keyword causes a compile error**, including unknown extension names and misspelled keywords. This includes `$ref`, `$defs`, `$id`, composition and conditional rules, regex, `format`, `multipleOf`, `uniqueItems`, tuple arrays, and unevaluated-member rules. Schema-valued `additionalProperties` and object/array enum alternatives also cause compile errors. Unsupported assertions are rejected even below `items` or an optional property. The native format predicates have different contracts and are not substituted for JSON Schema formats.

### Exact numbers and strict input

The standard `encoding/json/jsontext` parser checks syntax, duplicate decoded member names, UTF-8, and Unicode escapes. The entire body must contain exactly one JSON value. Unknown property values and the tail after a schema failure still receive strict syntax checks. Unpaired surrogate escapes are rejected.

Numbers never pass through `float64`. Velo compares normalized decimal digits and exponents. `18`, `18.0`, and `1.8e1` are the same integer. `9007199254740993` stays distinct from `9007199254740992`. Large exponents use `math/big.Int` for the exponent alone; Velo does not allocate a power of ten. Negative zero equals zero. Number precision and exponent magnitude have no fixed numeric limit.

The parser allows at most 10,000 nested containers. Compilation allows 256 nested subschemas below the root. There is no byte-size limit in this API. Callers must bound request and schema sizes at their input boundary. Memory and CPU use still grow with input size; an issue limit is not an input-work limit.

### Issues and order

`ValidateJSON` returns a `velo.Issue` or nil. `AppendIssues` preserves existing entries. Its limit counts only new issues; zero means unlimited and a negative value returns the destination unchanged without reading the body. All modes have the same acceptance and first-error order.

Paths are JSON Pointers. Rules use the schema keyword, such as `type`, `minimum`, or `required`. A boolean false schema uses `false`. Syntax errors produce one `json` issue at the parser's path and replace this call's schema issues. Existing caller entries remain. Issues contain no rejected values and remain valid after later calls.

The traversal order is fixed:

1. Check a boolean schema or `type`. A type failure stops rules at that value.
2. Check `enum`, then scalar bounds in keyword name order.
3. Visit object members in input order, or array items in index order. An undeclared member of a closed object reports `additionalProperties` at the member path.
4. Report missing properties in `required` array order, at the missing member path.
5. Check container bounds in keyword name order.

All failed applicable bounds can produce issues. Reordering object members can change which issue comes first. Reordering schema keyword members cannot. Once an issue limit is reached, further schema diagnostics stop, but syntax checking continues.

See the [runnable API example](schema_test.go), [request corpus](testdata/schema-requests.json), and [measurements](docs/json-schema-baseline.md). The compiler has no Specout-specific behavior; Specout is one possible consumer.

## Typed JSON boundary

To decode into application structs, use Go's strict parser and then the generated methods:

```go
var request *Signup
if err := json.Unmarshal(body, &request, json.RejectUnknownMembers(true)); err != nil {
    return err // Import json from encoding/json/v2.
}
return request.Validate()
```

The fresh pointer preserves a root `null` as nil, which the validator rejects. Unknown fields are rejected by the explicit option; duplicate names and invalid UTF-8 are rejected by the default parser settings. Native `required` checks a nonzero value, not JSON property presence. Decoding can map a missing or null scalar to zero. Choose the schema API when those states must differ; this version does not offer scalar-pointer rules. Integer decoding follows Go's decoder, not JSON Schema's mathematical integer semantics.

## Examples and evidence

[examples/README.md](examples/README.md) lists each runnable example, its output, and HTTP requests to try. The [usage guide](docs/usage.md) covers setup, generation, typed errors, buffer reuse, concurrency, and CI checks.

[examples/requests](examples/requests) includes signup, nested API payload, and configuration models. Their tests cover error order, error limits, nested paths, cross-field checks, malformed JSON, nil values, and concurrent reads. Benchmarks cover valid, invalid, and 25% invalid mixed inputs. They separate already-decoded validation from complete decode-and-validate calls.

```sh
go test -race ./...
go vet ./...
go test -run '^$' -fuzz '^FuzzPredicates$' -fuzztime=10s .
go test -run '^$' -fuzz '^FuzzSignupParity$' -fuzztime=10s ./examples/requests
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRequests' \
  -benchmem -benchtime=200ms -count=5 -cpu=1 ./examples/requests
```

The earlier [research report](docs/research/validator-study.html), its data, and the complete lab source archive are preserved in `docs/research`. Those numbers describe the lab, not this implementation. New measurements are recorded separately in [docs/baseline.md](docs/baseline.md).

## Next milestone

1. Test both APIs with actual consumer models and review the rule contracts.
2. Add schema features only with complete semantics and tests; local references are a possible next step.
3. Compare complete requests and equivalent diagnostics with general schema libraries. The current schema benchmark compares streaming with a test-only tree reference.
4. Add generated byte checks or SIMD only where complete-request measurements justify them. The new schema path uses portable safe Go. Existing native character predicates retain their measured SWAR checks.

No production-readiness, full dialect support, or general speed multiplier is claimed.
