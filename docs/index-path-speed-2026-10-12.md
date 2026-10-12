# Paired slice index path speed

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `922f5fb`. The final runtime and generator change is `e27d789`.

The preceding full matrix measured `TestInterfaceErrValidation/invalid/AllIssues` at 200.5 ns per operation. That captured struct reports six nested slice issues. The standalone invalid `gt` group was 91.94 ns. Its inputs include nested slice failures. A four-second profile put 34.22% of samples in string concatenation and its callees. System calls took 45.30% of samples, so the profile has substantial noise. Profile timings are not speedup evidence.

Generated diagnostic paths now store fields, indices, and dynamic keys as separate parts. The generator no longer searches emitted text for `strconv.Itoa`. It selects `PointerIndexPair` when a path has two adjacent slice indices and literal path fragments. Interleaved fields, dynamic map keys, and deeper index paths retain ordinary concatenation.

The helper formats single-digit indices into three bytes. The generated prefix contains the separator before the first index. The fallback uses `strconv.Itoa` and the same five string parts as the previous generated code. Both paths preserve the prefix and suffix bytes. Only failed rules construct diagnostic paths.

The case report matches the preceding report exactly. All 1,685 cases retain their acceptance and issue results. There are still 22 acceptance differences and four issue-list differences. Runtime statement coverage is 655 of 672 statements, or 97.47%.

## Measurements

### Invalid gt and its controls

Five serial 500ms samples per binary. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| gt/invalid/Check | 5.06 | 5.04 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 92.75 | 81.76 | 1.13× | 41 / 41 | 2 / 2 | False |
| gt/valid/Check | 5.05 | 5.05 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 6.15 | 6.14 | 1.00× | 0 / 0 | 0 / 0 | True |

### Captured complete structs

Five serial 500ms samples per binary. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestArrayDiveValidation/invalid/Check | 5.17 | 5.13 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestArrayDiveValidation/invalid/AllIssues | 117.40 | 103.90 | 1.13× | 53 / 53 | 3 / 3 | False |
| TestInterfaceErrValidation/invalid/Check | 4.88 | 4.93 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 196.90 | 173.10 | 1.14× | 96 / 96 | 6 / 6 | False |
| TestInterfaceErrValidation/valid/Check | 4.50 | 4.46 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.25 | 5.25 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.47 | 21.47 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 190.50 | 191.50 | 0.99× | 53 / 53 | 2 / 2 | True |
| TestKeys/valid/Check | 80.40 | 80.36 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 102.30 | 101.10 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/Check | 53.22 | 53.44 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 160.30 | 160.30 | 1.00× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 64.83 | 66.00 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 92.95 | 93.32 | 1.00× | 0 / 0 | 0 / 0 | True |

### Map controls

Five serial 500ms samples per binary. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 32.86 | 32.79 | 1.00× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 93.76 | 93.06 | 1.01× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.01 | 35.82 | 1.01× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 51.10 | 50.60 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/invalid/Check | 17.21 | 17.02 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 57.94 | 58.47 | 0.99× | 13 / 13 | 0 / 0 | True |
| gt/valid/Check | 12.89 | 12.90 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.75 | 15.79 | 1.00× | 0 / 0 | 0 / 0 | True |

### Index boundaries

Five serial 100ms samples per binary. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0_0/valid/Check | 2.03 | 2.04 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_0/valid/AllIssues | 3.30 | 3.32 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_0/invalid/Check | 1.83 | 1.90 | 0.96× | 0 / 0 | 0 / 0 | True |
| 0_0/invalid/AllIssues | 32.39 | 27.47 | 1.18× | 16 / 16 | 1 / 1 | False |
| 0_9/valid/Check | 4.93 | 4.94 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_9/valid/AllIssues | 11.70 | 11.65 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_9/invalid/Check | 4.80 | 4.82 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_9/invalid/AllIssues | 40.97 | 36.49 | 1.12× | 16 / 16 | 1 / 1 | False |
| 9_9/valid/Check | 8.13 | 8.13 | 1.00× | 0 / 0 | 0 / 0 | True |
| 9_9/valid/AllIssues | 15.67 | 15.64 | 1.00× | 0 / 0 | 0 / 0 | True |
| 9_9/invalid/Check | 7.42 | 7.39 | 1.00× | 0 / 0 | 0 / 0 | True |
| 9_9/invalid/AllIssues | 46.77 | 41.34 | 1.13× | 16 / 16 | 1 / 1 | False |
| 0_10/valid/Check | 5.36 | 5.41 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_10/valid/AllIssues | 12.57 | 12.68 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_10/invalid/Check | 5.21 | 5.13 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_10/invalid/AllIssues | 41.07 | 41.81 | 0.98× | 16 / 16 | 1 / 1 | True |
| 10_10/valid/Check | 8.65 | 8.69 | 1.00× | 0 / 0 | 0 / 0 | True |
| 10_10/valid/AllIssues | 16.71 | 17.70 | 0.94× | 0 / 0 | 0 / 0 | False |
| 10_10/invalid/Check | 8.15 | 8.08 | 1.01× | 0 / 0 | 0 / 0 | True |
| 10_10/invalid/AllIssues | 48.32 | 47.32 | 1.02× | 24 / 24 | 1 / 1 | True |
| 0_99/valid/Check | 44.38 | 44.69 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_99/valid/AllIssues | 110.80 | 111.10 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_99/invalid/Check | 45.39 | 39.68 | 1.14× | 0 / 0 | 0 / 0 | False |
| 0_99/invalid/AllIssues | 145.70 | 148.60 | 0.98× | 16 / 16 | 1 / 1 | True |
| 99_99/valid/Check | 89.05 | 76.72 | 1.16× | 0 / 0 | 0 / 0 | False |
| 99_99/valid/AllIssues | 161.10 | 161.90 | 1.00× | 0 / 0 | 0 / 0 | True |
| 99_99/invalid/Check | 85.03 | 78.80 | 1.08× | 0 / 0 | 0 / 0 | False |
| 99_99/invalid/AllIssues | 197.60 | 199.90 | 0.99× | 24 / 24 | 1 / 1 | True |
| 0_100/valid/Check | 39.74 | 44.58 | 0.89× | 0 / 0 | 0 / 0 | False |
| 0_100/valid/AllIssues | 111.00 | 110.60 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_100/invalid/Check | 45.04 | 45.29 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_100/invalid/AllIssues | 159.90 | 160.90 | 0.99× | 27 / 27 | 2 / 2 | True |
| 100_100/valid/Check | 84.14 | 78.34 | 1.07× | 0 / 0 | 0 / 0 | False |
| 100_100/valid/AllIssues | 163.00 | 164.40 | 0.99× | 0 / 0 | 0 / 0 | True |
| 100_100/invalid/Check | 90.52 | 78.14 | 1.16× | 0 / 0 | 0 / 0 | False |
| 100_100/invalid/AllIssues | 220.50 | 221.90 | 0.99× | 30 / 30 | 3 / 3 | True |
| 0_1024/valid/Check | 397.10 | 395.40 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_1024/valid/AllIssues | 1048.00 | 1057.00 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_1024/invalid/Check | 401.00 | 397.90 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_1024/invalid/AllIssues | 1100.00 | 1093.00 | 1.01× | 28 / 28 | 2 / 2 | True |
| 1024_1024/valid/Check | 768.90 | 803.60 | 0.96× | 0 / 0 | 0 / 0 | False |
| 1024_1024/valid/AllIssues | 1594.00 | 1617.00 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1024_1024/invalid/Check | 769.40 | 807.70 | 0.95× | 0 / 0 | 0 / 0 | False |
| 1024_1024/invalid/AllIssues | 1640.00 | 1652.00 | 0.99× | 32 / 32 | 3 / 3 | True |

