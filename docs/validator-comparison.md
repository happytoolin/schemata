# Native rules and go-playground/validator comparison

This comparison uses Velo's generated native validators and **go-playground/validator v10.30.5**. The dependency is pinned in a [separate benchmark module](../benchmarks/validator/go.mod). Velo's root module and runtime remain dependency-free.

## Measured results

For strict JSON decoding plus all-issue collection, Velo was **1.79–2.77× faster** across all nine cases. No case was slower than go-playground in this run. This result applies to the shared rules and diagnostic work described below, not to every validator workload.

Measured on **24 September 2026**, with **Go 1.27.1, Apple M4, darwin/arm64**. Each value is the median of five 200 ms samples, with `GOMAXPROCS=1` and `-cpu=1`. The workstation was not CPU-pinned. Correctness and fuzz runs finished before timing. [Raw samples](bench-validator.txt) and [medians with sample ranges](bench-validator.json) are checked in.

### Strict decode and all issues

The speed ratio is go-playground time divided by Velo time. Allocation columns show **Velo / go-playground**.

| Workload / input | Velo ns/op | go-playground ns/op | Speed ratio | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| Text / valid | 800.6 | 2,091.0 | 2.61× | 192 / 384 | 1 / 13 |
| Text / invalid | 852.7 | 2,364.0 | 2.77× | 200 / 752 | 2 / 24 |
| Text / mixed | 837.5 | 2,179.0 | 2.60× | 194 / 476 | 1 / 15 |
| Bounds / valid | 701.4 | 1,687.0 | 2.41× | 128 / 792 | 1 / 22 |
| Bounds / invalid | 740.7 | 1,932.0 | 2.61× | 128 / 1,144 | 1 / 32 |
| Bounds / mixed | 731.9 | 1,776.0 | 2.43× | 128 / 880 | 1 / 24 |
| Batch / valid | 1,788.0 | 3,206.0 | 1.79× | 944 / 1,912 | 4 / 40 |
| Batch / invalid | 1,862.0 | 3,605.0 | 1.94× | 978 / 2,354 | 5 / 51 |
| Batch / mixed | 1,846.0 | 3,351.0 | 1.82× | 952 / 2,022 | 4 / 42 |

Go reports integer allocations per operation. Mixed averages below one allocation can print as zero. In particular, Velo's nested issue paths still allocate on failure.

### Already-decoded values and all issues

The raw `Struct` column omits conversion of go-playground errors to Velo issues. It shows that this adapter is a small part of the measured difference. Each column is timed separately; small inversions on valid input are measurement variation.

| Workload / input | Velo ns/op | go-playground + adapter ns/op | go-playground raw `Struct` ns/op | B/op: Velo / adapter | allocs/op: Velo / adapter |
|---|---:|---:|---:|---:|---:|
| Text / valid | 118.3 | 1,334.0 | 1,341.0 | 0 / 192 | 0 / 12 |
| Text / invalid | 115.3 | 1,575.0 | 1,507.0 | 0 / 552 | 0 / 22 |
| Text / mixed | 108.9 | 1,402.0 | 1,386.0 | 0 / 282 | 0 / 14 |
| Bounds / valid | 4.927 | 953.7 | 951.4 | 0 / 664 | 0 / 21 |
| Bounds / invalid | 6.350 | 1,155.0 | 1,119.0 | 0 / 1,016 | 0 / 31 |
| Bounds / mixed | 5.520 | 1,007.0 | 992.3 | 0 / 752 | 0 / 23 |
| Batch / valid | 107.0 | 1,466.0 | 1,485.0 | 0 / 968 | 0 / 36 |
| Batch / invalid | 136.8 | 1,789.0 | 1,702.0 | 29 / 1,406 | 1 / 47 |
| Batch / mixed | 114.3 | 1,558.0 | 1,539.0 | 7 / 1,077 | 0 / 38 |

