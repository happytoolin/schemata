# Velo

Fast validation for Go structs and JSON documents, with a small API and no runtime dependencies.

- Generate native struct checks from tags.
- Compile a limited JSON Schema subset once and share it across requests.
- Choose a boolean, the first error, or a bounded list of issues.
- Validate JSON with exact numbers and strict syntax checks.

Velo uses safe Go and the standard library. It requires Go 1.27.1 or later. No experimental compiler flag is needed.

**[Usage guide](docs/usage.md)** · **[Runnable examples](examples/README.md)** · **[Performance](#performance)** · [Native rules](#rules-in-this-version) · [Schema subset](#supported-subset)

[Interactive benchmark comparison](docs/validation-comparison.html) · [Generation and runtime approach study](docs/validation-approaches.md)

## Performance

**Integer `Check` follow-up:** Combining generated integer conditions reduced
median time by **31.0% for valid input**, **29.9% for mixed input**, and **7.4%
for invalid input** in an eight-field fixture. Valid checks fell from 3.430 to
2.365 ns/op, with zero allocations. This is validation alone; diagnostic and
JSON request measurements did not establish a gain. See the
[before/after results, controls, and limits](docs/integer-check-optimization.md).

**1.79–2.77× faster than go-playground/validator v10.30.5** across nine shared-rule cases, including strict JSON decoding and all-issue collection. The cases cover text, bounds, and nested string rules with valid, invalid, and 25%-invalid mixed input. Both return the same ordered `Path` and `Rule` list. Both use a warmed validator and reuse the output buffer.

| Valid request: decode + all issues | Velo ns/op | go-playground ns/op | Speed ratio | Allocations: Velo / go-playground |
|---|---:|---:|---:|---:|
| Text, 12 fields | 800.6 | 2,091.0 | 2.61× | 1 / 13 |
| Bounds, 13 fields | 701.4 | 1,687.0 | 2.41× | 1 / 22 |
| Batch, 3 nested entries | 1,788.0 | 3,206.0 | 1.79× | 4 / 40 |

Measured on **Apple M4, Go 1.27.1, darwin/arm64**, on 24 September 2026: five rounds, 200 ms per case, one Go execution thread. These are small synthetic workloads. The ratio includes predicate and error representation costs; it does not isolate reflection alone. Go-playground supports a wider feature set. See [all valid, invalid, and mixed results, raw-error costs, contract differences, and reproduction steps](docs/validator-comparison.md).

**Consumer follow-up:** Checkout and partial-update requests were **2.00–2.97× faster than go-playground**. Across five schema workloads with valid, invalid, and mixed input, Velo was **2.88–3.72× faster than Tekuri v6.0.3** and **2.35–6.10× faster than GoJSONSchema v1.2.0**. These measurements include strict parsing and equivalent complete diagnostics. Measured on Apple M4 with Go 1.27.1, using five 200 ms samples per case. See the [fixtures, contracts, complete results, and limits](docs/consumer-validation.md).

### Existing native and JSON Schema baselines

**45.4 ns/op and zero allocations** for `Check` on an already-decoded valid configuration. **0.79–1.08 µs/op** for valid native JSON requests, including strict decoding and validation, across the three example workloads.

The JSON Schema path was **1.19–1.66× faster than the test-only ordered-tree reference** across 27 cases: three workloads, valid/invalid/mixed input, and all three result modes. Both implementations use the same strict parser, rules, exact numbers, and issue order. This measures the benefit of validation during parsing for these implementations. It is not a comparison with another library.

Measured on **Apple M4, Go 1.27.1, darwin/arm64**, on 23 September 2026. Values below are medians of five rounds, with 200 ms per case and `GOMAXPROCS=1`. Mixed input contains 25% invalid documents. Correctness and fuzz runs finished before timing. The workstation was not CPU-pinned; load can affect timing.

| API / workload | Valid ns/op | Invalid ns/op | Mixed ns/op | Valid B/op | Valid allocs/op |
|---|---:|---:|---:|---:|---:|
| Native: Signup | 787.2 | 786.5 | 776.7 | 264 | 10 |
| Native: NestedPayload | 1,083.0 | 957.9 | 1,056.0 | 376 | 7 |
| Native: Config | 922.7 | 922.0 | 906.3 | 232 | 8 |
| JSON Schema: SignupSubset | 845.1 | 750.6 | 805.2 | 772 | 19 |
| JSON Schema: NestedPayloadSubset | 2,843.0 | 2,299.0 | 2,713.0 | 2,208 | 46 |
| JSON Schema: ConfigSubset | 1,748.0 | 1,560.0 | 1,736.0 | 1,428 | 35 |

Every table row includes strict JSON parsing and first-error validation. Native rows decode into a fresh Go value and call `Validate`. Schema rows call `ValidateJSON`; compilation is outside the request loop. The two APIs use different rule sets, so their times are not a direct speed comparison. These warm-buffer measurements exclude network and disk I/O.

Deferring issue paths and storage until a failure reduced valid `ValidateJSON` median time by **20.8–24.5%** from the first schema implementation. Allocations fell from **26 to 19** for signup, **70 to 46** for nested payloads, and **49 to 35** for configuration. Schema compilation took **11.0–22.4 µs** for these examples.

Native follow-up medians changed by -10.6% to +9.5% across 36 cases, with overlapping sample ranges and unchanged allocation counts. Those runs do not establish a native gain or regression. The schema API still allocates per call. These results do not measure HTTP latency, parallel throughput, or other CPU architectures.

See the [benchmark method and comparisons](docs/json-schema-baseline.md), [raw schema samples](docs/bench-json-schema.txt), [native follow-up samples](docs/bench-native-followup.txt), and [original native baseline](docs/baseline.md). To repeat schema timing after correctness checks finish:

```sh
sh scripts/bench-schema.sh /tmp/velo-schema-bench.txt
python3 scripts/bench-summary.py /tmp/velo-schema-bench.txt
```

## Start here

The repository is currently private. Use Git credentials with repository access. Install Velo in your Go module with its path in `GOPRIVATE`:

```sh
export GOPRIVATE=github.com/happytoolin/velo
go get github.com/happytoolin/velo@latest
```

If you already use `GOPRIVATE`, add Velo to that comma-separated list. Set it in CI as well. See the [installation guide](docs/usage.md#install). Import Velo with `import "github.com/happytoolin/velo"`. The package name is `velo`. Keep the resolved version in your `go.mod` and `go.sum`.

| Your input | Use | Prepare once |
|---|---|---|
| Application structs | Generated `Check`, `Validate`, `AppendIssues` methods | Run `go generate` after changing models or tags. |
| JSON request bytes or runtime schemas | `Schema.CheckJSON`, `ValidateJSON`, `AppendIssues` | Call `velo.Compile` at startup. |

| Result | Native struct | JSON bytes |
|---|---|---|
| Boolean | `request.Check()` | `schema.CheckJSON(body)` |
| First issue as an error | `request.Validate()` | `schema.ValidateJSON(body)` |
| Several issues | `request.AppendIssues(dst, 8)` | `schema.AppendIssues(dst, body, 8)` |

Use one result mode per call. `Validate` and `ValidateJSON` return nil on success. An empty issue list means success when you pass an empty destination and a positive limit.

## Generate checks for structs

Add tags to a struct in your module. The filename is your choice. For example, `models.go`:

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

Generate the methods, then run the application:

```sh
go generate ./...
go run .
```

Output:

```text
/age: min
```

An issue contains `Path` and `Rule`. Paths are JSON Pointers, for example `/users/1/address/country`. Field paths use the `json` name, or the Go field name if no JSON name is given. Rejected values are not copied into errors. `Error()` formats text only when requested.

`AppendIssues` preserves existing entries in `dst`. Its limit counts only newly appended entries. Zero means unlimited. A negative limit appends nothing. Rules run in field declaration order and then tag order. All failed rules can produce issues, so one field can have more than one issue. Nil roots fail with `required` at the empty path. Validation reads caller data; callers must not mutate that data concurrently.

### Generate across files and packages

The short directive above scans the current package. Put it in one file per package. Models and nested structs can live in different files in that package.

To scan an entire package tree without any directives, run this from your module root:

```sh
go run github.com/happytoolin/velo/cmd/velogen ./...
```

Velo finds package-level structs with `velo` tags and writes one `velo.gen.go` per matching package. There is no file list or type list to maintain. Untagged structs are checked only when reached through a selected model. A `velo:""` field tag can select an otherwise untagged wrapper. Packages without selected models need no output.

Discovery follows Go's active build configuration, including `GOFLAGS` build tags, `GOOS`, and `GOARCH`. Test files are excluded. Regenerate when the model files or build configuration change. The generator checks all selected packages before writing, preserves handwritten files, and removes its obsolete output when a package no longer has selected models.

The generator uses the Velo version in your module. Its default runtime import is `github.com/happytoolin/velo`; `-runtime` can override it for a fork. Commit generated files so normal builds do not need to run the generator. Use `-check` in CI to detect stale output. In this repository:

```sh
go generate ./...
go test ./...
go run ./cmd/velogen -check ./...
```

`-type Signup,Payload` remains available for explicit selection within a package. `-input models.go` retains the original single-file mode. Neither flag is needed for discovery. See the [generation guide](docs/usage.md#generate-across-a-package-tree).

## JSON Schema

For a JSON-only application, use this complete `main.go`. No generation step is needed:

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

Run `go run .`. Output:

```text
/age: minimum
true
```

`18.0` is a mathematical integer. Missing properties, wrong types, and extra properties fail the schema above. Malformed JSON, duplicate keys, and invalid UTF-8 also fail validation.

Compile during startup or when the schema changes. Handle compile errors: unsupported assertions are rejected. Reuse the result across requests. The public API adds one type, `Schema`, and one constructor, `Compile([]byte) (*Schema, error)`. Each validation call owns its parser state. The schema is immutable. Compile does not retain the caller's schema buffer. Validation does not retain the body. Do not mutate either input buffer during its call. A nil or zero `Schema` returns a root `schema` issue.

## Work with issues

Use `AppendIssues` to build a form or API response. With the schema above:

```go
body := []byte(`{"name":"Al","age":17}`)
issues := schema.AppendIssues(nil, body, 8)
for _, issue := range issues {
    fmt.Printf("%s: %s\n", issue.Path, issue.Rule)
}
```

Output:

```text
/name: minLength
/age: minimum
```

Both APIs use `velo.Issue`, with `Path` and `Rule` fields. Read those fields instead of parsing the error text. A slice of issues can be encoded directly as JSON:

```json
[{"path":"/name","rule":"minLength"},{"path":"/age","rule":"minimum"}]
```

Use `schema.AppendIssues(issues[:0], nextBody, 8)` to reuse a slice for sequential calls. Each concurrent call must own its destination slice. The limit counts new issues, not the total slice length. A full result can have more failures than the limit. See the [usage guide](docs/usage.md#collect-and-reuse-issues) for buffer ownership and [typed error handling](docs/usage.md#choose-the-result-you-need).

## Try the examples

Run these commands from a clone of this repository:

| Example | Command | Shows |
|---|---|---|
| [Native structs](examples/native/main.go) | `go run ./examples/native` | Generated methods, cross-field rules, and typed errors. |
| [JSON Schema](examples/jsonschema/main.go) | `go run ./examples/jsonschema` | An embedded schema, exact numbers, arrays, and strict JSON. |
| [HTTP handler](examples/http/main.go) | `go run ./examples/http` | Startup compilation, request limits, and JSON error responses. |

The first two commands print results and exit. The HTTP example serves `POST /signup` on `127.0.0.1:8080`. In another terminal:

```sh
curl -i http://127.0.0.1:8080/signup \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","age":17}'
```

Response: status `422`, with this body:

```json
[{"path":"/age","rule":"minimum"}]
```

The handler limits bodies to 64 KiB and returns at most eight issues. Valid requests get `204`. Malformed JSON gets `400`. Oversized bodies get `413`. These HTTP choices belong to the example. Velo returns issues and does not set HTTP policy. The example validates input; it does not save accounts.

## Rules in this version

| Rule | Meaning |
|---|---|
| `required` | Nonzero value: nonempty string/slice, non-nil scalar or struct pointer, nonzero number, or true boolean. |
| `min=N`, `max=N` | Inclusive number bounds, slice length, or valid UTF-8 code-point length. |
| `len=N` | Exact number value, slice length, or valid UTF-8 code-point length. |
| `gt=N`, `gte=N`, `lt=N`, `lte=N` | Number bounds or string/slice length comparisons. |
| `eq=value`, `ne=value` | Exact string, boolean, or number comparison; compares length on slices. |
| `oneof=a\|b\|c` | Exact string alternatives. |
| `eqfield=Name`, `nefield=Name` | Compare equality with a sibling field of the same supported scalar type. |
| `gtfield=Name`, `gtefield=Name`, `ltfield=Name`, `ltefield=Name` | Compare sibling numbers of the same type. |
| `finite` | Reject NaN and infinities in float64. |
| `unique` | Unique slice elements; strings, int, int64, or bool. Does not sort or mutate input. |
| `dive` | Apply the following rules to each slice element; nested structs use their own tags. |
| `ascii_alnum`, `hex`, `slug` | Existing ASCII character rules; see the contracts below. |
| `alpha`, `alphanum` | Nonempty ASCII letters, or letters and digits. |
| `alphaunicode`, `alphanumunicode` | Nonempty Unicode letters, or letters and numbers. Combining marks fail. |
| `ascii`, `printascii` | ASCII bytes 0–127, or printable bytes 32–126. Empty input passes. |
| `number`, `numeric` | String syntax: ASCII digits, or an optional sign and optional decimal fraction. |
| `boolean` | String spellings accepted by `strconv.ParseBool`. |
| `lowercase`, `uppercase` | Nonempty strings unchanged by Go's corresponding case conversion. Uncased characters pass. |
| `contains=text`, `excludes=text` | Require or forbid a literal substring. |
| `containsany=chars`, `excludesall=chars` | Require at least one, or forbid all, of the given Unicode characters. |
| `startswith=text`, `endswith=text` | Require a literal prefix or suffix. |
| `startsnotwith=text`, `endsnotwith=text` | Forbid a literal prefix or suffix. |
| `uuid4`, `date`, `datetime` | Canonical UUIDv4, Gregorian YYYY-MM-DD, or Go RFC3339 parser behavior. |
| `email`, `http_url`, `ipv4`, `ipv6` | The documented parser policies in [checks.go](checks.go). |
| `-` | Explicitly skip the field, including nested checks. |

Scalar pointers skip value rules when nil. `required` tests pointer presence, so pointers to `0`, `false`, or `""` satisfy it. Other rules check the pointed value. For example, `*int` with `velo:"required,min=0,max=130"` requires a value and accepts zero. Sibling comparisons use values, with matching underlying scalar types. A nil left pointer skips the comparison; a non-nil left value fails when its sibling pointer is nil. Slice elements can be scalar pointers when `dive` is set. Pointers to pointers remain unsupported.

Example: `velo:"min=1,max=8,unique,dive,oneof=go|api|simd"` checks the slice before its items. Nested value structs are always visited. Nested struct pointers are visited when non-nil; add `required` to require the pointer. Slices of structs require `dive`.

The generator supports string, int, int64, float64, bool, slices, and nested ordinary structs. Pointers are supported for these scalars and structs. Unsupported field types, rules, invalid bounds, and recursive models stop generation. Package discovery can read nested model types from imported packages, including explicit import aliases. It expands their field rules into the caller's generated code. Imported models need no generated methods. It does not write into dependencies. Regenerate callers when imported models or tags change. Single-file `-input` mode cannot resolve imported models. Embedded fields, aliases, generics, maps, fixed arrays, custom callbacks, regex tags, and JSON inline/unknown or quoted-name tags are not supported yet. Bounds are literals; tag arguments cannot contain a comma or `|` within an enum alternative. Generated methods must not already exist.

The [rule examples](examples/rules) exercise the 29 added rules. Character, case, numeric-text, boolean-text, and substring rules apply to strings only. `numeric` accepts `-12.50` but rejects `.5`, `1.`, exponents, NaN, and infinity. Unicode number checks include all category N characters, not just decimal digits. String length rules reject invalid UTF-8. Length arguments must be nonnegative integers. String arguments must be nonempty literal tag text; there is no `0x2C` or `0x7C` parameter unescaping.

These names ease migration from go-playground/validator; they do not promise full compatibility. In particular, native `required` requires a nonempty slice, string length rules reject invalid UTF-8, and `AppendIssues` reports every failed rule on a field. See the [comparison and contract differences](docs/validator-comparison.md).

`ASCIIAlnum` accepts empty input, so combine it with `required` or `min` if needed. `Hex` is nonempty and permits odd lengths and either letter case. `Slug` allows lowercase letters/digits and single internal hyphens, with no implicit length bound. Unicode length counts code points, not displayed characters. `Email` accepts some international addresses and local domains. URL checks do not perform network calls. These policies are explicit; they are not claims of full JSON Schema format support.

## JSON Schema rules

### Supported subset

Rules follow JSON Schema 2020-12 for the features below. This is not a complete dialect implementation.

| Keyword | Supported behavior |
|---|---|
| `$defs` | Named schemas for reuse. Every definition is checked at compile time, including unused definitions. |
| `$ref` | Local JSON Pointer fragments such as `#/$defs/address`, including percent escapes. References can target the root, `$defs`, `properties`, or `items` schema locations. Sibling assertions also apply. |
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

**Every other keyword causes a compile error**, including unknown extension names and misspelled keywords. This includes `$id`, `$anchor`, `$dynamicRef`, composition and conditional rules, regex, `format`, `multipleOf`, `uniqueItems`, tuple arrays, and unevaluated-member rules. Schema-valued `additionalProperties` and object/array enum alternatives also cause compile errors. Unsupported assertions are rejected even below `items` or an optional property. The native format predicates have different contracts and are not substituted for JSON Schema formats.

### Local references

```json
{
  "$defs": {
    "count": {"type": "integer", "minimum": 0}
  },
  "type": "object",
  "properties": {
    "quantity": {"$ref": "#/$defs/count", "maximum": 999}
  }
}
```

References never read files or use the network. Remote references, named anchors, missing targets, and targets outside supported schema locations cause a compile error. Recursive data schemas are supported through `properties` and `items`. A cycle made only of `$ref` edges is rejected because it does not advance into a child instance. Reference chains are limited to 256 edges.

Reference assertions run before sibling assertions. Each schema keeps its own `additionalProperties` scope. Definitions do not declare properties. When a reference has assertion siblings, validation reads that value for each schema; it does not merge their rules. This can add work for large nested values. References with no assertion siblings use the normal streaming path.

### Exact numbers and strict input

The standard `encoding/json/jsontext` parser checks syntax, duplicate decoded member names, UTF-8, and Unicode escapes. The entire body must contain exactly one JSON value. Unknown property values and the tail after a schema failure still receive strict syntax checks. Unpaired surrogate escapes are rejected.

Numbers never pass through `float64`. Velo compares normalized decimal digits and exponents. `18`, `18.0`, and `1.8e1` are the same integer. `9007199254740993` stays distinct from `9007199254740992`. Large exponents use `math/big.Int` for the exponent alone; Velo does not allocate a power of ten. Negative zero equals zero. Number precision and exponent magnitude have no fixed numeric limit.

The parser allows at most 10,000 nested containers. Compilation allows 256 nested subschemas below the root. There is no byte-size limit in this API. Callers must bound request and schema sizes at their input boundary. Memory and CPU use still grow with input size; an issue limit is not an input-work limit.

### Issues and order

`ValidateJSON` returns a `velo.Issue` or nil. `AppendIssues` preserves existing entries. Its limit counts only new issues; zero means unlimited and a negative value returns the destination unchanged without reading the body. All modes have the same acceptance and first-error order.

Paths are JSON Pointers. Rules use the schema keyword, such as `type`, `minimum`, or `required`. A boolean false schema uses `false`. Syntax errors produce one `json` issue at the parser's path and replace this call's schema issues. Existing caller entries remain. Issues contain no rejected values and remain valid after later calls.

The traversal order is fixed:

1. Apply `$ref`, if present, then check the sibling boolean schema or `type`. A type failure stops the remaining rules within that schema. Reference siblings remain independent.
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

The fresh pointer preserves a root `null` as nil, which the validator rejects. Unknown fields are rejected by the explicit option; duplicate names and invalid UTF-8 are rejected by the default parser settings. Native `required` checks a nonzero value, not JSON property presence. Decoding can map a missing or null scalar to zero. Choose the schema API when those states must differ; scalar pointers preserve a supplied zero value but still map both missing and null to nil. Integer decoding follows Go's decoder, not JSON Schema's mathematical integer semantics.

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

The [consumer validation report](docs/consumer-validation.md) covers checkout and partial-update requests, imported models, scalar pointers, local references, CI, and comparisons with two external schema libraries.

The earlier [research report](docs/research/validator-study.html), its data, and the complete lab source archive are preserved in `docs/research`. Those numbers describe the lab, not this implementation. New measurements are recorded separately in [docs/baseline.md](docs/baseline.md).

## Next milestone

1. Extend the checked consumer corpus when an application adds a new request shape.
2. Add further schema features only with complete semantics and tests. Local references are now supported.
3. Repeat the external-library comparisons on deployment hardware. See the [consumer and schema comparison](docs/consumer-validation.md).
4. Add generated byte checks or SIMD only where complete-request measurements justify them. The new schema path uses portable safe Go. Existing native character predicates retain their measured SWAR checks.

No production-readiness, full dialect support, or general speed multiplier is claimed.
