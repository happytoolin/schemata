# Fixed-key singleton map diagnostics

Commits ab3f348 and cdf2a6c start at PR #17, commit c71e2e8. Generated Validate and AppendIssues use FixedKeyMapEntries for small-value maps with one exact eq key rule. A matching singleton map uses a direct lookup. Missing keys, larger maps, and other rules retain the existing sorted iterator. Key and value assertions still run. Check, key-only, bool, and large-value traversal retain their source. One shared helper avoids duplicate generated validation bodies.

CachedIssuePath matches fragments at a byte offset and requires complete byte consumption. It checks the remaining length before each slice comparison. It preserves exact bytes, invalid UTF-8, empty fragments, capacity checks, misses, and destination storage. Compiler cost falls from 100 to 66, so the helper can inline. The separate baseline profile attributes 9.69% cumulative samples to cache matching. The profile selects this work; it is not timing evidence. The preliminary matcher-only runs remain in cached-path-offset-match-preliminary-2026-10-13.json.

The two-second valid mixed map-key case improves 59.42 to 15.00 ns, or 3.961×, with separate ranges. The broader run confirms 58.92 to 14.86 ns, or 3.965×. Allocations remain zero. Invalid mixed map keys are 100.5 to 99.54 ns in the focus run and 97.96 to 98.4 ns in the broader run. Both ranges overlap. This change does not establish an invalid mixed-case gain.

| Focus case | Before ns | After ns | Ratio | Ranges before / after ns |
| --- | ---: | ---: | ---: | --- |
| Map keys, valid | 59.42 | 15.00 | 3.961× | 57.85–64.80 / 14.84–15.09 |
| Map keys, invalid | 100.5 | 99.54 | 1.010× | 98.26–135.7 / 98.14–102.2 |
| Nested maps, invalid | 88.32 | 88.74 | 0.995× | 85.14–95.40 / 85.35–94.13 |
| Nested maps, valid | 68.86 | 68.76 | 1.001× | 67.60–99.57 / 67.21–75.08 |

Individual matching map-key cases improve 51.64 to 11.61 ns (4.448×), 26.44 to 7.205 ns (3.670×), and 25.71 to 4.435 ns (5.797×), with separate ranges. The reused map-key buffer improves 92.63 to 89.65 ns (1.033×). Other buffer controls overlap, including changed keys, wrong paths, fresh storage, caller prefixes, limits, and full capacity. Nested fresh storage has a higher median, 129 to 133.1 ns, with overlapping ranges. Keep it as a limit.

The broader nested valid median improves 68.89 to 67.86 ns with separate ranges. The longer focus run overlaps. Do not claim a clear mixed nested-map gain. The source-identical nested-empty Check control also has a separate gain; do not attribute it to these diagnostic changes.

The length-only TestKeys:11850:run-5 AllIssues control initially is 1.867 to 1.958 ns, with separate slower ranges. Its two-second repeat is 1.911 to 1.917 ns, with overlapping ranges. The key-only run-6 control initially is 3.241 to 3.475 ns and repeats at 3.252 to 3.427 ns, both with overlapping ranges. Keep both higher medians. Their generated method source is unchanged. No timing cause is established.

The 168 value-copy pairs all overlap. The large_key_rule size-one valid controls have higher initial medians: Check 78.12 to 86.86 ns, Validate 74.13 to 78.13 ns, and AllIssues 47.75 to 51.04 ns. After ranges are wide. The one-second repeats are 85.27 to 85.29 ns, 79.38 to 75.49 ns, and 48.82 to 49.1 ns, all overlapping. Preserve the initial higher medians and outliers. Fixed-key, rule, and map-size controls have no separate slower ranges. Allocation counts remain unchanged across the paired runs.

Generation, tests, race checks, and vet pass in all four modules. Importer, generated-source, and six fuzz checks pass. All 1,685 captured records remain byte-identical. All 666 generated Check methods retain baseline source. Only iterator selection changes in the two affected generated files. Root ordering and consumer-stop tests cover zero through 64 entries, matching and missing keys, signed and named keys, pointer values, and large copied values. Arbitrary-byte fuzzing checks path matching and ordered map traversal. Runtime coverage is 738/755 statements, or 97.75%, with the same 17 uncovered statements. See [checks](fixed-key-map-entries-checks-2026-10-13.txt), [case evidence](fixed-key-map-entries-case-evidence-2026-10-13.json), and [plan](fixed-key-map-entries-plan-2026-10-13.md).