Nested complete-struct diagnostics improve by 1.14×. Invalid standalone `gt` and the array-dive group improve by 1.13×. Their sample ranges do not overlap. Map and other complete-struct controls have overlapping ranges. Allocation counts remain unchanged. The 0/10 invalid boundary now overlaps its baseline. The valid 10/10 control measures 0.99 ns slower with disjoint ranges. Valid inputs do not call the path helper; no cause was established. All boundary results are included. Integer allocation output can round fractional allocations in captured groups to zero. Zero in those rows does not prove every case allocates nothing.

## Full matrix

The full refresh records 7,680 samples and 1,536 medians. All 371 captured input groups match the preceding matrix. It retains all 1,685 cases and the fixed differences. The summary includes valid and invalid issue-collection inputs and a separate ranking for complete structs. Invalid `gt` is 80.44 ns per operation. Nested slice complete-struct diagnostics are 173.1 ns. The slowest complete-struct group is now `TestKeys/invalid/AllIssues` at 188.2 ns. Invalid map dive remains the slowest standalone group at 92.26 ns. These full-matrix results are separate from the paired speedup tests.

## Earlier candidate

The first generated candidate was `9432775`. It kept the first separator inside the runtime helper. Nested complete-struct issue collection improved from 198.5 to 175.2 ns per operation. Invalid `gt` improved from 92.38 to 82.01 ns. The index 0/10 boundary worsened from 41.34 to 43.91 ns with disjoint sample ranges. The final version moves that separator into the generated static prefix. All first-candidate measurements remain in `bench-index-paths-{rules,structs,maps,sizes}-2026-10-12.*`.

An isolated buffer experiment did not improve common one-digit inputs. It was rejected before changing the generator. A direct single-digit pair justified testing the generated validators. The recorded tables measure those validators rather than a helper-only ratio.

## Validation

All four modules passed normal tests, race checks, and vet. Generation and importer checks passed. Unit tests cover integer limits, negative values, zero, 9/10 and 99/100 boundaries, Unicode, invalid UTF-8, and long path fragments. Generator tests cover escaped JSON names, adjacent indices, interleaved fields, dynamic map keys, and three index levels.

Final fuzz runs checked 1,348,064 index-pair inputs, 277,232 upstream mode inputs, 406,838 map inputs, and 374,886 time inputs. No run found a mismatch. Correctness and fuzzing finished before timing.

## Reproduce

Both test binaries include the same new index-boundary benchmark. The baseline overlay uses generated files and `path.go` from `922f5fb`. `bench-index-paths-baseline-overlay-2026-10-12.json` records their hashes and the shared benchmark hash. Each paired environment records both binary hashes and the current Go source hashes.

Build matching validator test binaries. Run the paired script from the validator benchmark module.

```sh
python3 ../../scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit 922f5fb \
  --bench '^BenchmarkUpstreamRules$/^gt$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/index-paths-rules.txt
python3 ../../scripts/bench-summary.py /tmp/index-paths-rules.txt
```

Use `BenchmarkUpstreamStructs` for captured complete structs. The paired run selects `TestInterfaceErrValidation`, `TestArrayDiveValidation`, `TestThreeLevelNestedStructs`, and `TestKeys`. Use `BenchmarkUpstreamMaps` with `dive` and `gt` for map controls. Use `--bench ^BenchmarkNestedIndexPaths$ --benchtime 100ms` for index positions from 0 through 1,024. Each boundary input has one invalid leaf, or all valid leaves. The same pinned generated model is used in both binaries.

Final evidence uses `bench-index-paths-final-{rules,structs,maps,sizes}-2026-10-12.*`. The full matrix uses `bench-upstream-index-paths-2026-10-12.*`. Logs remain outside `docs/research`.
