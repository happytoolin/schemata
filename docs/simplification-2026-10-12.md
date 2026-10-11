# Simplification and map speed, 12 October 2026

The source changes are in `a1ccdd4` and `a2f5af6`. The comparison starts at `3073bea`, after time support. The [code map](code-map.md) describes the file responsibilities and call flow.

## Code size

These counts use physical lines in tracked Go files, including comments and blank lines. Generated code counts toward the total. The copied upstream source and other copied test data have a separate count. Documentation, benchmark logs, JSON snapshots, and coverage files are outside this metric.

| Go code | Before | After | Change |
|---|---:|---:|---:|
| Handwritten production source | 4,641 | 4,708 | +67 |
| Handwritten tests | 5,948 | 6,011 | +63 |
| Generated code | 130,684 | 74,755 | -55,929 |
| Velo-owned Go total | 141,273 | 85,474 | 39.50% fewer lines |
| Copied test data | 78,816 | 78,816 | 0 |
| All tracked Go, including copied data | 220,089 | 164,290 | 25.35% fewer lines |

The reduction comes from shared test model definitions. It does not come from removing test inputs or compressing source onto fewer lines. The upstream generated file fell from 112,901 to 59,455 lines. Model declarations fell from 5,286 to 2,809 lines. Handwritten source grew by 67 lines. File separation, shared type caching, and tests for the small-map limit account for the added code.

## Source changes

- Split the 873-line generator into output generation, source loading, traversal, rule dispatch, and comparison files.
- Use one comparison operator table for bounds, sibling comparisons, and time comparisons. Parse exact integer bounds once. Keep integer comparisons outside float conversion.
- Use one string predicate table for rule expressions and the ASCII length shortcut.
- Reuse typed presence checks for `required` and conditional rules.
- Remove the single-file `-input` CLI option and the extra internal generation entry points. Use package patterns and `-type` selection. Public validation methods retain their contracts.
- Separate schema compilation, reference resolution, and the public schema methods.
- Separate upstream timing from correctness and fuzz checks.
- Share captured models by ordered fields, types, JSON names, and both validators' tags. Preserve values and case metadata. Failed generation does not change the shared cache.

## Map speed

The paired run compares precompiled binaries from `a1ccdd4` and the final source recorded in the environment file. Both binaries use the same captured inputs and shared model definitions. Each row has five serial 500 ms samples with `GOMAXPROCS=1`. Binary order alternates each round. Preparation is outside timing. Shared models change the peer library's set of cached types. This paired comparison starts after model sharing, so it isolates the map implementation changes.

| Captured map group | Mode | Before ns/op | After ns/op | Before / after |
|---|---|---:|---:|---:|
| Dive, valid | Check | 42.19 | 36.34 | 1.16× |
| Dive, invalid | Check | 37.31 | 33.34 | 1.12× |
| Unique, valid | Check | 59.30 | 50.11 | 1.18× |
| Unique, invalid | Check | 50.99 | 45.17 | 1.13× |
| Unique, valid | AllIssues | 60.32 | 52.04 | 1.16× |
| Unique, invalid | AllIssues | 52.52 | 46.76 | 1.12× |

The before and after sample ranges do not overlap for these six rows. Reported allocations stay at zero. Dive diagnostics have overlapping sample ranges and unchanged allocation counts. Their median times are 126.60 to 129.00 ns for valid input and 174.60 to 175.50 ns for invalid input. This run does not establish a gain for dive diagnostics.

`Check` now reads map values from the range loop instead of looking them up again. `UniqueMapValues` copies maps of up to eight entries into a fixed local array and reuses `Unique`. Larger maps retain the temporary-map path. Pointer uniqueness retains its nil and underlying-value rules. NaN values still compare unequal. The tests check sizes on both sides of the limit.

A separate trial replaced `Numeric`'s digit loops with `Number` and `strings.Cut`. It slowed all four measured inputs. The change was reverted. The trial log remains as evidence and does not describe the final source.

## Correctness and evidence

All 1,685 imported cases remain. Their IDs, assertions, expected results, and import decisions match the baseline. All result modes and issue order pass. The 22 acceptance differences and four issue-list differences remain fixed. No new difference was added.

Tests, race checks, and vet pass in the root module and all three benchmark modules. Twelve fuzz targets ran for ten seconds each. The map target ran again after the small-map change. The runtime remains dependency-free. Root runtime statement coverage is 583 of 600 statements, or 97.17%. Generated code and the generator are outside that percentage.

- [Current coverage and speedup matrix](upstream-matrix.md)
- [Code counts and check record](simplification-2026-10-12.json)
- [Paired raw samples](bench-simplify-paired-2026-10-12.txt), [medians](bench-simplify-paired-2026-10-12.json), and [source and binary hashes](bench-simplify-paired-2026-10-12.environment.json)
- [Rejected Numeric trial samples](bench-simplify-trial-2026-10-12.txt), [medians](bench-simplify-trial-2026-10-12.json), and [trial source hashes](bench-simplify-trial-2026-10-12.environment.json)

The full upstream matrix uses a separate five-sample peer comparison. Its speed ratios compare the two validation APIs. They do not measure request throughput.

## Reproduce the paired map run

Prepare the before binary from `a1ccdd4` in a separate checkout. Prepare the after binary from `a2f5af6` or a later commit with the same Go sources. Run correctness checks before timing. The benchmark files in both revisions contain the same captured cases.

From each checkout's `benchmarks/validator` directory, build the binary with `go test -c`. Save the files as `/tmp/velo-before.test` and `/tmp/velo-after.test`. Then run this timing loop:

```sh
export GOMAXPROCS=1 GOWORK=off GOEXPERIMENT=
for round in 1 2 3 4 5; do
  if [ $((round % 2)) -eq 0 ]; then
    binaries='/tmp/velo-after.test /tmp/velo-before.test'
  else
    binaries='/tmp/velo-before.test /tmp/velo-after.test'
  fi
  for binary in $binaries; do
    "$binary" -test.run '^$' \
      -test.bench '^BenchmarkUpstreamMaps$/^(dive|unique)$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
      -test.benchtime 500ms -test.count 1 -test.cpu 1 -test.benchmem
  done
done
```

Keep each binary's samples separate when calculating medians. The saved log adds `Before` or `After` to each benchmark name for that purpose. The environment file records both binary hashes and the final Go source hashes.
