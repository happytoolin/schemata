# Validation approaches: measured comparison

[Open the interactive HTML comparison](validation-comparison.html) for these results
and the separately measured Go validator and JSON Schema library comparisons.

The [integer Check follow-up](integer-check-optimization.md) records a later
generator improvement and separate before/after measurements. The tables below
retain the original study values.

Measured on 25 September 2026 with Apple M4, Go 1.27.1, and darwin/arm64.
These measurements use the current checkout, including implementation changes
that were already present. [The environment and source hashes](bench-approaches-environment.json)
identify the measured source state.

Generated methods and direct handwritten checks were the fastest approaches in
these tests. Typed getter plans and cached reflection also had low absolute
costs. JSON decoding reduced the percentage difference between the native
approaches. Moving generation to the build process is a separate choice from
changing the validation engine.

**What was compared**

| Approach | Preparation | Per-call work |
|---|---|---|
| Generated | Run Velo's current generator | Direct field checks |
| Direct handwritten | Maintain explicit Go checks | Direct field checks |
| Typed getters | Prepare typed field getter functions and bounds | Loop over fields and call each getter |
| Cached reflection | Read tags once; cache field indexes, paths, and bounds | Read each field through reflection and evaluate bounds |
| JSON Schema | Compile a schema once | Parse and validate JSON bytes |

The typed and reflection implementations are test-only prototypes. They support
only the rules needed by these fixtures. The reflection compiler returns an
error for unsupported fields or rules. These results do not measure every
possible implementation of either approach.

Bounds has eight integer fields. Text has four strings, including Unicode.
Nested has two child structs with a string and an integer each. Number bounds
are 1–1000. String bounds are 3–32 Unicode code points.

Each case rotates through 16 inputs. Invalid inputs include an early failure,
a late failure, a middle failure, and several failures. Mixed input is 25%
invalid. All native engines must return identical ordered issues and honor
the same issue limits and destination slice contract.

**Validation alone**

Values are already decoded. Times below are medians in **nanoseconds per call**.
Lower is better. There are five 200 ms samples per case. All four native
approaches made **zero allocations per validation call** in all measured modes,
including invalid input, with a reused issue buffer.

`Check` returns only a boolean:

| Workload / input | Generated | Direct handwritten | Typed getters | Cached reflection |
|---|---:|---:|---:|---:|
| Bounds / valid | 3.52 | 2.31 | 12.01 | 27.61 |
| Bounds / invalid | 2.04 | 1.87 | 6.50 | 14.38 |
| Bounds / mixed | 2.99 | 2.17 | 10.23 | 26.05 |
| Text / valid | 52.89 | 52.27 | 56.45 | 69.46 |
| Text / invalid | 21.14 | 21.21 | 23.62 | 30.17 |
| Text / mixed | 46.42 | 47.07 | 50.69 | 61.72 |
| Nested / valid | 18.62 | 18.55 | 22.54 | 41.24 |
| Nested / invalid | 10.57 | 10.10 | 12.92 | 23.38 |
| Nested / mixed | 17.74 | 17.60 | 20.93 | 39.85 |

`AppendIssues` with limit 0 collects all failures:

| Workload / input | Generated | Direct handwritten | Typed getters | Cached reflection |
|---|---:|---:|---:|---:|
| Bounds / valid | 6.28 | 6.00 | 16.96 | 34.58 |
| Bounds / invalid | 8.63 | 8.50 | 20.67 | 38.90 |
| Bounds / mixed | 6.99 | 6.81 | 20.21 | 36.34 |
| Text / valid | 55.18 | 54.17 | 58.62 | 71.51 |
| Text / invalid | 50.85 | 50.68 | 55.87 | 65.82 |
| Text / mixed | 54.91 | 56.77 | 59.30 | 72.01 |
| Nested / valid | 20.14 | 20.11 | 26.14 | 42.84 |
| Nested / invalid | 16.75 | 16.61 | 24.01 | 41.72 |
| Nested / mixed | 20.61 | 20.68 | 26.04 | 46.53 |

`AppendIssues` with limit 1 returns the first issue in a reused buffer:

| Workload / input | Generated | Direct handwritten | Typed getters | Cached reflection |
|---|---:|---:|---:|---:|
| Bounds / valid | 6.31 | 5.92 | 16.97 | 34.67 |
| Bounds / invalid | 4.73 | 4.45 | 11.17 | 20.19 |
| Bounds / mixed | 6.50 | 6.16 | 16.82 | 31.08 |
| Text / valid | 53.88 | 54.77 | 57.91 | 71.75 |
| Text / invalid | 23.01 | 22.66 | 25.82 | 32.23 |
| Text / mixed | 47.40 | 47.63 | 50.99 | 63.09 |
| Nested / valid | 20.11 | 20.17 | 25.25 | 42.87 |
| Nested / invalid | 12.07 | 11.72 | 14.89 | 25.12 |
| Nested / mixed | 19.32 | 19.03 | 23.42 | 42.82 |

The first-issue table does not measure the separate `Validate() error` API.
Direct handwritten checks use combined range conditions. Generated checks use
the current generator's expressions. In particular, the small integer `Check`
difference is not evidence that source written by hand is inherently faster.
The compiler sees ordinary Go source in both cases.

**JSON parsing and complete diagnostics**

Native engines strictly decode into a fresh struct and then collect all issues.
The schema engine validates bytes and does not return a struct. Its issue names
are normalized to native `min` and `max`; that conversion is timed.

The compared JSON objects contain all fields, in declaration order, with
integer number spellings and valid Unicode. Tests require identical complete
ordered issues on this domain. Missing fields, nulls, reordered object members,
and alternate number spellings can have different contracts. These are not
interchangeable APIs for arbitrary JSON.

Times are medians in **nanoseconds per request**:

| Workload / input | Generated | Direct handwritten | Typed getters | Cached reflection | JSON Schema |
|---|---:|---:|---:|---:|---:|
| Bounds / valid | 371.20 | 377.50 | 388.20 | 399.40 | 961.80 |
| Bounds / invalid | 407.60 | 407.50 | 427.00 | 444.40 | 1231.00 |
| Bounds / mixed | 393.90 | 409.00 | 400.00 | 416.30 | 1046.00 |
| Text / valid | 340.60 | 336.80 | 347.80 | 356.20 | 818.20 |
| Text / invalid | 348.50 | 345.50 | 352.50 | 372.50 | 917.70 |
| Text / mixed | 344.20 | 347.30 | 354.60 | 359.70 | 875.00 |
| Nested / valid | 369.80 | 371.40 | 382.70 | 397.90 | 944.60 |
| Nested / invalid | 383.40 | 379.20 | 412.90 | 417.90 | 1165.00 |
| Nested / mixed | 368.20 | 369.80 | 380.60 | 395.90 | 1027.00 |

Across the nine request cases, typed getter medians were 1.01–1.08 times the
generated times. Cached reflection medians were 1.05–1.09 times the generated
times. Direct handwritten medians were 0.99–1.04 times the generated times.
Some sample ranges overlap. Small differences are not established regressions
or gains. JSON Schema medians were 2.40–3.04 times the generated request times
for these small schemas.

Valid request memory use:

| Workload | All native engines: bytes / allocations | JSON Schema: bytes / allocations |
|---|---:|---:|
| Bounds | 64 / 1 | 656 / 17 |
| Text | 64 / 1 | 704 / 17 |
| Nested | 48 / 1 | 816 / 23 |

**One-time preparation**

Times are medians in **microseconds**. Direct and generated checks need no
runtime validation plan. The typed plan test forces a plan to be materialized
and stored through an interface. A program can instead keep a static typed
plan. Schema source construction is excluded; `velo.Compile` is measured.
Reflection includes reading and compiling the tags.

| Workload | Typed plan | Reflection plan | JSON Schema compilation |
|---|---:|---:|---:|
| Bounds | 0.057 | 1.314 | 18.206 |
| Text | 0.040 | 0.773 | 9.872 |
| Nested | 0.040 | 1.078 | 17.255 |

**Build workflow costs**

These are separate wall-clock measurements in **milliseconds**. Each cell
contains a five-sample median and its observed min–max range. Each workflow has
its own warm Go build cache. Workflow order rotates between rounds.

The build fixture has four small struct types in one model file and one
executable. The edit scenario adds a source comment, forcing the model package
to rebuild without changing validation rules. It is not a semantic rule edit
or a cold-cache build. Tool installation, generator compilation, initial
cache preparation, and executable verification are outside the timer.