The already-decoded ratios range from 11.28× to 193.57×. The largest ratio comes from a few direct scalar comparisons with fixed paths. Decoding reduces the same Bounds cases to 2.41–2.61×. Use the complete-request results when estimating input validation cost.

### Existing workload regression check

The existing 36 native request cases were repeated separately with the same five-round timing settings. No time or allocation regression was observed against the [previous follow-up](bench-native-followup.json). Medians were 3.8–20.1% lower, and B/op and allocs/op were unchanged in every case. The request models, generated source, and existing runtime checks are unchanged by this addition. These separate workstation runs do not establish a speed gain caused by the new rules. See the [new raw samples](bench-native-extra-rules.txt) and [medians and ranges](bench-native-extra-rules.json).

## Added rules

This change adds 29 native rules:

- Characters and text values: `alpha`, `alphanum`, `alphaunicode`, `alphanumunicode`, `ascii`, `printascii`, `number`, `numeric`, `boolean`, `lowercase`, `uppercase`.
- String matching: `contains`, `containsany`, `excludes`, `excludesall`, `startswith`, `endswith`, `startsnotwith`, `endsnotwith`.
- Length and value comparisons: `len`, `gt`, `gte`, `lt`, `lte`, `eq`, `ne`.
- Sibling comparisons: `nefield`, `ltfield`, `ltefield`.

