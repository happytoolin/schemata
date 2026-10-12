# Nested map path pairs

Keep this change. Invalid nested complete diagnostics improves from 87.55 to 84.00 ns in the two-second paired run, a 1.042× ratio with separate ranges. The broader run also has separate faster ranges. Valid nested ranges overlap. Repeated control costs overlap. This adds no map iteration, acceptance, or issue-order changes.

`CachedIssuePathPair` checks five fragments directly with bounded prefix operations. Generated complete diagnostics selects it only for two map keys and a final field fragment. The current snapshot changes two generated call sites. A miss keeps the original concatenation. All existing runtime function bodies remain unchanged.

## Correctness

All four modules pass generation, tests, race checks, vet, and importer checks. Six fuzz runs pass. A native partial-match case covers a correct first key with an incorrect middle fragment. Root checks were repeated after adding that fixture. All 1,685 captured records remain byte-identical. All 1,204 Check and Validate methods in the affected generated file are byte-identical. Runtime coverage is 754/771 statements, or 97.80%, with the same 17 uncovered statements. See [checks](nested-map-path-pairs-checks-2026-10-13.txt), [case evidence](nested-map-path-pairs-case-evidence-2026-10-13.json), and [profile](nested-map-current-baseline-profile-2026-10-13.txt). Profile timings are not paired timing evidence.

## Paired timing

The evidence has 354 pairs and 3,540 samples. Every group uses five alternating serial rounds with `GOMAXPROCS=1`. Binaries use the same updated native test code. Source and binary hashes are verified. Ranges below are sample minima and maxima. Separate ranges are not a statistical confidence interval.

| Group and case | Before ns | Before range ns | After ns | After range ns | Before / after |
| --- | ---: | --- | ---: | --- | ---: |
| focus: `UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 87.55 | 86.83 to 89.58 | 84 | 82.38 to 86.02 | 1.042× |
| focus: `UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 68.33 | 66.73 to 68.94 | 67.88 | 66.83 to 68.78 | 1.007× |
| buffers: `NestedIssueBuffers/reused` | 83.16 | 81.81 to 83.61 | 79.46 | 77.98 to 96.28 | 1.047× |
| buffers: `NestedIssueBuffers/fresh` | 130.4 | 126.1 to 131.9 | 128.6 | 127.6 to 129.9 | 1.014× |
| buffers: `NestedIssueBuffers/wrong_cache` | 121 | 117.4 to 145.1 | 119.2 | 116.5 to 120.4 | 1.015× |
| buffers: `NestedIssueBuffers/changing_keys` | 122 | 119.3 to 134.1 | 120.6 | 117.9 to 130.5 | 1.012× |
| buffers: `NestedIssueBuffers/prefix` | 84.04 | 83.24 to 86.41 | 79.9 | 78.37 to 80.79 | 1.052× |
| buffers: `NestedIssueBuffers/limit` | 76.37 | 76.04 to 76.73 | 73.76 | 72.68 to 74.21 | 1.035× |
| buffers: `NestedIssueBuffers/negative_limit` | 3.108 | 3.076 to 3.118 | 3.091 | 3.055 to 3.167 | 1.005× |
| structs: `UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 88.87 | 87.65 to 91.44 | 85.83 | 84.74 to 86.29 | 1.035× |
| structs: `UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 68.33 | 67.38 to 71.78 | 68.9 | 68.1 to 69.7 | 0.992× |
| fallback-repeat: `UpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 68.9 | 66.75 to 71 | 68.37 | 67.16 to 69.1 | 1.008× |
| ne-repeat: `UpstreamRules/ne/valid/Check/Velo` | 4.681 | 4.634 to 4.706 | 4.706 | 4.663 to 4.722 | 0.995× |
| empty-struct-repeat: `UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 64.8 | 63.83 to 66.88 | 65.61 | 64.25 to 66.23 | 0.988× |
| large-copy-repeat: `MapValueCopies/large_key_rule/1/invalid_false/Check` | 85.04 | 83.85 to 86.03 | 83.82 | 77.3 to 87 | 1.015× |
| large-copy-repeat: `MapValueCopies/large_key_rule/2/invalid_false/Check` | 79.05 | 77 to 81.62 | 77.56 | 76.9 to 79.73 | 1.019× |
| boundary-repeat: `MapValueCopies/boundary/8/invalid_false/Validate` | 163 | 161.8 to 167.6 | 161.3 | 159.7 to 165.1 | 1.011× |
| boundary-repeat: `MapValueCopies/boundary/8/invalid_false/AllIssues` | 169.2 | 165.7 to 172.2 | 164 | 161.4 to 167.7 | 1.032× |

Focused valid and invalid nested groups report zero bytes and allocations. Prefix and positive-limit buffers have separate faster ranges. The reused-buffer after maximum of 96.28 ns overlaps its before range; its lower median does not establish separate faster ranges. Fresh, wrong-cache, changing-key, and negative-limit ranges overlap.

## Timing limits

