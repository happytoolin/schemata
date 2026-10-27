# go-playground/validator comparison

This is an optional test and benchmark module. It pins go-playground/validator v10.30.5 without adding dependencies to Velo's runtime module. The local `replace` directive uses the Velo checkout two directories above.

From the repository root:

```sh
sh scripts/check.sh benchmarks/validator
sh scripts/fuzz.sh benchmarks/validator
```

When correctness work finishes, run timing from the repository root:

```sh
sh scripts/bench-validator.sh /tmp/velo-validator-bench.txt
python3 scripts/bench-summary.py /tmp/velo-validator-bench.txt
```

Both libraries use the same tagged [models](../../examples/rules/models.go) and [JSON corpus](../../testdata/validator-requests.json). Tests require identical complete issue lists. The benchmark compares warmed validators, reused issue buffers, and strict decoding for full requests. Raw go-playground errors are measured separately from conversion to Velo-shaped issues.

`TestDecodeJSONTestSuite` compares generated `DecodeJSON` with `encoding/json/v2` for each parsing case of JSONTestSuite, as a whole body and as a member value of each type. The cases are in `../schema/testdata/jsontestsuite`.

See the [speed comparison](../../docs/benchmarks/speed.md) for results and limits. Root `go test ./...` does not enter this nested module; run its checks explicitly.

`TestExternalInputs` compares each shared rule with go-playground/validator for about 20,000 string literals from the tests of eleven libraries: validator.js, Joi, Zod, Apache Commons Validator, Hibernate Validator, the Go standard library, govalidator, Python validators, Pydantic, python-email-validator, and the Rust validator crate. `cmd/external-inputs` writes them. See [testdata/external](testdata/external/README.md).

## Pinned upstream cases and rule matrix

The [upstream matrix](../../docs/benchmarks/upstream-matrix.md) separates core behavior from individual rules. It records support scope, copied and excluded cases, fixed contract differences, absolute times, allocations and per-rule speed ratios. The matrix builder also writes a JSON file with source hashes and sample ranges.

The commands read go-playground/validator v10.30.5 from the Go module cache. `go.sum` and [the manifest](testdata/upstream/manifest.json) pin its module checksum. The upstream MIT license is in `testdata/upstream/LICENSE`. The dependency stays inside this optional test module. Velo's runtime has no new dependencies.

`cmd/upstream-capture` runs all 290 main upstream test functions in a temporary copy. It instruments validation calls and keeps the original assertions active. It records inputs from loops, mutations, pointers, interfaces, structs and context APIs. The suite must pass before it saves [capture evidence](testdata/captures.json). The capture manifest pins the input file, source manifest and recorder. The recorder uses reflection only in the test process.

`cmd/upstream-import` reads the frozen capture. It generates typed models, cases and an inventory in `upstream/`. `velogen` generates the Velo methods. Git ignores these generated files, so run `go generate ./...` before tests. Normal generation does not run upstream filesystem or socket tests.

The adapter now runs 3,926 cases: 1,985 variable calls, 541 complete structs, 1,009 field groups and 391 individual rules. The 2,844 original validation calls are all in the inventory. Unsupported cases have a reason. The inventory marks 145 entries as not applicable, because they have no Velo form. Derived checks keep their source path. Individual rules keep the original combined tag. Sibling checks keep both input values. Conditional projections retain typed sibling values in a separate struct with only the projected target tag active. Their cases use separately captured peer expectations. They do not prove that Velo supports an original combined tag or whole struct.

Map captures keep declared key/value types, nil state, and entries. Velo reports map issues in sorted key order. The peer uses Go map iteration order. The adapter normalizes peer map paths and entry order before comparing diagnostics. It preserves declared field order, key-before-value order, and rule order within each entry. The report marks this normalization. Lookup metadata for the frozen cases is built before timing; peer issue sorting and conversion are timed.

Time captures retain nanoseconds, zero state, and the observed zone offset. Stable time cases replay their saved instants. Current-time cases use one recorded capture origin and one process origin. The adapter shifts every nonzero time in those cases by the same offset before tests and timing. It keeps the Go zero value unchanged. Both engines receive the same shifted inputs. The report marks `clock_rebased=true`; saved source values and the origin remain in the pinned capture. Time comparisons and clock reads stay inside timing. Time cases have a separate table, including derived nested-path projections. Those projections retain only the referenced sibling paths; they do not establish support for the original complete struct.

All Velo result modes must agree. Tests check first-error order, issue limits and retained destination entries. Known contract differences have fixed outcomes. A new difference fails the tests. The 29 local core cases are separate from upstream cases.

Some inputs are generation checks, not runnable cases. go-playground panics on some of them. For the others, the Velo contract rejects an input that go-playground checks at runtime, for example a string rule on an integer. The importer records the reason of each check. `TestUpstreamRejections` generates each model again and requires the same error. Two fixed contract classes compare Velo with another go-playground configuration. `legacy_required` cases use `WithRequiredStructEnabled`. `var_struct` cases use `Struct` on the model, because `Var` skips the rules of a struct value. Contract cases are not timed.

After changing the source pin or recorder, capture again:

```sh
go run ./cmd/upstream-capture
```

Regenerate and check from the repository root. `FuzzUpstreamModes` needs at least 60 seconds before it fuzzes new inputs:

```sh
sh scripts/check.sh benchmarks/validator
FUZZ=Upstream FUZZTIME=60s sh scripts/fuzz.sh benchmarks/validator
```

After correctness and fuzz work ends, run from the repository root:

```sh
sh scripts/bench-upstream.sh /tmp/upstream-bench.txt
python3 scripts/bench-summary.py /tmp/upstream-bench.txt
```

The timing script measures map cases, time cases, conditional projections, duration rules, other rule groups, complete upstream structs and local core cases separately. Map cases that need sibling context stay in the map table. Complete structs have their own table. The script uses five serial samples and alternates engine order. It saves an environment file with source hashes beside the log. It rejects a peer version or checksum that differs from the source pin. It refuses to overwrite an existing log. It keeps macOS awake while it runs. See the matrix for coverage commands and report generation.

A full run has about 2,600 sub-benchmarks in each round and takes about 30 minutes. A run with `VELO_UPSTREAM_ROUNDS=3 VELO_UPSTREAM_BENCHTIME=20ms` takes about 4 minutes. In a test on 22 October 2026, its group ratios were within 4% of a full run, but the ratios of single sub-benchmarks were about 1.5 times as noisy. Use it to find regressions, not for the matrix. To check a change sooner, time only the groups or rules that it touches. The second argument is a `-test.bench` pattern. `VELO_UPSTREAM_ROUNDS` and `VELO_UPSTREAM_BENCHTIME` set the number and length of the samples:

```sh
sh scripts/bench-upstream.sh /tmp/times.txt '^BenchmarkUpstreamTimes$'
VELO_UPSTREAM_ROUNDS=3 VELO_UPSTREAM_BENCHTIME=20ms \
  sh scripts/bench-upstream.sh /tmp/rgb.txt '^BenchmarkUpstreamRules$/^rgb'
python3 scripts/bench-summary.py /tmp/rgb.txt
```

Each level of the pattern matches one part of the name: group, rule or test function, `valid` or `invalid`, `Check` or `AllIssues`, and engine. An OR rule uses the name of its first alternative. The matrix accepts only a full run with five samples.

To extend this baseline, add support to the recorder or importer, or add a local core fixture. Preserve Velo's public contracts. Add the upstream input before changing a rule. Run mode parity and differential tests first. Then measure that rule and the complete requests that use it. Per-rule API ratios do not predict complete JSON request speed.