| Workflow | Unchanged build: median [range] | Source edit: median [range] | Preparation on unchanged build |
|---|---:|---:|---:|
| Use existing generated files | 87.9 [78.4–95.5] | 117.0 [112.0–140.8] | 0.00 |
| Run prebuilt velogen, then build | 118.5 [107.1–124.3] | 149.2 [145.3–149.8] | 32.57 |
| Run go generate, then build | 220.5 [217.1–402.6] | 247.3 [240.0–258.2] | 134.48 |
| Known-file generation, then build | 87.3 [85.0–90.8] | 117.4 [116.2–135.7] | 4.12 |
| Known-file generation into an overlay | 89.9 [83.5–97.9] | 118.5 [114.0–136.1] | 4.31 |
| Reuse cached overlay output | 83.6 [77.5–87.7] | 120.1 [111.4–120.8] | 0.23 |

Normal `velogen` and `go generate` perform package discovery. `go generate`
also invokes the generator through `go run`, with that compilation cache
already warm. The known-file control and both overlay variants use `-input`
on one known file. They do less discovery work. The control shows that small
generation costs are not a special speed benefit of overlays. Build sample
ranges overlap; an overlay has not been shown to make the Go compiler faster.

The overlay cache hit reads and hashes the model and writes the overlay map.
After a source edit it misses and regenerates. Its key covers this fixed
fixture's source, generator binary, Go version, and target OS/architecture.
A general wrapper would also need package discovery, imported-model dependency
tracking, build-configuration handling, and editor integration. This prototype
is not that product. Overlay keys use resolved filesystem paths to handle the
macOS `/var` symlink.

All six workflows produced **byte-identical executables within each of the ten
comparisons**. They also produced identical generated source and runtime
output. Thus, each workflow uses the same validation machine code for the same
input. There is no separate runtime penalty from these tested build choices.
Build flags were `-trimpath -buildvcs=false`.

Go does not run `go generate` as an automatic part of `go build` or `go test`.
A script or wrapper must invoke it. The `-overlay` flag lets the build see
source files backed by files elsewhere. See the [Go command reference](https://pkg.go.dev/cmd/go).

[Build harness](../scripts/bench-approach-builds.py) and
[all build samples, stage times, and binary hashes](bench-approach-builds.json).

**What these results support**

Keep generated methods as Velo's default. They provide fast direct checks from
tags. Handwritten checks can reach the same performance class, but users must
maintain their rules and issue order. A typed API can be a useful option for
users who want to write rules in Go. Cached reflection can also be practical
when tag convenience matters more than the last few nanoseconds. Neither
prototype justifies replacing the existing engine on speed grounds.

Automatic generation before builds can improve the workflow while preserving
the executable. An installed generator avoids part of the `go generate` plus
`go run` startup cost. A cache or overlay is an optional tooling project; these
measurements show feasibility for a small known input, not a complete solution
for arbitrary packages.

**Method and checks**

The runtime suite has 162 cases and 810 measured samples. It uses one Go
execution thread, warmed decoder caches and validation plans, and reused issue
buffers. Startup work is outside the per-call timer. A common function-call
harness and mode switch are included for all native engines. Those costs matter
for checks that take only a few nanoseconds. `testing.B.Loop` manages the timed
loop and prevents removal of its measured calls. See the [Go testing reference](https://pkg.go.dev/testing#B.Loop).

Root and benchmark-module tests, race tests, and vet passed. A separate fuzz
run passed after 361,147 cases. Tests cover issue order, limits, destination
preservation, nil roots, Unicode, invalid UTF-8, and bound edges. Correctness
and fuzz work finished before timing. See root checks
and benchmark checks and fuzz output.

This is a small, synthetic, single-machine comparison. It does not measure
HTTP latency, parallel throughput, large collections, complex format checks,
cold CPU caches, or other processor architectures. The workstation was not
CPU-pinned. No statistical significance test was used. The raw samples and
min/max values are included so that close results can be assessed.

[Benchmark code and reproduction steps](../benchmarks/approaches/README.md),
runtime raw samples, and
[all runtime medians, ranges, and allocation counts](bench-approaches.json).

The raw logs and median files for this report were removed from `docs/` on 21 October 2026. They remain on the `feat/upstream-validation-coverage` branch.
