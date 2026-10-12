# Single-key path matching

Keep this change. Both four-second invalid mixed map-key repeats have separate faster ranges. They improve from 93.13 to 91.29 ns and from 93.27 to 91.25 ns, ratios of 1.020× and 1.022×. The initial and broader mixed runs overlap. The caller-prefix repeat improves from 92.04 to 87.45 ns with separate ranges. Valid mixed ranges overlap.

`CachedIssuePathKey` matches an escaped prefix and key directly. The generator selects it only for one dynamic map key and two fragments. The normal and adjacent cache probes use the same selected helper. Cache misses keep the original concatenation. Other shapes keep their current helpers. Existing runtime function bodies, map traversal, acceptance, and issue order are unchanged.

## Correctness

Generation, tests, race checks, and vet pass in all four modules. Importer and generator checks pass. Six fuzz runs pass. All 1,685 captured records and 1,300 affected Check/Validate methods are byte-identical. The generator emits 103 key-matcher calls. Runtime coverage is 760/777 statements, or 97.81%, with the same 17 uncovered statements. Native tests cover empty fragments, long prefixes, escaped bytes, invalid UTF-8, saved-path misses, caller prefixes, and issue limits. See [checks](single-key-path-match-checks-2026-10-13.txt), [case evidence](single-key-path-match-case-evidence-2026-10-13.json), and [profile](single-key-path-match-baseline-profile-2026-10-13.txt). Profile timings are separate from paired timing evidence.

## Paired timing

The evidence has 360 pairs and 3,600 samples. Each group uses five alternating serial rounds with `GOMAXPROCS=1`. Source and binary hashes are verified. Both binaries use the same benchmark test code. Ranges are sample minima and maxima; separate ranges are not statistical confidence intervals.

| Group and case | Before ns | Before range ns | After ns | After range ns | Before / after |
| --- | ---: | --- | ---: | --- | ---: |
| focus: `UpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 92.28 | 90.77 to 94.31 | 91.38 | 90.33 to 92.48 | 1.010× |
| focus: `UpstreamStructs/TestKeys/valid/AllIssues/Velo` | 14.53 | 14.47 to 14.88 | 14.67 | 14.45 to 14.8 | 0.990× |
| focus-repeat: `UpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 93.13 | 92.68 to 97.29 | 91.29 | 90.38 to 92.48 | 1.020× |
| buffers: `MapKeyIssueBuffers/reused` | 93.29 | 89.91 to 114.7 | 90.31 | 87.2 to 559.2 | 1.033× |
| buffers: `MapKeyIssueBuffers/fresh` | 265.3 | 232.9 to 285.8 | 259.8 | 235.2 to 908.3 | 1.021× |
| buffers: `MapKeyIssueBuffers/wrong_cache` | 159.3 | 155 to 186.5 | 167.8 | 155.5 to 219.8 | 0.949× |
| buffers: `MapKeyIssueBuffers/changing_keys` | 157.7 | 146.2 to 279 | 154.6 | 146.1 to 195.6 | 1.020× |
| buffers: `MapKeyIssueBuffers/prefix` | 93.74 | 91.78 to 161.7 | 112 | 86.72 to 162.3 | 0.837× |
| buffers: `MapKeyIssueBuffers/limit` | 47.25 | 45.76 to 52.5 | 45.13 | 44.07 to 78.37 | 1.047× |
| buffers: `MapKeyIssueBuffers/negative_limit` | 3.38 | 3.134 to 3.624 | 3.12 | 3.091 to 5.654 | 1.083× |
| buffers: `MapKeyIssueBuffers/full_capacity` | 342.1 | 238.4 to 473.2 | 241.8 | 236.2 to 628.7 | 1.415× |
| structs: `UpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 93.39 | 89.08 to 170.7 | 87.15 | 84.55 to 93.96 | 1.072× |
| structs: `UpstreamStructs/TestKeys/valid/AllIssues/Velo` | 14.79 | 14.46 to 26.78 | 14.69 | 14.45 to 23.68 | 1.007× |
| buffers-repeat: `MapKeyIssueBuffers/wrong_cache` | 157.3 | 155.8 to 160.1 | 159.2 | 157.1 to 169.2 | 0.988× |
| buffers-repeat: `MapKeyIssueBuffers/prefix` | 92.04 | 90.67 to 97.37 | 87.45 | 86.24 to 88.06 | 1.052× |
| focus-second-repeat: `UpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 93.27 | 92.7 to 94.2 | 91.25 | 91.09 to 92.07 | 1.022× |
| nil-repeat: `MapValueCopies/boundary/0/invalid_true/Validate` | 2.277 | 2.266 to 2.4 | 2.277 | 2.266 to 2.352 | 1.000× |
| large-repeat: `MapValueCopies/large/1/invalid_true/AllIssues` | 54.19 | 48.95 to 72.18 | 50.37 | 49.13 to 67.35 | 1.076× |
| nested-repeat: `NestedIssueBuffers/reused` | 80.77 | 79.01 to 84.02 | 80.2 | 79.7 to 80.64 | 1.007× |
| large-check-repeat: `MapValueCopies/large_key_rule/1/invalid_false/Check` | 81.67 | 77.65 to 95.02 | 82.79 | 77.09 to 100.9 | 0.986× |
| large-check-repeat: `MapValueCopies/large_key_rule/2/invalid_false/Check` | 79.26 | 77.96 to 121.7 | 84.34 | 78.01 to 113.3 | 0.940× |

