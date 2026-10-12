# Empty map traversal guard trial

Candidate fd0191e adds a length guard around small-value map entry iterators in generated AppendIssues. The base is PR #21 at 99b5f28. Container checks still run first. Key and value rule generation still runs for all inputs. Check and Validate methods and all runtime source remain unchanged.

Reject the candidate. The four-second mixed-map repeat raises the valid median from 14.80 to 15.43 ns, with separate ranges of 14.52 to 15.14 and 15.20 to 15.58 ns. The invalid median falls from 92.03 to 90.55 ns, but its ranges overlap. The initial mixed run also overlaps. Empty value-map controls improve by small absolute amounts. Those gains do not justify the measured valid fixed-key cost or the added generated branches. All initial and repeated results remain below. Byte and allocation medians do not change.

The candidate passes generation, tests, race checks, and vet in all four modules. Importer and generator checks pass. Six fuzz runs pass. All 1,685 captured records match the immutable report. All 1,300 affected Check and Validate methods are byte-identical. Runtime coverage stays at 760/777 statements, or 97.81%, with the same 17 uncovered statements. See [checks](empty-map-traversal-checks-2026-10-13.txt), [case evidence](empty-map-traversal-case-evidence-2026-10-13.json), and the [profile](empty-map-traversal-baseline-profile-2026-10-13.txt).

The five paired groups contain 20 pairs and 200 samples. Each group uses five alternating serial rounds and GOMAXPROCS=1. All recorded source hashes and both binary hashes match. Correctness and profiling finish before timing. Ranges are sample ranges. The workstation is not CPU pinned.

The generator and all three changed generated files are restored byte-for-byte to PR #21. Restore generation, tests, race checks, and vet pass in all four modules. Importer, generator, and six fuzz checks pass again. All 1,685 records and the runtime coverage profile still match. See [restore checks](empty-map-restore-checks-2026-10-13.txt). The current coverage and speed matrix remains the accepted PR #21 matrix. A rejected candidate does not replace that matrix.

## copy focus

| Input | Before ns | After ns | Before / after | Before range ns | After range ns | Bytes before / after | Allocations before / after | Ranges |
| --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| `MapValueCopies/small/0/invalid_false/AllIssues` | 3.194 | 3.002 | 1.064 | 3.138 to 3.263 | 2.77 to 3.096 | 0 / 0 | 0 / 0 | separate gain |
| `MapValueCopies/boundary/0/invalid_false/AllIssues` | 3.203 | 3.049 | 1.051 | 3.149 to 3.495 | 2.722 to 3.149 | 0 / 0 | 0 / 0 | overlap |
| `MapValueCopies/small/0/invalid_true/AllIssues` | 3.221 | 2.905 | 1.109 | 3.141 to 3.247 | 2.635 to 3.053 | 0 / 0 | 0 / 0 | separate gain |
| `MapValueCopies/boundary/0/invalid_true/AllIssues` | 3.162 | 2.951 | 1.072 | 3.152 to 3.254 | 2.76 to 3.134 | 0 / 0 | 0 / 0 | separate gain |
| `MapValueCopies/small/1/invalid_false/AllIssues` | 27.32 | 26.85 | 1.018 | 26.79 to 27.67 | 26.65 to 29.31 | 0 / 0 | 0 / 0 | overlap |
| `MapValueCopies/boundary/1/invalid_false/AllIssues` | 27.12 | 27.23 | 0.996 | 26.96 to 27.91 | 26.69 to 33.2 | 0 / 0 | 0 / 0 | overlap |
| `MapValueCopies/small/1/invalid_true/AllIssues` | 39.56 | 40.08 | 0.987 | 39.37 to 39.84 | 39.6 to 41.03 | 0 / 0 | 0 / 0 | overlap |
| `MapValueCopies/boundary/1/invalid_true/AllIssues` | 38.91 | 39.34 | 0.989 | 38.63 to 39.49 | 38.81 to 39.49 | 0 / 0 | 0 / 0 | overlap |

[Samples](bench-empty-map-traversal-copy-focus-2026-10-13.txt), [medians](bench-empty-map-traversal-copy-focus-2026-10-13.json), [environment](bench-empty-map-traversal-copy-focus-2026-10-13.environment.json).

## empty valid

