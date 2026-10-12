# Fixed map key-only diagnostic speed

Candidate 96c729d starts at PR #13, commit 3cde7c4. Generated Validate and AppendIssues skip key traversal for a matching singleton map when its only key rule is eq and scalar or container values have no assertions. Empty maps have no dive issue. Missing and extra keys keep sorted traversal. Struct values keep their own tags. Check and runtime source are unchanged. The shared literal parser checks missing eq and ne arguments.

Invalid Keys complete diagnostics falls from 129.7 to 109.6 ns, a 1.183× speedup. The ranges are separate, 128.9–138.3 and 107.1–111.2 ns. Valid Keys falls from 80.07 to 58.66 ns, a 1.365× speedup. These groups rotate the same upstream inputs. The struct controls confirm both gains.

| Case | Before ns | After ns | Before / after | Range result |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 129.7 | 109.6 | 1.183× | gain |
| `BenchmarkUpstreamStructs/TestKeys/valid/AllIssues/Velo` | 80.07 | 58.66 | 1.365× | gain |
| `BenchmarkFixedMapKeys/matching/Check` | 2.806 | 2.821 | 0.995× | overlap |
| `BenchmarkFixedMapKeys/matching/Validate` | 24.87 | 3.379 | 7.360× | gain |
| `BenchmarkFixedMapKeys/matching/AllIssues` | 25.75 | 3.688 | 6.982× | gain |
| `BenchmarkFixedMapKeys/wrong_singleton/Check` | 2.934 | 3.184 | 0.921× | overlap |
| `BenchmarkFixedMapKeys/wrong_singleton/Validate` | 63.45 | 66.78 | 0.950× | overlap |
| `BenchmarkFixedMapKeys/wrong_singleton/AllIssues` | 47.08 | 48.66 | 0.968× | overlap |

Wrong-singleton Validate has a 5.0% higher median, 63.45 to 66.78 ns. AllIssues has a 3.4% higher median, 47.08 to 48.66 ns. Their sample ranges overlap. The shortcut adds a lookup before the existing wrong-key traversal. Keep these medians as costs in this result. Check source is unchanged.

The run has 324 pairs, 648 medians, and 3,240 samples. No pair has separate slower ranges. All byte and allocation counts are unchanged. Timing uses sealed binaries, five alternating serial rounds, and GOMAXPROCS=1. The workstation is not CPU pinned. Every source hash matches the candidate. The before binary uses PR #13 native generated source with the same new fixed-map benchmark harness. Unrelated example fixtures use candidate source in both binaries.

All four modules pass generation, tests, race tests, and vet. Importer and generated-source checks pass. Mode, map, time, and ordered-entry fuzzing pass. All 1,685 records are byte-identical to the accepted report. All 602 native Check methods and runtime files are source-identical. Tests cover ignored scalar, slice, map and interface values; nested struct assertions; missing and extra keys; empty and nil maps; and first-error order. See [checks](fixed-map-key-diagnostics-checks-2026-10-12.txt), [case evidence](fixed-map-key-diagnostics-case-evidence-2026-10-12.json), and [plan](fixed-map-key-diagnostics-plan-2026-10-12.md).

## Paired evidence

| Group | Pairs | Samples | Medians | Environment |
| --- | ---: | --- | --- | --- |
| focus | 2 | [Samples](bench-fixed-map-key-diagnostics-focus-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-focus-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-focus-2026-10-12.environment.json) |
| fixed | 18 | [Samples](bench-fixed-map-key-diagnostics-fixed-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-fixed-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-fixed-2026-10-12.environment.json) |
| structs | 22 | [Samples](bench-fixed-map-key-diagnostics-structs-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-structs-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-structs-2026-10-12.environment.json) |
| rules | 8 | [Samples](bench-fixed-map-key-diagnostics-rules-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-rules-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-rules-2026-10-12.environment.json) |
| copies | 168 | [Samples](bench-fixed-map-key-diagnostics-copies-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-copies-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-copies-2026-10-12.environment.json) |
| sizes | 32 | [Samples](bench-fixed-map-key-diagnostics-sizes-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-sizes-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-sizes-2026-10-12.environment.json) |
| paths | 74 | [Samples](bench-fixed-map-key-diagnostics-paths-2026-10-12.txt) | [Medians](bench-fixed-map-key-diagnostics-paths-2026-10-12.json) | [Environment](bench-fixed-map-key-diagnostics-paths-2026-10-12.environment.json) |

The full matrix run is pending. The paired results preserve the same coverage and imported case records.
