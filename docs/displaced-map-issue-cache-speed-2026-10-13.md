# Reuse displaced map issue paths

Candidate c73b8b3 starts at PR #18, commit 5072dbd. Generated AppendIssues can reuse an adjacent saved path when the current slot has a different complete byte length. It selects paths shared by key and value checks with one dynamic map key. The destination must have two spare slots. The adjacent length and every path fragment must match. A miss uses the original concatenation. The helper reads a resliced view and does not change the destination. Check, Validate, the runtime, multiple-key paths, and index paths retain their source.

The mixed invalid map-key group cycles through an empty-map issue list and two identical key/value issue lists. The empty case overwrites the first three saved paths. The fourth slot can retain the integer-key path. The new probe reuses that path. It avoids one reconstruction after the empty call. It does not retain paths in external state.

All three final mixed invalid runs reduce reported bytes from 13 to 8 per call. Reported allocations remain zero after integer rounding across inputs. Some calls still allocate. Timing medians are lower, but all ranges overlap. Keep this change for reduced path reconstruction and allocated bytes. Do not claim a clear final timing gain.

| Mixed invalid run | Before ns | After ns | Median ratio | Ranges before / after ns | Bytes before / after |
| --- | ---: | ---: | ---: | --- | ---: |
| Two-second focus | 97.42 | 94.26 | 1.034× | 95.57–100.2 / 93.07–101.6 | 13 / 8 |
| Four-second repeat | 100.2 | 93.41 | 1.073× | 96.84–106.0 / 88.28–111.1 | 13 / 8 |
| Broader struct control | 98.26 | 92.66 | 1.060× | 93.82–102.1 / 87.98–100.8 | 13 / 8 |

Valid map keys overlap: 14.74 to 14.68 ns in the focus and 15.27 to 14.96 ns in the broader run. Nested and index-buffer controls overlap. Their code retains the baseline. Do not attribute source-identical control gains to this change.

Changed-key buffer input is 149.4 to 150.6 ns initially and 150.3 to 149.6 ns in the longer repeat. Both ranges overlap. The first version had higher medians in both runs, 149.4 to 156.2 ns and 155.4 to 161.9 ns. The length-mismatch guard skips same-length text misses. See [the preserved trial](adjacent-map-issue-cache-trial-2026-10-13.md). These separate before/after runs are not a direct comparison of the two candidates.

The initial issue-limit control has a separate slower range: 46.03 to 47.28 ns. Its two-second repeat is 46.36 to 46.77 ns, with overlapping ranges. Retain both higher medians. Other buffer controls overlap. Fresh input initially is 233.1 to 235.7 ns, with an after outlier of 340.4 ns. Wrong-cache input is 154.9 to 158.2 ns, after maximum 188.4 ns. Reused input is 91.21 to 91.06 ns, after maximum 113.2 ns. Caller prefix is 92.14 to 92.98 ns. These costs and wider ranges remain limits.

All seven repeated individual Check controls overlap. The first trial had six separate slower Check ranges. Their source remains unchanged. The repeated boundary size-zero invalid Validate control is 2.415 to 2.317 ns, and the empty-map AllIssues control is 3.516 to 3.443 ns, both overlapping. Keep the initial trial costs. A timing cause is not established.

The final 168 value-copy pairs have no separate slower range. Fixed-key, rule, path, and map-size controls also have no separate slower range. The eight-entry valid Check control initially has a higher median, 47.28 to 52.88 ns, with overlapping ranges. Its two-second repeat is 48.23 to 47.61 ns, also overlapping. Preserve the original higher median. Fixed two-key and three-key Check controls have higher medians of about 0.11 ns, with overlapping ranges. The three-entry valid AllIssues after range reaches 187.7 ns; the nine-entry valid after range reaches 521.2 ns. Preserve both outliers.

Generation, tests, race checks, and vet pass in all four modules. Importer, generated-source, and six fuzz checks pass. All 1,685 captured records remain byte-identical. All 1,286 Check and Validate methods in the affected generated files retain PR #18 source. Runtime source remains byte-identical. Coverage remains 738/755 statements, or 97.75%, with the same 17 uncovered statements. Native tests cover caller prefixes, zero through three spare slots, correct and wrong cached paths, escaped keys, invalid UTF-8, and untouched adjacent storage after reaching a positive issue limit. See [checks](displaced-map-issue-cache-checks-2026-10-13.txt), [case evidence](displaced-map-issue-cache-case-evidence-2026-10-13.json), and [plan](displaced-map-issue-cache-plan-2026-10-13.md).