Timing uses sealed binaries, the same benchmark source, five alternating serial rounds, and GOMAXPROCS=1. Correctness and profiling finish before timing. Source hashes match every timing group. The workstation is not CPU pinned. Keep all higher medians, separate costs, and wider ranges. See [the compact summary](fixed-key-map-entries-speed-2026-10-13.json).

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 4 | [Samples](bench-fixed-key-map-entries-focus-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-focus-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-focus-2026-10-13.environment.json) |
| buffers | 23 | [Samples](bench-fixed-key-map-entries-buffers-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-buffers-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-buffers-2026-10-13.environment.json) |
| structs | 22 | [Samples](bench-fixed-key-map-entries-structs-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-structs-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-structs-2026-10-13.environment.json) |
| rules | 8 | [Samples](bench-fixed-key-map-entries-rules-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-rules-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-rules-2026-10-13.environment.json) |
| fixed | 18 | [Samples](bench-fixed-key-map-entries-fixed-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-fixed-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-fixed-2026-10-13.environment.json) |
| sizes | 32 | [Samples](bench-fixed-key-map-entries-sizes-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-sizes-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-sizes-2026-10-13.environment.json) |
| paths | 74 | [Samples](bench-fixed-key-map-entries-paths-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-paths-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-paths-2026-10-13.environment.json) |
| copies | 168 | [Samples](bench-fixed-key-map-entries-copies-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-copies-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-copies-2026-10-13.environment.json) |
| length-repeat | 2 | [Samples](bench-fixed-key-map-entries-length-repeat-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-length-repeat-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-length-repeat-2026-10-13.environment.json) |
| large-repeat | 3 | [Samples](bench-fixed-key-map-entries-large-repeat-2026-10-13.txt) | [Medians](bench-fixed-key-map-entries-large-repeat-2026-10-13.json) | [Environment](bench-fixed-key-map-entries-large-repeat-2026-10-13.environment.json) |

The final paired evidence contains 354 pairs, 708 medians, and 3540 samples. The full matrix is rebuilt separately.

## Full matrix

The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians. All 371 input groups match PR #17. The builder verifies source hashes, captured records, coverage profiles, and the pinned upstream module. All 1,685 captured records and the existing acceptance and issue difference lists remain unchanged. Runtime coverage is 738/755 statements, or 97.75%, with the same 17 uncovered statements. Valid mixed map-key complete diagnostics is 14.83 ns, with zero bytes and allocations. Its range is 14.72 to 15.26 ns. Invalid is 97.36 ns, range 96.87 to 102.9 ns, with 13 reported bytes and 0 reported allocations. Mixed-input allocation counts use integer rounding. Some invalid input calls still allocate. See [full samples](bench-upstream-fixed-key-map-entries-2026-10-13.txt), [medians](bench-upstream-fixed-key-map-entries-2026-10-13.json), and [environment](bench-upstream-fixed-key-map-entries-2026-10-13.environment.json).

| Next slowest case | Velo ns | Bytes | Allocations | Range ns |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 97.36 | 13 | 0 | 96.87 to 102.9 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 87.49 | 0 | 0 | 85.07 to 90.13 |
| `BenchmarkUpstreamStructs/TestMapDiveValidation/invalid/AllIssues/Velo` | 80.78 | 10 | 0 | 80.11 to 84.44 |
| `BenchmarkUpstreamMaps/dive/invalid/AllIssues/Velo` | 80.07 | 16 | 0 | 77.45 to 126.8 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 68.16 | 0 | 0 | 66.11 to 68.88 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 67.34 | 16 | 1 | 65.12 to 71.08 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 66.06 | 0 | 0 | 64.88 to 67.07 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 59.97 | 0 | 0 | 58.37 to 64.67 |

These medians select the next profile target. Full-matrix medians are not a second before-and-after comparison. The paired runs establish the matching singleton gain. Invalid mixed map keys and nested maps remain timing limits.
