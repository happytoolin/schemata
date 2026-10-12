# Cached paired index issue paths

Candidate 5d7e966 starts at PR #15, commit c3f6700. Generated AppendIssues reuses an identical path from the next unused destination slot when both slice indices have one digit. Fresh destinations and larger indices call the existing PointerIndexPair formatter directly. Check and Validate retain their source. The generator shares pointer-expression analysis between formatting and cache selection. The runtime helper does not change destination storage.

The two-second target run improves invalid interface diagnostics from 124.2 to 47.48 ns, or 2.616×, with separate ranges. The wider struct run confirms 124.4 to 47.65 ns, or 2.611×, with separate ranges. Both remove six allocations and 96 bytes per call. Valid target ranges overlap.

| Case | Before ns | After ns | Before / after | Range result | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: |
| Interface invalid AllIssues | 124.2 | 47.48 | 2.616× | gain | 6 / 0 |
| Interface valid AllIssues | 5.326 | 5.518 | 0.965× | overlap | 0 / 0 |
| Buffer reused | 120.8 | 46.36 | 2.606× | gain | 6 / 0 |
| Buffer fresh | 292.7 | 286.8 | 1.021× | overlap | 10 / 10 |
| Buffer wrong cache | 142.4 | 157.1 | 0.906× | overlap | 6 / 6 |
| Buffer changing indices | 126.2 | 142.1 | 0.888× | overlap | 6 / 6 |
| Buffer caller prefix | 121.9 | 47.16 | 2.585× | gain | 6 / 0 |
| Buffer limit two | 40.18 | 16.66 | 2.412× | gain | 2 / 0 |
| Buffer negative limit | 2.34 | 2.492 | 0.939× | overlap | 0 / 0 |
| Buffer full capacity | 280.1 | 320.1 | 0.875× | overlap | 10 / 10 |

Wrong cache, changing indices, and full capacity initially have higher medians. Their two-second repeats have overlapping ranges: 180.5 to 164 ns, 196.3 to 141.7 ns, and 344.1 to 298.7 ns. The samples show substantial workstation variation. Keep the initial higher medians as limits. These results do not prove that every input is faster.

All 44 index boundary pairs cover 11 index pairs, valid and invalid inputs, and Check and AllIssues. Invalid AllIssues at 0/0, 0/9, and 9/9 improve 2.191×, 1.652×, and 1.494×. Each removes one allocation. Larger-index diagnostics have overlapping ranges and retain allocation counts. The 0/10 two-second control is 45.7 to 46.09 ns, with overlapping ranges. The earlier wrapper trial repeated a clear 3.5% cost for that input. See [the preserved trial](cached-index-pair-paths-wrapper-trial-2026-10-12.md).

The source-identical 0/100 valid Check control is initially 40.01 to 45.87 ns, with separate ranges. Its two-second repeat is 42.19 to 47.04 ns, with overlapping ranges. Keep the higher median. No timing cause is established.

All four modules pass generation, tests, race tests, and vet. Importer and generated-source checks pass. Mode, map, time, ordered-entry, map-path, and paired-index fuzzing pass. All 1,685 case records remain byte-identical. All 1,204 native Check and Validate bodies retain PR #15 source. Existing nested map cache methods retain their source. Root runtime coverage is 730/747 statements, or 97.72%. All six new helper statements are covered. Tests include untouched destination storage, wrong prefix and suffix bytes, invalid UTF-8, caller prefixes, issue limits, negative indices, and integer boundaries. Changing-index timing changes all six paths. See [checks](gated-index-pair-paths-checks-2026-10-12.txt), [case evidence](gated-index-pair-paths-case-evidence-2026-10-12.json), and [plan](gated-index-pair-paths-plan-2026-10-12.md).

Timing uses sealed binaries and five alternating serial rounds with GOMAXPROCS=1. Correctness checks and profiles finish before timing. The workstation is not CPU pinned. Source hashes are checked against each timing run.

Six map value-copy controls initially have separate slower ranges. Their two-second repeats overlap. Small size-three Validate is 100.6 to 98.08 ns, and AllIssues is 141.2 to 139.5 ns. Boundary size-two Validate is 106.5 to 96.3 ns. Large size-three AllIssues is 197.3 to 189.3 ns. Large key-rule size-three Validate is 114.6 to 106.9 ns. Large size-nine AllIssues is 627.3 to 644.2 ns and retains a higher median. The complete map-value generated file is byte-identical to PR #15. Existing path runtime functions retain their source. The timing cause is unproved. Keep the original costs and the repeats in the evidence.

The paired run contains 394 pairs, 788 medians, and 3,940 samples. Fourteen pairs have separate faster ranges. Eight use the new repeated-path route. Six have unchanged source; their gains are not attributed to this change. Seven initial controls have separate slower ranges. Each targeted repeat overlaps. The other controls have no separate slower range. Nested-map buffer controls also overlap. Costs and medians more than 3% higher are listed in [the compact summary](gated-index-pair-paths-speed-2026-10-12.json). The raw groups contain every pair. These comparisons establish a reused-path gain, with limits for other inputs.