Invalid mixed maps continue to report eight bytes and zero rounded allocations per operation. Some input calls still allocate. Valid mixed maps and reused prefix buffers report zero bytes and allocations. There is no measured allocation reduction.

## Timing limits

Three initial controls have separate slower ranges. Boundary nil Validate changes from 2.293 to 2.365 ns, then has identical 2.277 ns medians with overlap in its longer repeat. Large singleton AllIssues changes from 47.65 to 48.77 ns, then from 54.19 to 50.37 ns with overlap. Both generated method bodies are unchanged. Nested reused buffers change from 80.36 to 82.23 ns, then from 80.77 to 80.20 ns with overlap. The nested method has a changed outer key-error call site; the new helper is not executed for this nonempty-key input. The initial costs remain in the evidence. No cause is established for them.

Wrong-cache buffers have higher medians in both runs, with overlapping ranges. Large-key Check at sizes one and two also retains higher medians in the longer repeat. Their Check source is unchanged. These results limit a broad speed claim. All 74 path controls, fixed-key controls, scalar controls, map-size controls, and index-buffer controls have no separate slower ranges.

Initial after maxima include 559.2 ns for reused buffers, 908.3 ns for fresh buffers, and 159.7 ns for nested reused buffers. All remain recorded. Higher medians above 3% appear below. Source-identical faster controls are not attributed to the new helper.