See the [rule contracts](../README.md#rules-in-this-version), [runtime predicates](../checks_extra.go), and [example models](../examples/rules/models.go). The generator emits direct comparisons and standard `strings` calls. New character loops use safe Go. The existing measured `ASCIIAlnum` implementation is reused for nonempty `alphanum` input. No new unsafe code, SIMD, runtime reflection, callback registry, or dependency was added to Velo.

## Equivalent work

The [corpus](../testdata/validator-requests.json) has three synthetic workloads:

| Workload | Contents |
|---|---|
| Text | Twelve fields covering ASCII, Unicode, numeric and boolean strings, case, and exact length. |
| Bounds | Thirteen fields covering numeric bounds, literal equality, boolean equality, and sibling comparisons. |
| Batch | An ID and three nested entries, each with eight string matching rules. |

Each benchmarked field has one assertion. Both engines visit every relevant field and return the same complete ordered issue list. This avoids comparing Velo's first-error check with go-playground's all-field traversal. The fixture tests require exact equality of `Path` and `Rule`, not only equal acceptance.

The invalid corpus rotates between an early failure, a late failure, an interior failure, and three failures. Each status uses 16 prepared values and independent byte buffers, repeated from one valid and four invalid templates. Mixed input is 25% invalid and visits all four failure shapes. These are predictable warm-cache cycles, not random production traffic.

`AllIssues` validates an already-decoded value. `DecodeAllIssues` allocates a fresh typed value, uses `encoding/json/v2` with `RejectUnknownMembers(true)`, and validates it. Both return `[]velo.Issue`. Both reuse a caller-owned destination with capacity 32 and collect all issues, with no truncation. Neither formats error messages. The byte corpus keeps its checked-in whitespace. Network, disk I/O, setup, and generation are excluded from timing.

Go-playground uses one shared `validator.New(validator.WithRequiredStructEnabled())` instance. Tag and struct caches are warmed before each timed group. JSON field names are registered during setup. Its errors are converted to JSON Pointers and rule names inside the timed call. `RawStruct` separately measures its public `Struct` call without that conversion. The adapter only supports the plain names in this corpus and is not a new public Velo API.

Go-playground uses its built-in rules throughout. No rule is replaced with a Velo callback. These measurements compare the complete implementations, including their predicate algorithms and error structures. They do not isolate reflection overhead alone.

## Contract differences

This is a shared subset comparison, not a drop-in replacement claim:

- `alphanum` is nonempty in both libraries. Velo's older `ascii_alnum` still accepts empty input.
- Velo's string length rules reject invalid UTF-8. Go-playground counts replacement runes for malformed bytes. Strict JSON decoding rejects those bytes before either benchmarked validator sees them.
- Velo's `required` on a slice requires a positive length. Go-playground's `required` requires a non-nil slice. The timed corpus does not use that rule.
- Velo can return several failed rules on one field. Go-playground stops at the first failed tag on a field. The benchmark uses one assertion per field to match diagnostic work.
- Existing email and URL policies differ. For example, Velo accepts `a@localhost` and rejects URL credentials. These formats are tested as known differences and excluded from the timed comparison.
- New character, case, numeric-text, boolean-text, and substring rules support strings only in Velo. Go-playground supports more Go types for some of these names.
- Velo length parameters are nonnegative integers. String parameters must be nonempty literal tag text. Velo does not interpret go-playground's `0x2C` and `0x7C` parameter escapes.
- Go-playground supports many features outside Velo's current scope, including more Go types, conditional rules, custom callbacks, translations, and richer error metadata. Velo rejects unsupported generation features.

The checked definitions are in the pinned [go-playground implementation](https://github.com/go-playground/validator/blob/v10.30.5/baked_in.go) and [character patterns](https://github.com/go-playground/validator/blob/v10.30.5/regexes.go). Velo's existing acceptance contracts were preserved; the original request validators regenerate without a byte change.

## Correctness

- Root and benchmark modules pass `go test ./...`, `go test -race ./...`, and `go vet ./...`. [Root log](tests-extra-rules.txt), [comparison log](tests-validator-comparison.txt).
- The 15 request fixtures produce identical complete issue lists. Velo's three modes retain acceptance, first-error order, destination prefixes, and issue limits.
- Direct predicate tests cover empty values, every single-byte value, Unicode letters and numbers, combining marks, malformed UTF-8, and long inputs.
- Generator tests reject unsupported field types, missing arguments, invalid booleans, negative lengths, nonfinite numeric literals, overflow, and incompatible sibling fields.
- Generated comparison tests cover strings, slices and their elements, integers above 2^53, floats, booleans, and multiple failed rules per field.
- Predicate differential fuzzing against independent regexes passed **542,590** executions. [Log](fuzz-extra-checks.txt).
- Differential fuzzing against go-playground's eleven corresponding string predicates and eight generated string matching rules passed **305,672** executions. [Log](fuzz-validator-shared.txt).
- Generated comparison mode and issue-limit fuzzing passed **529,419** executions. [Log](fuzz-comparison-modes.txt).

## Reproduce

Use Go 1.27.1 or later. From the repository root, finish correctness work first:

```sh
go generate ./...
go run ./cmd/velogen -check ./...
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzExtraChecks$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzComparisonModes$' -fuzztime=10s -parallel=4 ./examples/rules
```

Then check the optional comparison module:

```sh
cd benchmarks/validator
go mod download
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzSharedChecks$' -fuzztime=15s -parallel=4 .
cd ../..
```

Only after those commands finish, run timing. Use a new filename to preserve saved results:

```sh
sh scripts/bench-validator.sh /tmp/velo-validator-bench.txt
python3 scripts/bench-summary.py /tmp/velo-validator-bench.txt
```

To repeat the existing native workload check, run this separately from other timing and correctness commands:

```sh
for round in 1 2 3 4 5; do
  GOMAXPROCS=1 GOEXPERIMENT= GOWORK=off go test -run '^$' -bench '^BenchmarkRequests' \
    -benchmem -benchtime=200ms -count=1 -cpu=1 ./examples/requests
done > /tmp/velo-native-extra-rules.txt
python3 scripts/bench-summary.py /tmp/velo-native-extra-rules.txt
```

## Remaining limits

The measurements cover one Apple M4 workstation, one Go version, and three small synthetic workloads. They do not measure AMD64, cold caches, parallel throughput, HTTP service latency, schema validation, or go-playground's wider feature set. Workstation load affects timing. A caller that needs only the first issue has a different task from this all-issues comparison.

## Consumer follow-up

The new checkout and partial-update comparison covers scalar pointers and imported structs. See [consumer validation](consumer-validation.md) for its separate measurements and limits.
