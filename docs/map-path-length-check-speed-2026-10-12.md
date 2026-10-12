# Map path cache length check

Candidate 20228f2 starts at PR #16, commit 9406aba. Generated AppendIssues reuses matching paths with one or more dynamic map keys. The next unused destination slot supplies the candidate path. A single-key probe first checks the complete byte length. Static bytes come from shared pointer-expression analysis. The escaped or formatted key supplies the remaining length. Existing fragment checks still verify every byte. A miss uses the original concatenation. An existing per-entry cache is filled once. Destinations without spare capacity skip the helper. Multiple-key and paired-index guards retain their form.

The fixed map-key fixture improves 148 to 94.23 ns, or 1.571×, with separate ranges. It removes two allocations and 40 bytes per call when the destination is reused. Caller-prefix and positive-limit controls have separate gains. Wrong-cache input also has a separate gain. Fresh, changed-key, full-capacity, and negative-limit controls overlap and retain allocation counts.

| Buffer case | Before ns | After ns | Before / after | Range result | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: |
| Reused | 148 | 94.23 | 1.571× | gain | 2 / 0 |
| Fresh | 244.4 | 242.1 | 1.010× | overlap | 5 / 5 |
| Wrong cache | 165.6 | 158.9 | 1.042× | gain | 2 / 2 |
| Changing keys | 152.4 | 154.2 | 0.988× | overlap | 2 / 2 |
| Caller prefix | 154.3 | 98.37 | 1.569× | gain | 2 / 0 |
| Limit two | 82.26 | 48.59 | 1.693× | gain | 1 / 0 |
| Negative limit | 3.229 | 3.205 | 1.007× | overlap | 0 / 0 |
| Full capacity | 257.6 | 248.1 | 1.038× | overlap | 5 / 5 |

The mixed TestKeys two-second run is 119.8 to 105.1 ns, a 1.140× median ratio, with overlapping ranges. Its after range is wide, 97.65 to 246.2 ns. The broader struct run is 112.1 to 108.3 ns, or 1.035×, also with overlapping ranges. This version does not establish a clear mixed-case timing gain. Both runs reduce reported bytes from 26 to 13. Reported allocations fall from one to zero through integer rounding across the group's input cases. This is not zero allocation for every call. Keep the wider ranges and smaller broader gain as limits.

MapStructWithKeyAndValueValidation invalid AllIssues improves 83.8 to 60.95 ns, or 1.375×, with separate ranges. It removes one allocation and 16 bytes. MapNestedEmptyStructs removes an allocation, with overlapping ranges.

MapStructFallbackWithKeysOnly invalid AllIssues is 70.3 to 70.24 ns in the two-second control, with overlapping ranges. The broader control is 74.45 to 70.41 ns, also with overlapping ranges. The two alternating paths, /Data/toolong and /Data/ok/Value, have different lengths. The guard skips both cache misses. The initial version had a clear 8.7% cost and a 5.5% higher repeat median. See [the preserved trial](cached-map-key-paths-trial-2026-10-12.md).

Generation, tests, race tests, and vet pass in all four modules. Importer, generated-source, and fuzz checks pass. All 1,685 captured records remain byte-identical. All 1,300 Check and Validate methods in affected generated files retain PR #16 source. Runtime source is unchanged. Coverage is 730/747 statements, or 97.72%. Native tests cover repeated and changed keys, changed values, escaped keys, invalid UTF-8, 4,096-byte keys, caller prefixes, and limits. Root cache tests verify exact fragments and untouched storage. See [checks](map-path-length-check-checks-2026-10-12.txt), [case evidence](map-path-length-check-case-evidence-2026-10-12.json), and [plan](map-path-length-check-plan-2026-10-12.md).

Timing uses sealed binaries with the same benchmark harness and five alternating serial rounds with GOMAXPROCS=1. Correctness and profiles finish before timing. The workstation is not CPU pinned. Source hashes are checked against each timing run. The separate [baseline CPU profile](cached-map-key-paths-baseline-profile-2026-10-12.txt) attributes 17.12% cumulative samples to path concatenation and 26.03% to map iterator Next. The profile selects the work; it is not timing evidence.

The 168 value-copy pairs have 23 separate gains and no separate slower range. Thirty pairs use fewer bytes or allocations. Fixed-key, rule, map-size, and map-path controls have no separate slower range. The eight separate map-path gains remain in the raw evidence. Gains in source-identical Check or Validate bodies are not attributed to this change.

The 64-entry valid map control initially has higher medians: Check 519.9 to 754.2 ns, and AllIssues 3,559 to 4,684 ns. Both ranges overlap. Their two-second repeats are 505.5 to 527.8 ns and 3,520 to 3,525 ns, also with overlapping ranges. Keep the original higher medians. Index-buffer wrong-cache and full-capacity controls also have higher medians with overlapping ranges. Their method source is unchanged. No timing cause is established.

The final paired run contains 350 pairs, 700 medians, and 3,500 samples. It has no separate slower range. Costs and medians more than 3% higher remain in [the compact summary](map-path-length-check-speed-2026-10-12.json). Every pair remains in the raw evidence. The prior nested-map and paired-index buffer controls overlap. The mixed-case gain remains uncertain.