## Paired evidence

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-gated-index-pair-paths-focus-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-focus-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-focus-2026-10-12.environment.json) |
| ten | 1 | [Samples](bench-gated-index-pair-paths-ten-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-ten-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-ten-2026-10-12.environment.json) |
| buffers | 8 | [Samples](bench-gated-index-pair-paths-buffers-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-buffers-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-buffers-2026-10-12.environment.json) |
| boundaries | 44 | [Samples](bench-gated-index-pair-paths-boundaries-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-boundaries-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-boundaries-2026-10-12.environment.json) |
| buffer-repeat | 3 | [Samples](bench-gated-index-pair-paths-buffer-repeat-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-buffer-repeat-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-buffer-repeat-2026-10-12.environment.json) |
| check-repeat | 1 | [Samples](bench-gated-index-pair-paths-check-repeat-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-check-repeat-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-check-repeat-2026-10-12.environment.json) |
| fixed | 18 | [Samples](bench-gated-index-pair-paths-fixed-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-fixed-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-fixed-2026-10-12.environment.json) |
| structs | 22 | [Samples](bench-gated-index-pair-paths-structs-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-structs-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-structs-2026-10-12.environment.json) |
| rules | 8 | [Samples](bench-gated-index-pair-paths-rules-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-rules-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-rules-2026-10-12.environment.json) |
| copies | 168 | [Samples](bench-gated-index-pair-paths-copies-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-copies-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-copies-2026-10-12.environment.json) |
| sizes | 32 | [Samples](bench-gated-index-pair-paths-sizes-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-sizes-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-sizes-2026-10-12.environment.json) |
| paths | 74 | [Samples](bench-gated-index-pair-paths-paths-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-paths-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-paths-2026-10-12.environment.json) |
| map-buffers | 7 | [Samples](bench-gated-index-pair-paths-map-buffers-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-map-buffers-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-map-buffers-2026-10-12.environment.json) |
| copy-repeat-small | 2 | [Samples](bench-gated-index-pair-paths-copy-repeat-small-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-copy-repeat-small-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-copy-repeat-small-2026-10-12.environment.json) |
| copy-repeat-boundary | 1 | [Samples](bench-gated-index-pair-paths-copy-repeat-boundary-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-copy-repeat-boundary-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-copy-repeat-boundary-2026-10-12.environment.json) |
| copy-repeat-large-three | 1 | [Samples](bench-gated-index-pair-paths-copy-repeat-large-three-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-copy-repeat-large-three-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-copy-repeat-large-three-2026-10-12.environment.json) |
| copy-repeat-key-rule | 1 | [Samples](bench-gated-index-pair-paths-copy-repeat-key-rule-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-copy-repeat-key-rule-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-copy-repeat-key-rule-2026-10-12.environment.json) |
| copy-repeat-large-nine | 1 | [Samples](bench-gated-index-pair-paths-copy-repeat-large-nine-2026-10-12.txt) | [Medians](bench-gated-index-pair-paths-copy-repeat-large-nine-2026-10-12.json) | [Environment](bench-gated-index-pair-paths-copy-repeat-large-nine-2026-10-12.environment.json) |

## Full matrix

The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians. All 371 input groups match PR #15. The builder verifies source hashes, case records, coverage profiles, and the pinned upstream module. All 1,685 case records remain unchanged. Runtime coverage is 730/747 statements, or 97.72%. Interface invalid complete diagnostics is 46.84 ns with zero bytes and allocations. Its range is 45.48 to 66.59 ns. Valid is 5.332 ns. See [full samples](bench-upstream-gated-index-pair-paths-2026-10-12.txt), [medians](bench-upstream-gated-index-pair-paths-2026-10-12.json), and [environment](bench-upstream-gated-index-pair-paths-2026-10-12.environment.json).

| Next slowest case | Velo ns | Bytes | Allocations | Range ns |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 113.1 | 26 | 1 | 111.5 to 118.6 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 92.76 | 16 | 1 | 90.05 to 94.09 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 89.59 | 0 | 0 | 87.29 to 91.82 |
| `BenchmarkUpstreamStructs/TestMapDiveValidation/invalid/AllIssues/Velo` | 84.58 | 14 | 1 | 84.27 to 91.71 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 81.69 | 16 | 1 | 81.32 to 82.9 |
| `BenchmarkUpstreamMaps/dive/invalid/AllIssues/Velo` | 79.2 | 16 | 0 | 77.33 to 84.54 |
| `BenchmarkUpstreamStructs/TestMapStructNamespace/invalid/AllIssues/Velo` | 70.21 | 16 | 1 | 66.49 to 77.67 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 69.73 | 0 | 0 | 68.26 to 81.38 |

These medians select the next profile target. Source-identical controls and wide ranges remain timing limits. The paired target run establishes the interface path gain; full-matrix medians are not a second before-and-after comparison.
