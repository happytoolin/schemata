# Map key cache trial

Candidate 3dc9200 starts at PR #16, commit 9406aba. The broader struct run improves TestKeys invalid AllIssues from 112.4 to 98.99 ns, or 1.135×, with separate ranges. Its reported bytes fall from 26 to 13. The aggregate benchmark reports zero allocations after integer rounding; this is not zero allocation for every call. The two-second focus run is 124.6 to 101.3 ns, with overlapping ranges.

The fixed reused-buffer fixture improves 155.5 to 94.92 ns, or 1.638×, with separate ranges. It removes two allocations and 40 bytes. Caller-prefix and positive-limit controls also have separate gains. Fresh, wrong-cache, changing-key, and full-capacity ranges overlap. MapNestedEmptyStructs and MapStructWithKeyAndValueValidation invalid diagnostics improve 1.419× and 1.405×, removing one allocation. Map value-copy controls have 28 separate gains, 30 allocation or byte reductions, and no separate slower range.

MapStructFallbackWithKeysOnly invalid diagnostics initially cost 68.66 to 74.64 ns, or 8.7%, with separate ranges. Its two-second repeat is 68.54 to 72.32 ns, or 5.5%, with overlapping ranges. The inputs alternate between /Data/toolong and /Data/ok/Value. The next-slot paths have different lengths, so both cache probes miss. Preserve the cost and revise routing to skip the helper when a single-key path length cannot match.

The source-identical nil-map Validate control initially costs 1.843 to 2.157 ns with separate ranges. Its repeat is 1.864 to 1.991 ns, with overlapping ranges. Its higher median remains a limit. The timing cause is unproved.

All four module checks and fuzzing pass. All 1,685 captured records remain byte-identical. All 1,300 Check and Validate methods in affected generated files retain source. Runtime source is unchanged, with coverage 730/747 statements. Supplemental native tests cover long keys and changed values. The canonical matrix remains at PR #16 for this trial.

The run contains 334 pairs, 668 medians, and 3340 samples. Sealed binaries use the same benchmark harness and five alternating serial rounds. Correctness and profiles finish before timing. The workstation is not CPU pinned. All source hashes match the candidate. See [checks](cached-map-key-paths-checks-2026-10-12.txt), [buffer checks](cached-map-key-paths-buffer-checks-2026-10-12.txt), [case evidence](cached-map-key-paths-case-evidence-2026-10-12.json), and [compact trial summary](cached-map-key-paths-trial-2026-10-12.json).

| Group | Samples | Medians | Environment |
| --- | --- | --- | --- |
| focus | [Samples](bench-cached-map-key-paths-focus-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-focus-2026-10-12.json) | [Environment](bench-cached-map-key-paths-focus-2026-10-12.environment.json) |
| buffers | [Samples](bench-cached-map-key-paths-buffers-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-buffers-2026-10-12.json) | [Environment](bench-cached-map-key-paths-buffers-2026-10-12.environment.json) |
| structs | [Samples](bench-cached-map-key-paths-structs-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-structs-2026-10-12.json) | [Environment](bench-cached-map-key-paths-structs-2026-10-12.environment.json) |
| fixed | [Samples](bench-cached-map-key-paths-fixed-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-fixed-2026-10-12.json) | [Environment](bench-cached-map-key-paths-fixed-2026-10-12.environment.json) |
| rules | [Samples](bench-cached-map-key-paths-rules-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-rules-2026-10-12.json) | [Environment](bench-cached-map-key-paths-rules-2026-10-12.environment.json) |
| sizes | [Samples](bench-cached-map-key-paths-sizes-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-sizes-2026-10-12.json) | [Environment](bench-cached-map-key-paths-sizes-2026-10-12.environment.json) |
| paths | [Samples](bench-cached-map-key-paths-paths-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-paths-2026-10-12.json) | [Environment](bench-cached-map-key-paths-paths-2026-10-12.environment.json) |
| copies | [Samples](bench-cached-map-key-paths-copies-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-copies-2026-10-12.json) | [Environment](bench-cached-map-key-paths-copies-2026-10-12.environment.json) |
| fallback-repeat | [Samples](bench-cached-map-key-paths-fallback-repeat-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-fallback-repeat-2026-10-12.json) | [Environment](bench-cached-map-key-paths-fallback-repeat-2026-10-12.environment.json) |
| nil-repeat | [Samples](bench-cached-map-key-paths-nil-repeat-2026-10-12.txt) | [Medians](bench-cached-map-key-paths-nil-repeat-2026-10-12.json) | [Environment](bench-cached-map-key-paths-nil-repeat-2026-10-12.environment.json) |