## Paired evidence

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-map-path-length-check-focus-2026-10-12.txt) | [Medians](bench-map-path-length-check-focus-2026-10-12.json) | [Environment](bench-map-path-length-check-focus-2026-10-12.environment.json) |
| fallback | 1 | [Samples](bench-map-path-length-check-fallback-2026-10-12.txt) | [Medians](bench-map-path-length-check-fallback-2026-10-12.json) | [Environment](bench-map-path-length-check-fallback-2026-10-12.environment.json) |
| buffers | 8 | [Samples](bench-map-path-length-check-buffers-2026-10-12.txt) | [Medians](bench-map-path-length-check-buffers-2026-10-12.json) | [Environment](bench-map-path-length-check-buffers-2026-10-12.environment.json) |
| structs | 22 | [Samples](bench-map-path-length-check-structs-2026-10-12.txt) | [Medians](bench-map-path-length-check-structs-2026-10-12.json) | [Environment](bench-map-path-length-check-structs-2026-10-12.environment.json) |
| fixed | 18 | [Samples](bench-map-path-length-check-fixed-2026-10-12.txt) | [Medians](bench-map-path-length-check-fixed-2026-10-12.json) | [Environment](bench-map-path-length-check-fixed-2026-10-12.environment.json) |
| rules | 8 | [Samples](bench-map-path-length-check-rules-2026-10-12.txt) | [Medians](bench-map-path-length-check-rules-2026-10-12.json) | [Environment](bench-map-path-length-check-rules-2026-10-12.environment.json) |
| sizes | 32 | [Samples](bench-map-path-length-check-sizes-2026-10-12.txt) | [Medians](bench-map-path-length-check-sizes-2026-10-12.json) | [Environment](bench-map-path-length-check-sizes-2026-10-12.environment.json) |
| paths | 74 | [Samples](bench-map-path-length-check-paths-2026-10-12.txt) | [Medians](bench-map-path-length-check-paths-2026-10-12.json) | [Environment](bench-map-path-length-check-paths-2026-10-12.environment.json) |
| copies | 168 | [Samples](bench-map-path-length-check-copies-2026-10-12.txt) | [Medians](bench-map-path-length-check-copies-2026-10-12.json) | [Environment](bench-map-path-length-check-copies-2026-10-12.environment.json) |
| prior-buffers | 15 | [Samples](bench-map-path-length-check-prior-buffers-2026-10-12.txt) | [Medians](bench-map-path-length-check-prior-buffers-2026-10-12.json) | [Environment](bench-map-path-length-check-prior-buffers-2026-10-12.environment.json) |
| large-valid-repeat | 2 | [Samples](bench-map-path-length-check-large-valid-repeat-2026-10-12.txt) | [Medians](bench-map-path-length-check-large-valid-repeat-2026-10-12.json) | [Environment](bench-map-path-length-check-large-valid-repeat-2026-10-12.environment.json) |

## Full matrix

The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians. All 371 input groups match PR #16. The builder verifies source hashes, case records, coverage profiles, and the pinned upstream module. All 1,685 case records remain unchanged. Runtime coverage is 730/747 statements, or 97.72%. Mixed map-key invalid complete diagnostics is 106.1 ns with 13 reported bytes and zero reported allocations after aggregate integer rounding. Some input calls still allocate. Its range is 104.9 to 230.5 ns. Valid is 63 ns. See [full samples](bench-upstream-map-path-length-check-2026-10-12.txt), [medians](bench-upstream-map-path-length-check-2026-10-12.json), and [environment](bench-upstream-map-path-length-check-2026-10-12.environment.json).

| Next slowest case | Velo ns | Bytes | Allocations | Range ns |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 106.1 | 13 | 0 | 104.9 to 230.5 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 97.11 | 0 | 0 | 94.3 to 763.3 |
| `BenchmarkUpstreamStructs/TestMapDiveValidation/invalid/AllIssues/Velo` | 90.18 | 10 | 0 | 84.53 to 93.17 |
| `BenchmarkUpstreamMaps/dive/invalid/AllIssues/Velo` | 85.12 | 16 | 0 | 76.09 to 94.56 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 73.19 | 0 | 0 | 69.83 to 85.64 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 72.79 | 0 | 0 | 70.82 to 88.03 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 71.61 | 16 | 1 | 70.62 to 78.29 |
| `BenchmarkUpstreamStructs/TestArrayDiveValidation/invalid/AllIssues/Velo` | 67.42 | 19 | 1 | 58.43 to 70.71 |

These medians select the next profile target. Source-identical controls and wide ranges remain timing limits. The paired target run establishes the fixed reused map-path fixture gain; full-matrix medians are not a second before-and-after comparison.

The full-run nested struct median is 97.11 ns, higher than PR #16's 89.59 ns, with a wide range of 94.3 to 763.3 ns. Its paired buffer controls overlap. The current change adds guards to other map-key failure branches; the existing multiple-key cache guard retains its form. Keep the higher median and large outlier as limits. No timing cause is established. The map-key full-run range is also wide, 104.9 to 230.5 ns.
