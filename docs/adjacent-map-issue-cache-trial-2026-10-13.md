# Adjacent map path cache trial

Candidate d1ebc40 starts at PR #18, commit 5072dbd. Shared key/value issue paths with one dynamic map key probe the adjacent unused slot after a miss in the current slot. Exact full length and fragment checks preserve path bytes. Runtime source and all Check and Validate methods remain unchanged.

The two-second invalid mixed map-key run improves 98.95 to 93.51 ns (1.058×), with separate ranges. Reported bytes fall from 13 to 8. Reported allocations remain zero after integer rounding across inputs. Some calls still allocate. The broader median is 99.05 to 93.48 ns, with overlapping ranges and an after outlier of 114.9 ns. Valid input overlaps in both runs.

Changed-key buffer medians rise in both runs: 149.4 to 156.2 ns initially and 155.4 to 161.9 ns in the two-second repeat. Both ranges overlap. The repeat before range is wide, 151.1 to 232 ns. Allocation counts stay unchanged. Other buffer controls overlap. Keep the higher caller-prefix and full-capacity medians and outliers in the raw evidence.

Six individual Check controls have separate slower ranges. Their method source is unchanged. The changed-key buffer and these Check controls do not establish the same timing cause. The value-copy boundary size-zero invalid Validate control is 2.303 to 2.39 ns, with separate slower ranges. Its source is also unchanged. All initial separate costs and higher medians remain in the compact summary. The refined trial will repeat these controls. Do not call these differences noise or attribute them without evidence.

All four module generation, tests, race checks, vet, importer, and fuzz checks pass. All 1,685 captured records remain byte-identical. All 1,286 Check and Validate methods in the two affected generated files retain PR #18 source. Runtime source and its 738/755 statement coverage retain the baseline. Native tests check escaped keys, invalid UTF-8, prefix preservation, zero through three spare slots, cache misses, and unchanged adjacent storage after a positive limit. Both timing binaries use the same updated native test source. Generation changes finish before timing.

Refine the probe to require a length mismatch in the current slot. This selects displaced paths and skips same-length text mismatches. Preserve the original trial. No canonical matrix update or PR is made for this version.

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-adjacent-map-issue-cache-focus-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-focus-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-focus-2026-10-13.environment.json) |
| buffers | 8 | [Samples](bench-adjacent-map-issue-cache-buffers-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-buffers-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-buffers-2026-10-13.environment.json) |
| changing-repeat | 1 | [Samples](bench-adjacent-map-issue-cache-changing-repeat-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-changing-repeat-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-changing-repeat-2026-10-13.environment.json) |
| structs | 22 | [Samples](bench-adjacent-map-issue-cache-structs-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-structs-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-structs-2026-10-13.environment.json) |
| paths | 74 | [Samples](bench-adjacent-map-issue-cache-paths-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-paths-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-paths-2026-10-13.environment.json) |
| copies | 168 | [Samples](bench-adjacent-map-issue-cache-copies-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-copies-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-copies-2026-10-13.environment.json) |
| prior-buffers | 15 | [Samples](bench-adjacent-map-issue-cache-prior-buffers-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-prior-buffers-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-prior-buffers-2026-10-13.environment.json) |
| fixed | 18 | [Samples](bench-adjacent-map-issue-cache-fixed-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-fixed-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-fixed-2026-10-13.environment.json) |
| rules | 8 | [Samples](bench-adjacent-map-issue-cache-rules-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-rules-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-rules-2026-10-13.environment.json) |
| sizes | 32 | [Samples](bench-adjacent-map-issue-cache-sizes-2026-10-13.txt) | [Medians](bench-adjacent-map-issue-cache-sizes-2026-10-13.json) | [Environment](bench-adjacent-map-issue-cache-sizes-2026-10-13.environment.json) |

The trial contains 348 pairs and 3480 samples. Five alternating serial rounds use GOMAXPROCS=1. Source hashes match every group. The workstation is not CPU pinned. See [checks](adjacent-map-issue-cache-checks-2026-10-13.txt), [case evidence](adjacent-map-issue-cache-case-evidence-2026-10-13.json), and [summary](adjacent-map-issue-cache-trial-2026-10-13.json).
