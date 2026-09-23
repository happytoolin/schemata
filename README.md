# Velo

Fast typed validation for Go. This first version generates checks from struct tags. There is no runtime reflection, global validator registry, or experimental compiler flag. Go 1.27.1 or later is required. The module currently uses the local name `velo`; it has no published import path or remote.

## Use it

Put models and their nested types in one Go file:

```go
package account

//go:generate go run velo/cmd/velogen -input models.go -type Signup -output velo.gen.go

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

The executable accepts `-runtime` if the runtime import path differs from `velo`. Outside this repository, use a Go workspace or a local module replacement to resolve this unpublished module. The complete local examples already work:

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

## JSON boundary

This version validates Go values. It does not implement `Compile(schema)` or full JSON Schema. Decode a fresh value with Go's strict parser, then validate:

```go
var request *Signup
if err := json.Unmarshal(body, &request, json.RejectUnknownMembers(true)); err != nil {
    return err // Import json from encoding/json/v2.
}
return request.Validate()
```

The fresh pointer preserves a root `null` as nil, which the validator rejects. Unknown fields are rejected by the explicit option; duplicate names and invalid UTF-8 are rejected by the default parser settings. Native `required` checks a nonzero value, not JSON property presence. Decoding can map a missing or null scalar to zero. Use explicit pointer/presence models when that difference matters; this version does not offer scalar-pointer rules. Integer decoding follows Go's decoder, not JSON Schema's mathematical integer semantics.

## Examples and evidence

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

1. Test this generated API with actual consumer models and review the rule contracts.
2. Add a separate JSON Schema compiler for a stated subset, rejecting unsupported assertions.
3. Connect schema-generated byte checks to a correct fallback and stable issues.
4. Compare complete requests and equivalent diagnostics with existing validators.
5. Add SIMD only where end-to-end measurements justify it. The current library uses portable safe Go and SWAR.

No production-readiness, full dialect support, or general speed multiplier is claimed by this first version.