| Group and case | Before ns | After ns | Before range ns | After range ns |
| --- | ---: | ---: | --- | --- |
| buffers: `MapKeyIssueBuffers/wrong_cache` | 159.3 | 167.8 | 155 to 186.5 | 155.5 to 219.8 |
| buffers: `MapKeyIssueBuffers/prefix` | 93.74 | 112 | 91.78 to 161.7 | 86.72 to 162.3 |
| structs: `UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 58.76 | 60.62 | 58.36 to 62.22 | 59.08 to 77.01 |
| paths: `MapKeyCases/TestKeys:11831:run-6/AllIssues` | 2.6 | 2.685 | 2.553 to 2.628 | 2.531 to 2.72 |
| paths: `MapKeyCases/TestKeys:11850:run-2/AllIssues` | 6.98 | 7.282 | 6.913 to 7.248 | 7.131 to 7.586 |
| copies: `MapValueCopies/boundary/0/invalid_false/Check` | 3.935 | 4.068 | 3.783 to 3.941 | 3.898 to 4.28 |
| copies: `MapValueCopies/large/0/invalid_false/Check` | 3.888 | 4.096 | 3.831 to 3.996 | 3.97 to 5.01 |
| copies: `MapValueCopies/small/0/invalid_true/Check` | 3.932 | 4.096 | 3.869 to 4.079 | 3.944 to 4.645 |
| copies: `MapValueCopies/boundary/0/invalid_true/Validate` | 2.293 | 2.365 | 2.254 to 2.316 | 2.332 to 2.447 |
| copies: `MapValueCopies/large/0/invalid_true/Check` | 3.944 | 4.063 | 3.869 to 4.056 | 3.968 to 4.2 |
| copies: `MapValueCopies/large_key_rule/0/invalid_true/Check` | 3.908 | 4.041 | 3.79 to 4.077 | 3.981 to 4.665 |
| copies: `MapValueCopies/small/1/invalid_false/Validate` | 25.7 | 26.54 | 24.86 to 26.31 | 25.73 to 26.77 |
| copies: `MapValueCopies/large_key_rule/1/invalid_false/Check` | 79.13 | 85.18 | 76.92 to 83.26 | 77.81 to 86.96 |
| copies: `MapValueCopies/boundary/1/invalid_true/Check` | 23.97 | 24.84 | 23 to 24.93 | 24.57 to 25.53 |
| copies: `MapValueCopies/boundary/1/invalid_true/Validate` | 75.45 | 77.77 | 73.06 to 78.48 | 75.11 to 81.58 |
| copies: `MapValueCopies/large_key_rule/1/invalid_true/Validate` | 72.35 | 75.8 | 71.2 to 76.5 | 73.61 to 78.59 |
| copies: `MapValueCopies/large_key_rule/2/invalid_false/Check` | 78.98 | 84.76 | 77.5 to 84.19 | 78.15 to 87.86 |
| copies: `MapValueCopies/boundary/2/invalid_true/Check` | 23.8 | 24.55 | 23.67 to 24.71 | 23.78 to 24.79 |
| copies: `MapValueCopies/boundary/2/invalid_true/AllIssues` | 62.64 | 64.52 | 62.16 to 63.14 | 61.16 to 65.17 |
| copies: `MapValueCopies/large/3/invalid_true/Check` | 23.15 | 23.93 | 22.91 to 23.87 | 23.22 to 24.34 |
| copies: `MapValueCopies/large/8/invalid_false/Validate` | 166.8 | 173.4 | 164.1 to 178.6 | 158.9 to 177.9 |
| copies: `MapValueCopies/small/9/invalid_false/AllIssues` | 371.6 | 383.4 | 363.2 to 379.6 | 364.5 to 403.2 |
| copies: `MapValueCopies/small/64/invalid_false/Check` | 460.5 | 476.7 | 442.6 to 484 | 465 to 490.9 |
| copies: `MapValueCopies/large/64/invalid_false/Check` | 450.9 | 465.1 | 444.5 to 494.7 | 449.6 to 467.9 |
| fixed: `FixedMapKeys/nil/Validate` | 1.835 | 1.974 | 1.797 to 1.949 | 1.821 to 1.993 |
| fixed: `FixedMapKeys/three_keys/Check` | 1.79 | 1.931 | 1.764 to 2.362 | 1.783 to 2.367 |
| sizes: `MapSizes/8/valid/Check` | 48.11 | 50.03 | 46.79 to 54.1 | 47.02 to 53.86 |
| large-check-repeat: `MapValueCopies/large_key_rule/2/invalid_false/Check` | 79.26 | 84.34 | 77.96 to 121.7 | 78.01 to 113.3 |

## Evidence files

[All paired values](single-key-path-match-speed-2026-10-13.json) retain every result. The [plan](single-key-path-match-benchmark-plan-2026-10-13.json) records the initial and broad groups.

- focus: [samples](bench-single-key-path-match-focus-2026-10-13.txt), [medians](bench-single-key-path-match-focus-2026-10-13.json), [environment](bench-single-key-path-match-focus-2026-10-13.environment.json).
- focus-repeat: [samples](bench-single-key-path-match-focus-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-focus-repeat-2026-10-13.json), [environment](bench-single-key-path-match-focus-repeat-2026-10-13.environment.json).
- buffers: [samples](bench-single-key-path-match-buffers-2026-10-13.txt), [medians](bench-single-key-path-match-buffers-2026-10-13.json), [environment](bench-single-key-path-match-buffers-2026-10-13.environment.json).
- structs: [samples](bench-single-key-path-match-structs-2026-10-13.txt), [medians](bench-single-key-path-match-structs-2026-10-13.json), [environment](bench-single-key-path-match-structs-2026-10-13.environment.json).
- buffers-repeat: [samples](bench-single-key-path-match-buffers-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-buffers-repeat-2026-10-13.json), [environment](bench-single-key-path-match-buffers-repeat-2026-10-13.environment.json).
- focus-second-repeat: [samples](bench-single-key-path-match-focus-second-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-focus-second-repeat-2026-10-13.json), [environment](bench-single-key-path-match-focus-second-repeat-2026-10-13.environment.json).
- paths: [samples](bench-single-key-path-match-paths-2026-10-13.txt), [medians](bench-single-key-path-match-paths-2026-10-13.json), [environment](bench-single-key-path-match-paths-2026-10-13.environment.json).
- copies: [samples](bench-single-key-path-match-copies-2026-10-13.txt), [medians](bench-single-key-path-match-copies-2026-10-13.json), [environment](bench-single-key-path-match-copies-2026-10-13.environment.json).
- fixed: [samples](bench-single-key-path-match-fixed-2026-10-13.txt), [medians](bench-single-key-path-match-fixed-2026-10-13.json), [environment](bench-single-key-path-match-fixed-2026-10-13.environment.json).
- rules: [samples](bench-single-key-path-match-rules-2026-10-13.txt), [medians](bench-single-key-path-match-rules-2026-10-13.json), [environment](bench-single-key-path-match-rules-2026-10-13.environment.json).
- sizes: [samples](bench-single-key-path-match-sizes-2026-10-13.txt), [medians](bench-single-key-path-match-sizes-2026-10-13.json), [environment](bench-single-key-path-match-sizes-2026-10-13.environment.json).
- nested-buffers: [samples](bench-single-key-path-match-nested-buffers-2026-10-13.txt), [medians](bench-single-key-path-match-nested-buffers-2026-10-13.json), [environment](bench-single-key-path-match-nested-buffers-2026-10-13.environment.json).
- index-buffers: [samples](bench-single-key-path-match-index-buffers-2026-10-13.txt), [medians](bench-single-key-path-match-index-buffers-2026-10-13.json), [environment](bench-single-key-path-match-index-buffers-2026-10-13.environment.json).
- nil-repeat: [samples](bench-single-key-path-match-nil-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-nil-repeat-2026-10-13.json), [environment](bench-single-key-path-match-nil-repeat-2026-10-13.environment.json).
- large-repeat: [samples](bench-single-key-path-match-large-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-large-repeat-2026-10-13.json), [environment](bench-single-key-path-match-large-repeat-2026-10-13.environment.json).
- nested-repeat: [samples](bench-single-key-path-match-nested-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-nested-repeat-2026-10-13.json), [environment](bench-single-key-path-match-nested-repeat-2026-10-13.environment.json).
- large-check-repeat: [samples](bench-single-key-path-match-large-check-repeat-2026-10-13.txt), [medians](bench-single-key-path-match-large-check-repeat-2026-10-13.json), [environment](bench-single-key-path-match-large-check-repeat-2026-10-13.environment.json).


## Full matrix

The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians. All 371 input groups match PR #20. The builder verifies source hashes, captured records, coverage profiles, and the pinned upstream module. All 1,685 captured records and the existing acceptance and issue difference lists remain unchanged. Runtime coverage is 760/777 statements, or 97.81%, with the same 17 uncovered statements. Valid mixed map-key complete diagnostics is 14.66 ns, with zero bytes and allocations. Its range is 14.58 to 15.01 ns. Invalid is 86.31 ns, range 85.12 to 88.28 ns, with 8 reported bytes and 0 reported allocations. Mixed-input allocation counts use integer rounding. Some invalid input calls still allocate. See [full samples](bench-upstream-single-key-path-match-2026-10-13.txt), [medians](bench-upstream-single-key-path-match-2026-10-13.json), and [environment](bench-upstream-single-key-path-match-2026-10-13.environment.json).

| Next slowest case | Velo ns | Bytes | Allocations | Range ns |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 86.31 | 8 | 0 | 85.12 to 88.28 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 83.32 | 0 | 0 | 81.44 to 91.72 |
| `BenchmarkUpstreamStructs/TestMapDiveValidation/invalid/AllIssues/Velo` | 80.59 | 10 | 0 | 79.14 to 82.68 |
| `BenchmarkUpstreamMaps/dive/invalid/AllIssues/Velo` | 79.01 | 16 | 0 | 76.81 to 87.01 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 67.66 | 0 | 0 | 65.64 to 68.74 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 67.56 | 16 | 1 | 66.77 to 70.43 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 64.26 | 0 | 0 | 63.88 to 65.61 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 60.03 | 0 | 0 | 58.93 to 67.98 |

These medians select the next profile target. Full-matrix medians are not a second before-and-after comparison. Both long paired repeats establish separate faster ranges for invalid mixed map-key diagnostics. Initial and broader mixed ranges overlap. Valid mixed ranges overlap. The prefix repeat has separate faster ranges. All longer control repeats overlap. Some repeated higher medians remain. The earlier higher medians, initial separate costs, and high samples remain timing limits.
