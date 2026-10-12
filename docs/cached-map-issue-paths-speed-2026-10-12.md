# Cached nested map issue paths

Candidate abe5868 starts at PR #14, commit 8378d63. Generated AppendIssues reuses an identical full path from the next unused destination slot. It applies to paths with at least two dynamic map keys, without slice indices or an existing map-entry path cache. Keys are escaped once. A fresh buffer skips the cache check. A miss uses the original concatenation. Existing entries and issue limits retain their contract. Check and Validate retain their source.

The target two-second run improves invalid nested diagnostics from 149 to 93.91 ns, or 1.587×, with separate ranges. The wider struct run confirms 128.8 to 89.35 ns, or 1.442×, with separate ranges. Both remove one 32-byte allocation. Before medians vary between these runs. Valid ranges overlap. The buffer controls confirm clear gains for reused destinations, caller prefixes, and positive limits.

| Case | Before ns | After ns | Before / after | Range result | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 149 | 93.91 | 1.587× | gain | 1 / 0 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 74.28 | 76.1 | 0.976× | overlap | 0 / 0 |
| `BenchmarkNestedIssueBuffers/reused` | 117.3 | 82.64 | 1.419× | gain | 1 / 0 |
| `BenchmarkNestedIssueBuffers/fresh` | 134.7 | 133.6 | 1.008× | overlap | 2 / 2 |
| `BenchmarkNestedIssueBuffers/wrong_cache` | 119.4 | 121.6 | 0.982× | overlap | 1 / 1 |
| `BenchmarkNestedIssueBuffers/changing_keys` | 119.3 | 122.4 | 0.975× | overlap | 1 / 1 |
| `BenchmarkNestedIssueBuffers/prefix` | 122.8 | 83.68 | 1.467× | gain | 1 / 0 |
| `BenchmarkNestedIssueBuffers/limit` | 114.1 | 77.69 | 1.469× | gain | 1 / 0 |
| `BenchmarkNestedIssueBuffers/negative_limit` | 3.167 | 3.101 | 1.021× | overlap | 0 / 0 |

Wrong-cache and alternating-key buffer medians are 1.8% and 2.6% higher, with overlapping ranges. Fresh buffers have overlapping ranges and unchanged allocations. These controls no longer show the join trial's 33% and 25% costs. The original trial remains in [its report](reused-map-issue-paths-join-trial-2026-10-12.md).

Empty LargeMap Validate is slower in both the initial control and its two-second repeat. The repeat is 2.565 to 2.809 ns, a 9.5% cost, with separate ranges. Empty LargeKeyMap AllIssues is 2.545 to 2.642 ns initially with separate ranges, and 2.545 to 2.661 ns in the repeat with overlapping ranges. Its higher median remains a limit. The entire map-value generated file is byte-identical to PR #14. LargeMap Validate has identical normalized instructions after address relocation operands are masked. Its address differs. The timing cause is unproved. Keep these costs in the result. See [assembly and source evidence](cached-map-issue-paths-empty-control-2026-10-12.json), [before assembly](cached-map-issue-paths-empty-control-before-2026-10-12.asm), and [after assembly](cached-map-issue-paths-empty-control-after-2026-10-12.asm).

All four modules pass generation, tests, race tests, and vet. Importer and generated-source checks pass. Mode, map, time, ordered-entry, and cache-path fuzzing pass. All 1,685 case records are byte-identical. All 1,204 native Check and Validate bodies are source-identical. Tests cover fresh and reused buffers, wrong cached paths, changed keys, caller prefixes, limits, escaped keys, invalid UTF-8, and untouched destination storage. Runtime coverage is 724/741 statements, or 97.71%. The new helper's 11 statements are covered. See [checks](cached-map-issue-paths-checks-2026-10-12.txt), [case evidence](cached-map-issue-paths-case-evidence-2026-10-12.json), and [plan](cached-map-issue-paths-plan-2026-10-12.md).

Timing uses sealed binaries and five alternating serial rounds with GOMAXPROCS=1. Source hashes match the candidate. Correctness and profiles finish before timing. The workstation is not CPU pinned. The run contains 335 pairs, 670 medians, and 3,350 samples. The only byte and allocation changes are the expected path allocation gains. The full [coverage and speed matrix](upstream-matrix.md) is updated. All 7,680 samples produce 1,536 medians, and all 371 input groups match PR #14. The builder verifies source hashes, case records, coverage profiles, and the pinned upstream module. Invalid nested complete diagnostics is 90.26 ns with zero bytes and allocations. Valid is 69.68 ns. Coverage is 724/741 runtime statements, or 97.71%. All 1,685 case records remain unchanged. See [full samples](bench-upstream-cached-map-issue-paths-2026-10-12.txt), [medians](bench-upstream-cached-map-issue-paths-2026-10-12.json), and [environment](bench-upstream-cached-map-issue-paths-2026-10-12.environment.json).

Interface complete diagnostics is now slowest at 128.4 ns, then Keys at 111.8 ns. The interface median is higher than PR #14's 117.7 ns. Its method source is unchanged. Its paired struct control is 124.4 to 130.1 ns, with overlapping ranges. Its full-run range is wide, 117.8–176.3 ns. Keep the higher median and range as limits on this run. The cause of the spread is unproved.

The separate [baseline CPU profile](cached-map-issue-paths-baseline-profile-2026-10-12.txt) attributes 21.20% cumulative time to path concatenation and 2.65% flat time to rune counting. It selects the work. Profile samples are not timing evidence.

## Paired evidence

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-cached-map-issue-paths-focus-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-focus-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-focus-2026-10-12.environment.json) |
| buffers | 7 | [Samples](bench-cached-map-issue-paths-buffers-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-buffers-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-buffers-2026-10-12.environment.json) |
| fixed | 18 | [Samples](bench-cached-map-issue-paths-fixed-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-fixed-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-fixed-2026-10-12.environment.json) |
| structs | 22 | [Samples](bench-cached-map-issue-paths-structs-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-structs-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-structs-2026-10-12.environment.json) |
| rules | 8 | [Samples](bench-cached-map-issue-paths-rules-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-rules-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-rules-2026-10-12.environment.json) |
| copies | 168 | [Samples](bench-cached-map-issue-paths-copies-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-copies-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-copies-2026-10-12.environment.json) |
| sizes | 32 | [Samples](bench-cached-map-issue-paths-sizes-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-sizes-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-sizes-2026-10-12.environment.json) |
| paths | 74 | [Samples](bench-cached-map-issue-paths-paths-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-paths-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-paths-2026-10-12.environment.json) |
| empty-repeat | 4 | [Samples](bench-cached-map-issue-paths-empty-repeat-2026-10-12.txt) | [Medians](bench-cached-map-issue-paths-empty-repeat-2026-10-12.json) | [Environment](bench-cached-map-issue-paths-empty-repeat-2026-10-12.environment.json) |
