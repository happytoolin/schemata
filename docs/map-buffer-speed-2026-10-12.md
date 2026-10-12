# Sorted map key buffers

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `4c4ae1f`. The generator change is `04d063b`.

The generated diagnostic methods collect keys into an eight-entry stack buffer. Maps with more entries use a slice with exact capacity. The methods sort those keys before validation. This removes the iterator collector allocations. `Check` still visits the map directly.

An allocation profile of valid upstream map `dive` issue collection attributes 97.40% of recorded allocation objects to `slices.Collect` and its callees. The profile includes benchmark setup. Its timings include profiler cost and are not speed evidence.

Map acceptance, sorted issue order, key-before-value order, and issue limits are unchanged. The saved corpus retains 1,685 cases, 22 acceptance differences, and four issue-list differences. Runtime statement coverage remains 623 of 640 statements, or 97.34%.

## Captured inputs

Each row uses five serial 500ms samples with GOMAXPROCS=1. Before and after order alternates by round. The workstation was not CPU pinned. The JSON stores every sample range. Ranges are not latency percentiles.

| Rule / state / mode | Before ns/op | After ns/op | Before / after | Reported allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---|
| dive/invalid/Check | 33.01 | 33.34 | 0.99× | 0 / 0 | True |
| dive/invalid/AllIssues | 165.40 | 99.26 | 1.67× | 5 / 0 | False |
| dive/valid/Check | 36.28 | 35.94 | 1.01× | 0 / 0 | True |
| dive/valid/AllIssues | 123.50 | 50.10 | 2.47× | 4 / 0 | False |
| gt/invalid/Check | 17.09 | 17.11 | 1.00× | 0 / 0 | True |
| gt/invalid/AllIssues | 105.50 | 63.02 | 1.67× | 3 / 0 | False |
| gt/valid/Check | 12.99 | 13.15 | 0.99× | 0 / 0 | True |
| gt/valid/AllIssues | 33.66 | 16.09 | 2.09× | 1 / 0 | False |

The valid `dive` group drops from 94 averaged bytes per operation to zero. Invalid groups still allocate issue paths. Their averaged allocation count is below one and displays as zero. Use the size tests below for exact counts.

## Map sizes

These tests use `rules.MapEntries` with string keys. Valid entries contain `"value"`. Invalid entries contain an empty string. Both zero-entry states pass. The benchmark prepares the issue destination outside timing.

Both binaries use the same new size test. The baseline uses a Go overlay with the two generated files from `4c4ae1f`. The other linked runtime code is unchanged. The JSON records both old generated-file hashes and the size-test hash. The environment file records both binary hashes.

Each row uses five serial 100ms samples. All size-test rows, including `Check`, are in the saved JSON. `Check` sample ranges overlap at all sizes. The table shows diagnostic collection.

| Entries / state | Before ns/op | After ns/op | Before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---|
| 0/valid | 43.69 | 7.97 | 5.48× | 3 / 0 | False |
| 0/invalid | 42.23 | 7.92 | 5.33× | 3 / 0 | False |
| 1/valid | 99.85 | 37.90 | 2.63× | 4 / 0 | False |
| 1/invalid | 129.90 | 72.86 | 1.78× | 5 / 1 | False |
| 8/valid | 397.50 | 162.00 | 2.45× | 7 / 0 | False |
| 8/invalid | 632.20 | 460.10 | 1.37× | 15 / 8 | True |
| 9/valid | 571.90 | 373.00 | 1.53× | 8 / 1 | False |
| 9/invalid | 863.90 | 627.60 | 1.38× | 17 / 10 | False |
| 64/valid | 4105.00 | 3379.00 | 1.21× | 10 / 1 | False |
| 64/invalid | 6075.00 | 5109.00 | 1.19× | 74 / 65 | False |
| 1024/valid | 105542.00 | 88639.00 | 1.19× | 15 / 1 | False |
| 1024/invalid | 136494.00 | 118954.00 | 1.15× | 1039 / 1025 | False |

The large-map key collector uses one allocation. Failed values add one issue-path allocation per entry in this test. The generated code grows by 1,080 lines across the two changed files. That is the cost of local buffers in the generated methods.

## Validation

All four modules passed normal tests, race checks, and vet after the generator change. Generation and importer checks passed. New mode tests cover 0, 1, 2, 8, 9, 32, and 128 entries. They check sorted issue order and limits. The map fuzz run tested 387,245 inputs. It found no new difference. Correctness and fuzzing finished before timing.

## Reproduce

Build matching validator test binaries from the baseline and generator-change revisions. Then run the paired test from the validator benchmark module.

```sh
python3 ../../scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit 4c4ae1f \
  --bench '^BenchmarkUpstreamMaps$/^(dive|gt)$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/map-buffer-paired.txt
python3 ../../scripts/bench-summary.py /tmp/map-buffer-paired.txt
```

For size tests, keep `map_sizes_bench_test.go` identical in both builds. Restore baseline generated code through `go test -overlay` or a separate checkout. Use `--bench ^BenchmarkMapSizes$ --benchtime 100ms`.

Evidence files use `bench-map-buffer-paired-2026-10-12.*` and `bench-map-buffer-sizes-2026-10-12.*`. The full upstream matrix uses `bench-upstream-map-buffer-2026-10-12.*`. Its source checks require matching coverage and case reports.