The initial map fallback cost is 68.09 to 69.06 ns with separate ranges. Its longer repeat is 68.90 to 68.37 ns with overlap. The initial scalar `ne` valid Check cost is 4.606 to 4.662 ns with separate ranges. Its longer repeat remains slightly higher, 4.681 to 4.706 ns, with overlap. These source-identical controls do not call the new helper. Their initial costs remain in the evidence. No cause is established for them.

All 74 path controls, 168 value-copy controls, issue-buffer controls, fixed-key controls, and map-size controls have no separate slower ranges. Higher medians above 3% remain below, including cases with overlapping ranges and high samples.

| Group and case | Before ns | After ns | Before range ns | After range ns |
| --- | ---: | ---: | --- | --- |
| structs: `UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 66.08 | 68.14 | 65.73 to 67.55 | 66.82 to 68.79 |
| paths: `MapKeyCases/TestKeys:11850:run-6/Check` | 3.029 | 3.141 | 3.009 to 3.156 | 3.042 to 3.21 |
| paths: `MapPathKeys/tilde/AllIssues` | 67.81 | 70.67 | 66.52 to 70.95 | 69.11 to 72.07 |
| copies: `MapValueCopies/large_key_rule/0/invalid_false/Check` | 4.03 | 4.186 | 3.949 to 4.132 | 3.841 to 4.721 |
| copies: `MapValueCopies/large_key_rule/0/invalid_false/AllIssues` | 2.618 | 2.707 | 2.55 to 2.725 | 2.553 to 2.918 |
| copies: `MapValueCopies/small/0/invalid_true/Check` | 4.05 | 4.195 | 3.961 to 4.205 | 4.083 to 4.367 |
| copies: `MapValueCopies/large_key_rule/1/invalid_false/Check` | 79.12 | 83.99 | 75.02 to 85.18 | 78.21 to 142.8 |
| copies: `MapValueCopies/large_key_rule/2/invalid_false/Check` | 77.56 | 83.13 | 77.02 to 78.43 | 77.72 to 84.88 |
| copies: `MapValueCopies/boundary/8/invalid_false/Validate` | 162.3 | 167.4 | 160.5 to 171.3 | 159.9 to 264.7 |
| copies: `MapValueCopies/boundary/8/invalid_false/AllIssues` | 164.3 | 184.6 | 160.8 to 184.1 | 164.2 to 454 |
| copies: `MapValueCopies/large_key_rule/8/invalid_true/AllIssues` | 379.8 | 393.7 | 371.4 to 400.3 | 377.2 to 417 |
| copies: `MapValueCopies/small/9/invalid_false/AllIssues` | 371.5 | 383.2 | 367 to 436.5 | 360.8 to 388 |
| copies: `MapValueCopies/large_key_rule/9/invalid_true/Validate` | 316.1 | 325.7 | 309.1 to 359.4 | 280.7 to 463.1 |
| fixed: `FixedMapKeys/nil/Check` | 1.864 | 1.925 | 1.793 to 2.383 | 1.861 to 2.029 |
| fixed: `FixedMapKeys/nil/Validate` | 1.853 | 1.939 | 1.802 to 2.091 | 1.847 to 1.989 |
| sizes: `MapSizes/0/valid/Check` | 3.918 | 4.049 | 3.877 to 4.217 | 3.874 to 4.183 |

The large-key Check cases and boundary size-eight Validate/AllIssues cases have overlapping ranges and lower medians in longer repeats. The boundary AllIssues initial maximum of 454 ns remains recorded. Source-identical faster controls are not attributed to this helper.

## Evidence files

[All paired values](nested-map-path-pairs-speed-2026-10-13.json) retain every result. The [plan](nested-map-path-pairs-benchmark-plan-2026-10-13.json) records the initial groups.

- focus: [samples](bench-nested-map-path-pairs-focus-2026-10-13.txt), [medians](bench-nested-map-path-pairs-focus-2026-10-13.json), [environment](bench-nested-map-path-pairs-focus-2026-10-13.environment.json).
- buffers: [samples](bench-nested-map-path-pairs-buffers-2026-10-13.txt), [medians](bench-nested-map-path-pairs-buffers-2026-10-13.json), [environment](bench-nested-map-path-pairs-buffers-2026-10-13.environment.json).
- structs: [samples](bench-nested-map-path-pairs-structs-2026-10-13.txt), [medians](bench-nested-map-path-pairs-structs-2026-10-13.json), [environment](bench-nested-map-path-pairs-structs-2026-10-13.environment.json).
- paths: [samples](bench-nested-map-path-pairs-paths-2026-10-13.txt), [medians](bench-nested-map-path-pairs-paths-2026-10-13.json), [environment](bench-nested-map-path-pairs-paths-2026-10-13.environment.json).
- copies: [samples](bench-nested-map-path-pairs-copies-2026-10-13.txt), [medians](bench-nested-map-path-pairs-copies-2026-10-13.json), [environment](bench-nested-map-path-pairs-copies-2026-10-13.environment.json).
- index-buffers: [samples](bench-nested-map-path-pairs-index-buffers-2026-10-13.txt), [medians](bench-nested-map-path-pairs-index-buffers-2026-10-13.json), [environment](bench-nested-map-path-pairs-index-buffers-2026-10-13.environment.json).
- map-buffers: [samples](bench-nested-map-path-pairs-map-buffers-2026-10-13.txt), [medians](bench-nested-map-path-pairs-map-buffers-2026-10-13.json), [environment](bench-nested-map-path-pairs-map-buffers-2026-10-13.environment.json).
- fixed: [samples](bench-nested-map-path-pairs-fixed-2026-10-13.txt), [medians](bench-nested-map-path-pairs-fixed-2026-10-13.json), [environment](bench-nested-map-path-pairs-fixed-2026-10-13.environment.json).
- rules: [samples](bench-nested-map-path-pairs-rules-2026-10-13.txt), [medians](bench-nested-map-path-pairs-rules-2026-10-13.json), [environment](bench-nested-map-path-pairs-rules-2026-10-13.environment.json).
- sizes: [samples](bench-nested-map-path-pairs-sizes-2026-10-13.txt), [medians](bench-nested-map-path-pairs-sizes-2026-10-13.json), [environment](bench-nested-map-path-pairs-sizes-2026-10-13.environment.json).
- fallback-repeat: [samples](bench-nested-map-path-pairs-fallback-repeat-2026-10-13.txt), [medians](bench-nested-map-path-pairs-fallback-repeat-2026-10-13.json), [environment](bench-nested-map-path-pairs-fallback-repeat-2026-10-13.environment.json).
- ne-repeat: [samples](bench-nested-map-path-pairs-ne-repeat-2026-10-13.txt), [medians](bench-nested-map-path-pairs-ne-repeat-2026-10-13.json), [environment](bench-nested-map-path-pairs-ne-repeat-2026-10-13.environment.json).
- empty-struct-repeat: [samples](bench-nested-map-path-pairs-empty-struct-repeat-2026-10-13.txt), [medians](bench-nested-map-path-pairs-empty-struct-repeat-2026-10-13.json), [environment](bench-nested-map-path-pairs-empty-struct-repeat-2026-10-13.environment.json).
- large-copy-repeat: [samples](bench-nested-map-path-pairs-large-copy-repeat-2026-10-13.txt), [medians](bench-nested-map-path-pairs-large-copy-repeat-2026-10-13.json), [environment](bench-nested-map-path-pairs-large-copy-repeat-2026-10-13.environment.json).
- boundary-repeat: [samples](bench-nested-map-path-pairs-boundary-repeat-2026-10-13.txt), [medians](bench-nested-map-path-pairs-boundary-repeat-2026-10-13.json), [environment](bench-nested-map-path-pairs-boundary-repeat-2026-10-13.environment.json).


## Full matrix

Invalid nested complete diagnostics is 84.56 ns in this full run, range 81.57 to 88.02 ns, with zero reported bytes and allocations. This is a current matrix value; the paired runs support the change's speed claim.

The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians. All 371 input groups match PR #19. The builder verifies source hashes, captured records, coverage profiles, and the pinned upstream module. All 1,685 captured records and the existing acceptance and issue difference lists remain unchanged. Runtime coverage is 754/771 statements, or 97.80%, with the same 17 uncovered statements. Valid mixed map-key complete diagnostics is 14.77 ns, with zero bytes and allocations. Its range is 14.61 to 14.9 ns. Invalid is 91.04 ns, range 87.32 to 101.4 ns, with 8 reported bytes and 0 reported allocations. Mixed-input allocation counts use integer rounding. Some invalid input calls still allocate. See [full samples](bench-upstream-nested-map-path-pairs-2026-10-13.txt), [medians](bench-upstream-nested-map-path-pairs-2026-10-13.json), and [environment](bench-upstream-nested-map-path-pairs-2026-10-13.environment.json).

| Next slowest case | Velo ns | Bytes | Allocations | Range ns |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 91.04 | 8 | 0 | 87.32 to 101.4 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 84.56 | 0 | 0 | 81.57 to 88.02 |
| `BenchmarkUpstreamStructs/TestMapDiveValidation/invalid/AllIssues/Velo` | 81.69 | 10 | 0 | 81.18 to 84.75 |
| `BenchmarkUpstreamMaps/dive/invalid/AllIssues/Velo` | 78.35 | 16 | 0 | 76.63 to 80.39 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 68.96 | 16 | 1 | 67.61 to 69.75 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 66.63 | 0 | 0 | 65.52 to 67.2 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 66.35 | 0 | 0 | 66.1 to 67.95 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 59.25 | 0 | 0 | 57.21 to 59.4 |

These medians select the next profile target. Full-matrix medians are not a second before-and-after comparison. The paired runs establish separate faster ranges for invalid nested diagnostics. Valid nested ranges overlap. All longer control repeats overlap. The earlier higher medians, initial separate costs, and high samples remain timing limits.
