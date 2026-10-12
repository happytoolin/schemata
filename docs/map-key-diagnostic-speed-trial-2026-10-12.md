# Direct two-entry map yield trial

Candidate 271e9e1 starts at PR #17, commit c71e2e8. It replaces the two-entry array with saved first-key and first-value variables. The second entry selects two direct yields.

The two-second mixed TestKeys run has higher medians with overlapping ranges: invalid 106.3 to 113 ns, and valid 61.61 to 64.27 ns. The broader run is invalid 97.39 to 95.86 ns and valid 58.86 to 59.11 ns, also with overlapping ranges. The reused map-key fixture is 92.89 to 85.03 ns, with overlapping ranges. These runs do not establish a target gain.

Three size-two value layouts have separate gains: small invalid Validate 90.62 to 83.51 ns (1.085×), small invalid AllIssues 64 to 60.54 ns (1.057×), and boundary invalid AllIssues 63.56 to 59.29 ns (1.072×). Other layout controls overlap. Allocations remain unchanged. The source-identical interface invalid AllIssues control is 45.85 to 48.08 ns with a separate slower range. Its cause is unproved. The candidate is rejected, so no acceptance claim relies on a repeat of that control.

All four module checks and fuzzing pass. All 1,685 captured records remain byte-identical. All seven generated files and 117 native Go files retain baseline source. The trial covers 733/750 runtime statements. A large-value two-entry test checks value copies and early stopping. No canonical matrix update or PR is made for this trial. Restore both changed Go files and retain the evidence.

The run has 56 pairs and 560 samples. Sealed binaries use the same native benchmark harness, five alternating serial rounds, and GOMAXPROCS=1. Source hashes match the candidate. The workstation is not CPU pinned. See [checks](map-key-diagnostic-speed-checks-2026-10-12.txt), [case evidence](map-key-diagnostic-speed-case-evidence-2026-10-12.json), and [summary](map-key-diagnostic-speed-trial-2026-10-12.json).

| Group | Samples | Medians | Environment |
| --- | --- | --- | --- |
| focus | [Samples](bench-map-key-diagnostic-speed-focus-2026-10-12.txt) | [Medians](bench-map-key-diagnostic-speed-focus-2026-10-12.json) | [Environment](bench-map-key-diagnostic-speed-focus-2026-10-12.environment.json) |
| two-entries | [Samples](bench-map-key-diagnostic-speed-two-entries-2026-10-12.txt) | [Medians](bench-map-key-diagnostic-speed-two-entries-2026-10-12.json) | [Environment](bench-map-key-diagnostic-speed-two-entries-2026-10-12.environment.json) |
| structs | [Samples](bench-map-key-diagnostic-speed-structs-2026-10-12.txt) | [Medians](bench-map-key-diagnostic-speed-structs-2026-10-12.json) | [Environment](bench-map-key-diagnostic-speed-structs-2026-10-12.environment.json) |
| buffers | [Samples](bench-map-key-diagnostic-speed-buffers-2026-10-12.txt) | [Medians](bench-map-key-diagnostic-speed-buffers-2026-10-12.json) | [Environment](bench-map-key-diagnostic-speed-buffers-2026-10-12.environment.json) |