Both sealed binaries use the same updated native test source. The baseline is rebuilt from PR #18 generated files before timing. Five alternating serial rounds use GOMAXPROCS=1. Correctness and profiling finish before timing. Source hashes match each group. The workstation is not CPU pinned. The separate [baseline profile](invalid-map-key-baseline-profile-2026-10-13.txt) and [allocation locations](invalid-map-key-baseline-allocations-2026-10-13.txt) identify the reconstruction work. They are not timing evidence. All higher medians and separate ranges remain in [the compact summary](displaced-map-issue-cache-speed-2026-10-13.json).

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-displaced-map-issue-cache-focus-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-focus-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-focus-2026-10-13.environment.json) |
| buffers | 8 | [Samples](bench-displaced-map-issue-cache-buffers-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-buffers-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-buffers-2026-10-13.environment.json) |
| focus-repeat | 1 | [Samples](bench-displaced-map-issue-cache-focus-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-focus-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-focus-repeat-2026-10-13.environment.json) |
| limit-repeat | 1 | [Samples](bench-displaced-map-issue-cache-limit-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-limit-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-limit-repeat-2026-10-13.environment.json) |
| check-repeat | 7 | [Samples](bench-displaced-map-issue-cache-check-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-check-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-check-repeat-2026-10-13.environment.json) |
| nil-repeat | 1 | [Samples](bench-displaced-map-issue-cache-nil-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-nil-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-nil-repeat-2026-10-13.environment.json) |
| empty-repeat | 1 | [Samples](bench-displaced-map-issue-cache-empty-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-empty-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-empty-repeat-2026-10-13.environment.json) |
| changing-repeat | 1 | [Samples](bench-displaced-map-issue-cache-changing-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-changing-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-changing-repeat-2026-10-13.environment.json) |
| structs | 22 | [Samples](bench-displaced-map-issue-cache-structs-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-structs-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-structs-2026-10-13.environment.json) |
| paths | 74 | [Samples](bench-displaced-map-issue-cache-paths-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-paths-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-paths-2026-10-13.environment.json) |
| copies | 168 | [Samples](bench-displaced-map-issue-cache-copies-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-copies-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-copies-2026-10-13.environment.json) |
| prior-buffers | 15 | [Samples](bench-displaced-map-issue-cache-prior-buffers-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-prior-buffers-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-prior-buffers-2026-10-13.environment.json) |
| fixed | 18 | [Samples](bench-displaced-map-issue-cache-fixed-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-fixed-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-fixed-2026-10-13.environment.json) |
| rules | 8 | [Samples](bench-displaced-map-issue-cache-rules-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-rules-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-rules-2026-10-13.environment.json) |
| sizes | 32 | [Samples](bench-displaced-map-issue-cache-sizes-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-sizes-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-sizes-2026-10-13.environment.json) |
| eight-repeat | 1 | [Samples](bench-displaced-map-issue-cache-eight-repeat-2026-10-13.txt) | [Medians](bench-displaced-map-issue-cache-eight-repeat-2026-10-13.json) | [Environment](bench-displaced-map-issue-cache-eight-repeat-2026-10-13.environment.json) |

The final evidence contains 360 pairs, 720 medians, and 3600 samples. The full matrix is rebuilt separately.

## Full matrix

The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians. All 371 input groups match PR #18. The builder verifies source hashes, captured records, coverage profiles, and the pinned upstream module. All 1,685 captured records and the existing acceptance and issue difference lists remain unchanged. Runtime coverage is 738/755 statements, or 97.75%, with the same 17 uncovered statements. Valid mixed map-key complete diagnostics is 14.83 ns, with zero bytes and allocations. Its range is 14.48 to 16.11 ns. Invalid is 88.89 ns, range 88.67 to 91.32 ns, with 8 reported bytes and 0 reported allocations. Mixed-input allocation counts use integer rounding. Some invalid input calls still allocate. See [full samples](bench-upstream-displaced-map-issue-cache-2026-10-13.txt), [medians](bench-upstream-displaced-map-issue-cache-2026-10-13.json), and [environment](bench-upstream-displaced-map-issue-cache-2026-10-13.environment.json).

| Next slowest case | Velo ns | Bytes | Allocations | Range ns |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 88.89 | 8 | 0 | 88.67 to 91.32 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 86.9 | 0 | 0 | 85.37 to 89.49 |
| `BenchmarkUpstreamStructs/TestMapDiveValidation/invalid/AllIssues/Velo` | 81.56 | 10 | 0 | 79.18 to 85.47 |
| `BenchmarkUpstreamMaps/dive/invalid/AllIssues/Velo` | 79.1 | 16 | 0 | 77.98 to 79.92 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 67.58 | 16 | 1 | 66.84 to 69.46 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 66.54 | 0 | 0 | 65.87 to 68.72 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 66.47 | 0 | 0 | 65.57 to 67.41 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 59.38 | 0 | 0 | 59.01 to 60.31 |

These medians select the next profile target. Full-matrix medians are not a second before-and-after comparison. The paired runs establish fewer allocated bytes. Mixed timing ranges overlap. The earlier higher medians and initial issue-limit cost remain timing limits.