| Input | Before ns | After ns | Before / after | Before range ns | After range ns | Bytes before / after | Allocations before / after | Ranges |
| --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| `MapKeyCases/TestKeys:11831:run-1/AllIssues` | 8.558 | 8.412 | 1.017 | 8.473 to 8.78 | 8.278 to 8.48 | 0 / 0 | 0 / 0 | overlap |
| `MapKeyCases/TestKeys:11831:run-2/AllIssues` | 5.018 | 4.877 | 1.029 | 4.968 to 5.121 | 4.85 to 4.908 | 0 / 0 | 0 / 0 | separate gain |
| `MapKeyCases/TestKeys:11831:run-4/AllIssues` | 5.016 | 4.951 | 1.013 | 4.932 to 5.215 | 4.924 to 5.15 | 0 / 0 | 0 / 0 | overlap |
| `MapKeyCases/TestKeys:11850:run-1/AllIssues` | 11.38 | 12.07 | 0.943 | 11.08 to 11.61 | 11.85 to 13.53 | 0 / 0 | 0 / 0 | separate cost |
| `MapKeyCases/TestKeys:11850:run-2/AllIssues` | 7.351 | 7.535 | 0.976 | 7.154 to 7.544 | 7.448 to 9.447 | 0 / 0 | 0 / 0 | overlap |
| `MapKeyCases/TestKeys:11850:run-4/AllIssues` | 4.152 | 4.395 | 0.945 | 4.138 to 4.299 | 4.323 to 4.497 | 0 / 0 | 0 / 0 | separate cost |

[Samples](bench-empty-map-traversal-empty-valid-2026-10-13.txt), [medians](bench-empty-map-traversal-empty-valid-2026-10-13.json), [environment](bench-empty-map-traversal-empty-valid-2026-10-13.environment.json).

## mixed

| Input | Before ns | After ns | Before / after | Before range ns | After range ns | Bytes before / after | Allocations before / after | Ranges |
| --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| `UpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 91.31 | 90.7 | 1.007 | 90.67 to 92.38 | 88.99 to 95.1 | 8 / 8 | 0 / 0 | overlap |
| `UpstreamStructs/TestKeys/valid/AllIssues/Velo` | 14.69 | 15.28 | 0.961 | 14.53 to 16.28 | 15.01 to 15.99 | 0 / 0 | 0 / 0 | overlap |

[Samples](bench-empty-map-traversal-mixed-2026-10-13.txt), [medians](bench-empty-map-traversal-mixed-2026-10-13.json), [environment](bench-empty-map-traversal-mixed-2026-10-13.environment.json).

## mixed repeat

| Input | Before ns | After ns | Before / after | Before range ns | After range ns | Bytes before / after | Allocations before / after | Ranges |
| --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| `UpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 92.03 | 90.55 | 1.016 | 91.05 to 93.03 | 89.24 to 91.88 | 8 / 8 | 0 / 0 | overlap |
| `UpstreamStructs/TestKeys/valid/AllIssues/Velo` | 14.8 | 15.43 | 0.959 | 14.52 to 15.14 | 15.2 to 15.58 | 0 / 0 | 0 / 0 | separate cost |

[Samples](bench-empty-map-traversal-mixed-repeat-2026-10-13.txt), [medians](bench-empty-map-traversal-mixed-repeat-2026-10-13.json), [environment](bench-empty-map-traversal-mixed-repeat-2026-10-13.environment.json).

## valid repeat

| Input | Before ns | After ns | Before / after | Before range ns | After range ns | Bytes before / after | Allocations before / after | Ranges |
| --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| `MapKeyCases/TestKeys:11850:run-1/AllIssues` | 11.35 | 11.99 | 0.947 | 11.13 to 11.7 | 11.7 to 12.37 | 0 / 0 | 0 / 0 | overlap |
| `MapKeyCases/TestKeys:11850:run-4/AllIssues` | 4.171 | 4.327 | 0.964 | 4.12 to 4.246 | 4.304 to 4.478 | 0 / 0 | 0 / 0 | separate cost |

[Samples](bench-empty-map-traversal-valid-repeat-2026-10-13.txt), [medians](bench-empty-map-traversal-valid-repeat-2026-10-13.json), [environment](bench-empty-map-traversal-valid-repeat-2026-10-13.environment.json).
