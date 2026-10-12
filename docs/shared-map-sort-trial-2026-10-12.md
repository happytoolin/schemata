# Rejected shared map sort trial

Candidate `a660b02` replaces generated key collection and sorting with a shared helper. Each generated method supplies its existing stack buffer and retains its direct value lookup. Baseline `ed1a0d5` uses the same models and benchmarks.

Invalid complete Keys moves from 155.8 to 153.2 ns. Invalid complete nested diagnostics moves from 157.4 to 159.7 ns. Their ranges overlap. Valid complete nested diagnostics moves from 88.53 to 91.94 ns, or 3.85% slower, with separate ranges. The trial is rejected. Further timing controls and a full matrix run are not needed for this rejected implementation.

A separate compiler check shows that the shape implementation of SortedMapKeys cannot inline. Its reported cost is 258 against a budget of 80. This is compiler evidence, not a measured decomposition of the timing cost. The [compiler output](shared-map-sort-inline-2026-10-12.txt) comes after timing. No profiling or correctness work runs during timing.

All four modules pass generation, normal tests, race checks, and vet. The importer and generated source checks pass. Fuzz counts are 274,243 for modes, 374,812 for maps, 356,622 for times, and 105,977 for the sorting helper. All 1,685 case records match PR #7. Coverage is 679 of 696 runtime statements, or 97.56%. The 18 new statements are covered. See the [check output](shared-map-sort-checks-2026-10-12.txt). Acceptance and issue differences remain 22 and four.

Five alternating serial samples per binary use GOMAXPROCS=1 and 500ms durations. There are 18 pairs, 36 medians, and 180 samples. Source hashes match the environment. The workstation is not CPU pinned. Ranges are sample ranges. The before binary uses the baseline fixture generator recorded in the [build evidence](small-map-values-overlay-evidence-2026-10-12.json).

The next trial will use entry iteration only for layouts with a conservative size bound. Arrays, unknown types, and larger structs will keep the prior generated key collection and value lookup. The accepted full matrix remains at PR #7 while this trial is in progress.

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| TestInterfaceErrValidation/invalid/Check/Velo | 4.963 | 4.797 | 1.035× | 4.921–5.235 | 4.787–4.874 | 0 / 0 | 0 / 0 |
| TestInterfaceErrValidation/invalid/AllIssues/Velo | 135.6 | 133.3 | 1.017× | 131.8–141.8 | 129.1–133.9 | 96 / 96 | 6 / 6 |
| TestInterfaceErrValidation/valid/Check/Velo | 4.491 | 4.436 | 1.012× | 4.469–5.178 | 4.406–4.482 | 0 / 0 | 0 / 0 |
| TestInterfaceErrValidation/valid/AllIssues/Velo | 5.257 | 5.217 | 1.008× | 5.195–5.621 | 5.182–5.267 | 0 / 0 | 0 / 0 |
| TestKeys/invalid/Check/Velo | 21.79 | 21.67 | 1.006× | 21.45–24.4 | 21.45–22.28 | 0 / 0 | 0 / 0 |
| TestKeys/invalid/AllIssues/Velo | 155.8 | 153.2 | 1.017× | 150.9–176.6 | 152.5–158.7 | 26 / 26 | 1 / 1 |
| TestKeys/valid/Check/Velo | 82.37 | 79.86 | 1.031× | 79.84–89.79 | 78.96–81.93 | 0 / 0 | 0 / 0 |
| TestKeys/valid/AllIssues/Velo | 96.55 | 99.42 | 0.971× | 95.62–105.3 | 98.83–101.8 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/invalid/Check/Velo | 29.67 | 29.07 | 1.021× | 29.36–30.12 | 28.46–30.85 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 121.5 | 120.2 | 1.011× | 118.7–122.2 | 118.4–141.8 | 16 / 16 | 1 / 1 |
| TestMapNestedEmptyStructs/valid/Check/Velo | 57.66 | 56.35 | 1.023× | 56.83–58.43 | 55.32–63.88 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/valid/AllIssues/Velo | 78.04 | 77.37 | 1.009× | 76.87–80.15 | 76.65–80.85 | 0 / 0 | 0 / 0 |
| TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 35.12 | 34.47 | 1.019× | 34.58–36.26 | 34.34–36.03 | 0 / 0 | 0 / 0 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 101.3 | 102.1 | 0.992× | 100.7–108.6 | 99.59–105.9 | 16 / 16 | 1 / 1 |
| TestThreeLevelNestedStructs/invalid/Check/Velo | 53.12 | 52.18 | 1.018× | 52.98–53.45 | 51.89–53.75 | 0 / 0 | 0 / 0 |
| TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 157.4 | 159.7 | 0.986× | 153.4–168.3 | 155.7–165.6 | 32 / 32 | 1 / 1 |
| TestThreeLevelNestedStructs/valid/Check/Velo | 65.22 | 65.37 | 0.998× | 64.94–66.01 | 62.85–67.76 | 0 / 0 | 0 / 0 |
| TestThreeLevelNestedStructs/valid/AllIssues/Velo | 88.53 | 91.94 | 0.963× | 87.17–90.07 | 90.47–96.49 | 0 / 0 | 0 / 0 |

[Raw samples](bench-shared-map-sort-structs-2026-10-12.txt), [medians](bench-shared-map-sort-structs-2026-10-12.json), [environment](bench-shared-map-sort-structs-2026-10-12.environment.json).
