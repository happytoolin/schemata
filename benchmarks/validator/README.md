# go-playground/validator comparison

This is an optional test and benchmark module. It pins go-playground/validator v10.30.5 without adding dependencies to Velo's runtime module. The local `replace` directive uses the Velo checkout two directories above.

From this directory:

```sh
go mod download
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzSharedChecks$' -fuzztime=15s -parallel=4 .
```

When correctness work finishes, run timing from the repository root:

```sh
sh scripts/bench-validator.sh /tmp/velo-validator-bench.txt
python3 scripts/bench-summary.py /tmp/velo-validator-bench.txt
```

Both libraries use the same tagged [models](../../examples/rules/models.go) and [JSON corpus](../../testdata/validator-requests.json). Tests require identical complete issue lists. The benchmark compares warmed validators, reused issue buffers, and strict decoding for full requests. Raw go-playground errors are measured separately from conversion to Velo-shaped issues.

See the [results, method, differences, and limits](../../docs/validator-comparison.md). Root `go test ./...` does not enter this nested module; run its checks explicitly.

## Pinned upstream cases and rule matrix

The [upstream matrix](../../docs/upstream-matrix.md) separates core behavior from individual rules. It records support scope, copied and excluded cases, fixed contract differences, absolute times, allocations and per-rule speed ratios. The [JSON matrix](../../docs/upstream-matrix.json) also records source hashes and sample ranges.

The unmodified [source snapshot](testdata/upstream) contains the complete go-playground/validator v10.30.5 module and its MIT license. The manifest pins the module checksum and each file hash. The copy stays inside this optional test module. Velo's runtime has no new dependencies.

`cmd/upstream-capture` runs all 290 main upstream test functions in a temporary copy. It instruments validation calls and keeps the original assertions active. It records inputs from loops, mutations, pointers, interfaces, structs and context APIs. The suite must pass before it saves [capture evidence](testdata/captures.json). The capture manifest pins the input file, source snapshot and recorder. The recorder uses reflection only in the test process.

`cmd/upstream-import` reads the frozen capture. It generates typed [models](upstream/models.go), [cases](upstream/cases.go) and an [inventory](upstream/inventory.json). `velogen` generates the Velo methods. Normal generation does not run upstream filesystem or socket tests.

The adapter now runs 1,312 cases: 302 variable calls, 215 complete structs, 560 field groups and 235 individual rules. The 2,844 original validation calls are all in the inventory. Unsupported cases have a reason. Derived checks keep their source path. Individual rules keep the original combined tag. Sibling checks keep both input values. Conditional projections retain typed sibling values in a separate struct with only the projected target tag active. Their 194 cases use separately captured peer expectations. They do not prove that Velo supports an original combined tag or whole struct.

All Velo result modes must agree. Tests check first-error order, issue limits and retained destination entries. Known contract differences have fixed outcomes. A new difference fails the tests. The 29 local core cases are separate from upstream cases.

After changing the source pin or recorder, capture again:

```sh
go run ./cmd/upstream-capture
```

Regenerate and check:

```sh
go generate ./...
go run ./cmd/upstream-import -source testdata/upstream -output upstream -check
go run github.com/happytoolin/velo/cmd/velogen -check ./...
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamModes$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamDurations$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamConditionals$' -fuzztime=15s -parallel=4 .
```

After correctness and fuzz work ends, run from the repository root:

```sh
sh scripts/bench-upstream.sh /tmp/upstream-bench.txt
python3 scripts/bench-summary.py /tmp/upstream-bench.txt
```

The timing script measures conditional projections, duration rules, other rule groups, complete upstream structs and local core cases separately. It uses five serial samples and alternates engine order. It saves an environment file with source hashes beside the log. It rejects a peer version or checksum that differs from the source pin. It refuses to overwrite an existing log. See the matrix for coverage commands and report generation.

To extend this baseline, add support to the recorder or importer, or add a local core fixture. Preserve Velo's public contracts. Add the upstream input before changing a rule. Run mode parity and differential tests first. Then measure that rule and the complete requests that use it. Per-rule API ratios do not predict complete JSON request speed.
