# Pointer-selected map pair yield trial

Candidate d245a80 starts at PR #17, commit c71e2e8. It retains the two-entry collection array. It selects local entry pointers, swaps those pointers when needed, and yields each entry directly. This removes whole-value swaps and the final yield loop.

The two-second mixed TestKeys invalid median is 98.48 to 95.76 ns. Valid is 58.62 to 58.60 ns. Both ranges overlap. The mixed target has no clear gain. The reused buffer is 93.41 to 88.9 ns, also with overlapping ranges. Prefix improves 95.93 to 89.33 ns (1.074×). Limit improves 47.93 to 44.07 ns (1.088×). Those two ranges are separate. Full-capacity input has a higher median, 248.5 to 264.3 ns, with overlapping ranges. Allocations are unchanged.

The 168 value-copy controls have two small separate gains and four separate slower ranges. The longer repeat covers 24 controls. Three initial slower controls overlap in the repeat: small size-three valid AllIssues 47.53 to 50.55 ns, small size-nine valid AllIssues 385.5 to 378.3 ns, and boundary size-nine invalid Validate 352.1 to 352.3 ns. Keep the higher size-three median.

Small size-64 valid AllIssues is slower in both runs. The initial median is 3,324 to 3,434 ns, with separate ranges. The one-second repeat is 3,322 to 3,395 ns, also with separate ranges (3,270–3,346 before and 3,358–3,481 after). The size-64 branch source is unchanged. A timing cause is not established. The mixed target has no clear gain, and the limited buffer gains do not offset this repeated cost. Reject the candidate and restore the accepted iterator. No canonical matrix update or PR is made for this trial.

Generation, tests, race checks, and vet pass in all four modules. Importer, generation, and six fuzz checks pass. All 1,685 captured records remain byte-identical. The source-hash inventory confirms that only map_entries.go changes: all ten generated Go files and all 36 native benchmark Go files retain PR #17 source. Runtime coverage is 731/748 statements, with the same 17 uncovered statements. The coverage count changes with the runtime branch statements. See [checks](map-pair-pointer-yields-checks-2026-10-13.txt), [case evidence](map-pair-pointer-yields-case-evidence-2026-10-13.json), and [summary](map-pair-pointer-yields-trial-2026-10-13.json).

Timing uses sealed binaries, the same native benchmark source, five alternating serial rounds, and GOMAXPROCS=1. Correctness runs finish before timing. Source hashes match every timing group. The workstation is not CPU pinned. All costs, wider ranges, and outliers remain in the raw evidence.

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-map-pair-pointer-yields-focus-2026-10-13.txt) | [Medians](bench-map-pair-pointer-yields-focus-2026-10-13.json) | [Environment](bench-map-pair-pointer-yields-focus-2026-10-13.environment.json) |
| buffers | 8 | [Samples](bench-map-pair-pointer-yields-buffers-2026-10-13.txt) | [Medians](bench-map-pair-pointer-yields-buffers-2026-10-13.json) | [Environment](bench-map-pair-pointer-yields-buffers-2026-10-13.environment.json) |
| copies | 168 | [Samples](bench-map-pair-pointer-yields-copies-2026-10-13.txt) | [Medians](bench-map-pair-pointer-yields-copies-2026-10-13.json) | [Environment](bench-map-pair-pointer-yields-copies-2026-10-13.environment.json) |
| copy-repeat | 24 | [Samples](bench-map-pair-pointer-yields-copy-repeat-2026-10-13.txt) | [Medians](bench-map-pair-pointer-yields-copy-repeat-2026-10-13.json) | [Environment](bench-map-pair-pointer-yields-copy-repeat-2026-10-13.environment.json) |

The run contains 202 pairs and 2020 samples.
