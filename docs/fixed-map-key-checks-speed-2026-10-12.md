# Fixed map key Check speed

Candidate 0c68c51 replaces generated Check traversal when the map key rules contain exactly one eq rule. Empty maps still pass dive. More than one entry must fail. A singleton map uses one lookup for the parsed literal and then checks its value. Equality literal parsing is shared with ordinary eq and ne rules. Diagnostic traversal and first-error order stay unchanged. Baseline is PR #12, commit 1860215.

Keys valid Check improves from 81.19 to 12.54 ns, or 6.474×, with separate ranges (81.05–81.83 and 12.37–12.59). Invalid Check improves 21.58 to 5.415 ns, or 3.985×, with separate ranges. The struct control run confirms both gains. Twelve individual upstream key cases also have separate faster ranges. All byte and allocation counts are unchanged.

Two initial controls have separate slower ranges. BoundaryMap with nine invalid entries improves neither in the initial run nor the repeat: 22.49 to 23.16 ns initially, and 24.06 to 28.5 ns in the repeat. The repeat ranges overlap (23.61–28.98 and 23.78–29.53). The invalid-UTF-8 path control is 84.26 to 86.39 ns initially and 85.84 to 85.6 ns in the repeat, with overlapping repeat ranges. BoundaryMap source and runtime source are unchanged. The timing cause is unproved. Keep the higher boundary median as a limit on this result. No other initial control has separate slower ranges.

All four modules pass generation, tests, race tests, and vet. Importer and generated-source checks pass. Mode, map, time, and entry-order fuzzing pass. All 1,685 case records are byte-identical to the accepted report. All 1,204 native Validate and AppendIssues bodies are source-identical. Runtime source is unchanged. Fixture tests cover nil and empty maps, missing and extra keys, wrong values, string escaping, every supported key type, key-only tags, and nested pointer values. See [checks](fixed-map-key-checks-checks-2026-10-12.txt), [case and source evidence](fixed-map-key-checks-case-evidence-2026-10-12.json), and [plan](fixed-map-key-checks-plan-2026-10-12.md).

Timing uses sealed binaries, five alternating serial rounds, and GOMAXPROCS=1. Correctness and fuzzing finish before timing. Source hashes match the candidate. Ranges are observed sample ranges. The workstation is not CPU pinned.

This report contains 308 pairs, 616 medians, and 3080 samples.

The full [coverage and speed matrix](upstream-matrix.md) now records this candidate. All 7,680 samples produce 1,536 five-sample medians. All 371 input groups match PR #12. The builder verifies source hashes, case records, coverage profiles, and the pinned upstream module. Valid Keys Check is 12.53 ns and invalid Keys Check is 5.471 ns in this run. Keys complete diagnostics remains slowest at 129.7 ns. Nested diagnostics is 126.5 ns and interface diagnostics is 118.6 ns. Coverage remains 713/730 runtime statements (97.67%). See [full samples](bench-upstream-fixed-map-key-checks-2026-10-12.txt), [medians](bench-upstream-fixed-map-key-checks-2026-10-12.json), and [environment](bench-upstream-fixed-map-key-checks-2026-10-12.environment.json).

## focus

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkUpstreamStructs/TestKeys/invalid/Check/Velo` | 21.58 (21.26–21.91) | 5.415 (5.377–5.459) | 3.985× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestKeys/valid/Check/Velo` | 81.19 (81.05–81.83) | 12.54 (12.37–12.59) | 6.474× | gain | 0 / 0 | 0 / 0 |

[Samples](bench-fixed-map-key-checks-focus-2026-10-12.txt), [medians](bench-fixed-map-key-checks-focus-2026-10-12.json), [environment](bench-fixed-map-key-checks-focus-2026-10-12.environment.json).

## structs

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkUpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo` | 4.848 (4.786–4.89) | 4.878 (4.859–4.959) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo` | 119.6 (115.7–126.9) | 116.1 (115.3–119.5) | 1.030× | overlap | 96 / 96 | 6 / 6 |
| `BenchmarkUpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo` | 4.445 (4.384–4.528) | 4.404 (4.383–4.454) | 1.009× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo` | 5.208 (5.141–5.541) | 5.167 (5.154–5.215) | 1.008× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestKeys/invalid/Check/Velo` | 21.59 (21.26–22.19) | 5.397 (5.358–5.442) | 4.000× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestKeys/invalid/AllIssues/Velo` | 128.3 (126.3–136.7) | 126.7 (126.2–129.6) | 1.013× | overlap | 26 / 26 | 1 / 1 |
| `BenchmarkUpstreamStructs/TestKeys/valid/Check/Velo` | 79.87 (78.87–83.71) | 12.5 (12.41–12.65) | 6.390× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestKeys/valid/AllIssues/Velo` | 78.87 (77.94–80.74) | 78.1 (77.69–81.69) | 1.010× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo` | 28.73 (28.52–29.5) | 29.09 (28.83–29.28) | 0.988× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo` | 91.19 (89.95–97.22) | 91.98 (90.42–95.77) | 0.991× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo` | 56.42 (55.39–57.73) | 57.1 (56.39–57.51) | 0.988× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo` | 56.63 (55.82–57.55) | 56.66 (56.62–56.74) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/Check/Velo` | 31.38 (31.16–31.78) | 31.24 (31.04–31.49) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo` | 67.65 (66.06–69.58) | 67.37 (67.13–68.18) | 1.004× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/valid/Check/Velo` | 32.93 (32.33–35.05) | 32.77 (32.49–32.89) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapStructFallbackWithKeysOnly/valid/AllIssues/Velo` | 33.48 (33.04–33.94) | 33.54 (32.96–34.07) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo` | 34.73 (34.21–35.79) | 34.65 (34.63–35.92) | 1.002× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo` | 81.03 (79.21–81.87) | 81.89 (81.16–82.48) | 0.989× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo` | 52.16 (51.66–53.62) | 52.23 (51.26–52.58) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo` | 121.1 (119.7–121.3) | 123 (120.5–123.6) | 0.985× | overlap | 32 / 32 | 1 / 1 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo` | 63.87 (61.59–66.15) | 64.17 (62.15–64.52) | 0.995× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo` | 66.24 (65.67–66.84) | 67.02 (66.34–68.24) | 0.988× | overlap | 0 / 0 | 0 / 0 |

[Samples](bench-fixed-map-key-checks-structs-2026-10-12.txt), [medians](bench-fixed-map-key-checks-structs-2026-10-12.json), [environment](bench-fixed-map-key-checks-structs-2026-10-12.environment.json).

## rules

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkUpstreamRules/eq/invalid/Check/Velo` | 4.596 (4.562–4.694) | 4.641 (4.57–5.226) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/eq/invalid/AllIssues/Velo` | 6.609 (6.572–7.031) | 6.658 (6.591–6.827) | 0.993× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/eq/valid/Check/Velo` | 4.587 (4.564–4.671) | 4.631 (4.568–4.646) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/eq/valid/AllIssues/Velo` | 5.714 (5.699–5.862) | 5.791 (5.709–5.816) | 0.987× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/ne/invalid/Check/Velo` | 4.505 (4.439–4.611) | 4.479 (4.456–4.551) | 1.006× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/ne/invalid/AllIssues/Velo` | 6.491 (6.321–6.554) | 6.498 (6.303–6.568) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/ne/valid/Check/Velo` | 4.655 (4.598–5.014) | 4.647 (4.576–4.679) | 1.002× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkUpstreamRules/ne/valid/AllIssues/Velo` | 5.744 (5.724–5.817) | 5.835 (5.768–6.03) | 0.984× | overlap | 0 / 0 | 0 / 0 |

[Samples](bench-fixed-map-key-checks-rules-2026-10-12.txt), [medians](bench-fixed-map-key-checks-rules-2026-10-12.json), [environment](bench-fixed-map-key-checks-rules-2026-10-12.environment.json).

## copies

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkMapValueCopies/small/0/invalid_false/Check` | 3.883 (3.801–4.096) | 3.985 (3.722–4.031) | 0.974× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/0/invalid_false/Validate` | 2.284 (2.269–2.374) | 2.259 (2.234–2.411) | 1.011× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/0/invalid_false/AllIssues` | 3.172 (3.167–3.251) | 3.143 (3.112–3.316) | 1.009× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/0/invalid_false/Check` | 4.027 (3.993–4.312) | 4.009 (3.876–4.116) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/0/invalid_false/Validate` | 2.289 (2.264–2.39) | 2.307 (2.264–2.342) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/0/invalid_false/AllIssues` | 3.176 (3.163–3.239) | 3.173 (3.108–3.212) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/0/invalid_false/Check` | 4.041 (3.9–4.189) | 4.052 (3.798–4.154) | 0.997× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/0/invalid_false/Validate` | 2.569 (2.487–2.631) | 2.56 (2.477–2.587) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/0/invalid_false/AllIssues` | 2.635 (2.476–2.791) | 2.576 (2.484–2.641) | 1.023× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/0/invalid_false/Check` | 3.989 (3.814–4.056) | 3.877 (3.782–3.88) | 1.029× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/0/invalid_false/Validate` | 2.547 (2.509–2.666) | 2.536 (2.513–2.548) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/0/invalid_false/AllIssues` | 2.539 (2.505–2.666) | 2.527 (2.507–2.568) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/0/invalid_true/Check` | 3.994 (3.914–4.023) | 3.876 (3.797–4.114) | 1.030× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/0/invalid_true/Validate` | 2.301 (2.262–2.373) | 2.259 (2.231–2.281) | 1.019× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/0/invalid_true/AllIssues` | 3.166 (3.127–3.611) | 3.15 (3.09–3.178) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/0/invalid_true/Check` | 3.971 (3.763–4.093) | 3.963 (3.729–4.148) | 1.002× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/0/invalid_true/Validate` | 2.336 (2.259–2.448) | 2.298 (2.292–2.361) | 1.017× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/0/invalid_true/AllIssues` | 3.191 (3.139–3.313) | 3.273 (3.152–3.339) | 0.975× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/0/invalid_true/Check` | 4.102 (3.962–4.193) | 4.004 (3.824–4.084) | 1.024× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/0/invalid_true/Validate` | 2.567 (2.54–2.603) | 2.536 (2.533–2.562) | 1.012× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/0/invalid_true/AllIssues` | 2.652 (2.503–2.762) | 2.572 (2.556–2.603) | 1.031× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/0/invalid_true/Check` | 3.893 (3.784–4.062) | 4.117 (3.797–4.146) | 0.946× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/0/invalid_true/Validate` | 2.54 (2.505–2.604) | 2.529 (2.497–2.694) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/0/invalid_true/AllIssues` | 2.542 (2.489–2.564) | 2.545 (2.48–2.591) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/1/invalid_false/Check` | 27.93 (27.7–28.36) | 27.65 (27.54–28.71) | 1.010× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/1/invalid_false/Validate` | 25.81 (25.17–26.7) | 25.33 (25.05–26.4) | 1.019× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/1/invalid_false/AllIssues` | 27.19 (26.05–27.89) | 26.49 (26.19–27.14) | 1.026× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/1/invalid_false/Check` | 27.92 (27.27–28.15) | 27.52 (27.3–28.16) | 1.015× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/1/invalid_false/Validate` | 26.08 (25.23–26.7) | 25.85 (25.54–26.17) | 1.009× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/1/invalid_false/AllIssues` | 26.61 (26.45–27.45) | 26.48 (26.28–27.19) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/1/invalid_false/Check` | 27.45 (26.54–28.41) | 27.56 (27.22–28.03) | 0.996× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/1/invalid_false/Validate` | 36.73 (36.34–36.82) | 36.48 (35.84–38.65) | 1.007× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/1/invalid_false/AllIssues` | 36.97 (36.52–37.35) | 36.39 (35.76–37.46) | 1.016× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/1/invalid_false/Check` | 77.63 (76.47–85.95) | 83.66 (76.6–87.27) | 0.928× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/1/invalid_false/Validate` | 75.19 (73.48–81.85) | 73.84 (70.44–77.45) | 1.018× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/1/invalid_false/AllIssues` | 69.52 (66.48–70.38) | 67.71 (65.29–70.07) | 1.027× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkMapValueCopies/small/1/invalid_true/Check` | 24.29 (23.26–24.77) | 24.39 (23.63–26.38) | 0.996× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/1/invalid_true/Validate` | 74.89 (73.36–78.24) | 75.85 (72.63–76.76) | 0.987× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/small/1/invalid_true/AllIssues` | 57.65 (57.21–59.23) | 57.62 (55.88–59.51) | 1.001× | overlap | 24 / 24 | 1 / 1 |
| `BenchmarkMapValueCopies/boundary/1/invalid_true/Check` | 24.12 (23.53–25.26) | 24.1 (23.71–24.94) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/1/invalid_true/Validate` | 75.91 (73.83–78.17) | 75 (74.67–83.29) | 1.012× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/boundary/1/invalid_true/AllIssues` | 57.23 (56.61–58.19) | 56.5 (55.65–58.59) | 1.013× | overlap | 24 / 24 | 1 / 1 |
| `BenchmarkMapValueCopies/large/1/invalid_true/Check` | 23.76 (23.44–24.33) | 23.71 (23.22–24.4) | 1.002× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/1/invalid_true/Validate` | 84.62 (84.26–89.81) | 84.22 (83.84–87) | 1.005× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/large/1/invalid_true/AllIssues` | 68.24 (67.53–69.48) | 67.91 (65.99–68.9) | 1.005× | overlap | 24 / 24 | 1 / 1 |
| `BenchmarkMapValueCopies/large_key_rule/1/invalid_true/Check` | 82.93 (76.87–86.72) | 78.25 (76.01–83.36) | 1.060× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/1/invalid_true/Validate` | 76.09 (72.65–76.13) | 73.95 (72.22–78.32) | 1.029× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/1/invalid_true/AllIssues` | 95.11 (92.28–95.99) | 94.87 (92.21–96.2) | 1.003× | overlap | 40 / 40 | 2 / 2 |
| `BenchmarkMapValueCopies/small/2/invalid_false/Check` | 33.13 (32.77–33.55) | 33.11 (32.68–33.57) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/2/invalid_false/Validate` | 36.11 (36.06–36.37) | 36.2 (35.14–36.41) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/2/invalid_false/AllIssues` | 38.32 (38.01–39.27) | 38.56 (37.72–38.87) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/2/invalid_false/Check` | 32.09 (32.04–32.74) | 32.2 (31.81–32.44) | 0.997× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/2/invalid_false/Validate` | 38.03 (37.37–43.41) | 38.02 (37.37–38.53) | 1.000× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/2/invalid_false/AllIssues` | 39.73 (38.37–40.72) | 39.77 (38.93–40.3) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/2/invalid_false/Check` | 32.23 (31.67–32.87) | 32.23 (31.88–33.12) | 1.000× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/2/invalid_false/Validate` | 50.74 (50.19–50.93) | 50.2 (49.86–50.91) | 1.011× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/2/invalid_false/AllIssues` | 51.98 (51.52–53.29) | 52.18 (51.69–52.6) | 0.996× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/2/invalid_false/Check` | 77.48 (76.75–84.97) | 83.34 (76.6–85.12) | 0.930× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/2/invalid_false/Validate` | 84.77 (83.94–86.72) | 86.15 (84.39–87.14) | 0.984× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/2/invalid_false/AllIssues` | 113.2 (111.2–114.4) | 112.8 (109.8–114.4) | 1.004× | overlap | 32 / 32 | 2 / 2 |
| `BenchmarkMapValueCopies/small/2/invalid_true/Check` | 24.22 (22.83–25.02) | 23.77 (23.36–24.94) | 1.019× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/2/invalid_true/Validate` | 85.59 (82.87–87.49) | 85.14 (83.75–87.76) | 1.005× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/small/2/invalid_true/AllIssues` | 96.85 (95.6–99.03) | 97.49 (96.02–98.83) | 0.993× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/boundary/2/invalid_true/Check` | 23.74 (23.28–24.34) | 23.33 (23.06–23.8) | 1.018× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/2/invalid_true/Validate` | 86.57 (83.98–91.4) | 85.97 (84.75–86.66) | 1.007× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/boundary/2/invalid_true/AllIssues` | 97.21 (94.23–100.5) | 98.05 (95.8–99.01) | 0.991× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large/2/invalid_true/Check` | 23.6 (23.19–23.95) | 23.52 (23–24.11) | 1.003× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/2/invalid_true/Validate` | 94.37 (92.31–114.5) | 94.47 (92.3–98.38) | 0.999× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/large/2/invalid_true/AllIssues` | 115.4 (112.3–137.3) | 114.5 (110.2–118.4) | 1.008× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/2/invalid_true/Check` | 76.9 (76.77–78.71) | 77.45 (76.56–77.61) | 0.993× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/2/invalid_true/Validate` | 86.76 (84.1–89.68) | 84.53 (83.62–88.63) | 1.026× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/2/invalid_true/AllIssues` | 170.3 (166.6–172.7) | 170.4 (166.9–172.9) | 0.999× | overlap | 80 / 80 | 4 / 4 |
| `BenchmarkMapValueCopies/small/3/invalid_false/Check` | 37.83 (37.01–38.31) | 37.85 (37.62–38.15) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/3/invalid_false/Validate` | 45.6 (44.79–46.07) | 45.31 (45.03–45.68) | 1.006× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/3/invalid_false/AllIssues` | 47.89 (47.27–48.36) | 47.22 (46.74–48.47) | 1.014× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/3/invalid_false/Check` | 36.9 (35.63–37.09) | 36.33 (36.2–37.44) | 1.016× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/3/invalid_false/Validate` | 48.29 (47.18–48.41) | 48.12 (47.22–48.91) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/3/invalid_false/AllIssues` | 49.67 (49.19–49.87) | 49.75 (49.09–49.92) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/3/invalid_false/Check` | 36.78 (36.3–37.05) | 36.59 (36.49–39.85) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/3/invalid_false/Validate` | 68.16 (67.4–70.23) | 68.45 (67.72–69.18) | 0.996× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/3/invalid_false/AllIssues` | 69.42 (68.87–70.64) | 70 (68.98–70.76) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/3/invalid_false/Check` | 75.85 (75.07–78.68) | 76.58 (74.77–78.71) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/3/invalid_false/Validate` | 100.5 (98.85–104.5) | 101.9 (101.2–102.7) | 0.986× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/3/invalid_false/AllIssues` | 168.5 (164–172.1) | 166.6 (164.2–169.1) | 1.011× | overlap | 48 / 48 | 3 / 3 |
| `BenchmarkMapValueCopies/small/3/invalid_true/Check` | 23.3 (22.91–23.96) | 23.28 (23.11–23.73) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/3/invalid_true/Validate` | 94.21 (93.21–95.96) | 95.28 (91.41–96.59) | 0.989× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/small/3/invalid_true/AllIssues` | 136.1 (135.1–138.8) | 135.7 (135.6–141.5) | 1.003× | overlap | 72 / 72 | 3 / 3 |
| `BenchmarkMapValueCopies/boundary/3/invalid_true/Check` | 23.01 (22.69–23.23) | 22.78 (22.35–23.79) | 1.010× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/3/invalid_true/Validate` | 97.84 (97.24–99.06) | 96.36 (95.25–98.03) | 1.015× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/boundary/3/invalid_true/AllIssues` | 138.2 (132–141.5) | 139.1 (136.8–140.2) | 0.994× | overlap | 72 / 72 | 3 / 3 |
| `BenchmarkMapValueCopies/large/3/invalid_true/Check` | 22.95 (22.81–23.21) | 23.03 (22.66–23.39) | 0.997× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/3/invalid_true/Validate` | 110.4 (107.9–119.3) | 109.2 (108.7–111.1) | 1.011× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/large/3/invalid_true/AllIssues` | 169.5 (166.3–193.4) | 168.4 (166.2–178.4) | 1.007× | overlap | 72 / 72 | 3 / 3 |
| `BenchmarkMapValueCopies/large_key_rule/3/invalid_true/Check` | 78.76 (75.11–81.03) | 77.32 (75.6–78.96) | 1.019× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/3/invalid_true/Validate` | 100.7 (98.26–106) | 100.4 (98.78–102.6) | 1.003× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/3/invalid_true/AllIssues` | 249.7 (245.3–258.2) | 242.7 (239.9–248.7) | 1.029× | overlap | 120 / 120 | 6 / 6 |
| `BenchmarkMapValueCopies/small/8/invalid_false/Check` | 45.79 (45.6–46.27) | 45.8 (45.39–46.43) | 1.000× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/8/invalid_false/Validate` | 163.6 (161.6–165) | 163.3 (160.4–164.8) | 1.002× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/8/invalid_false/AllIssues` | 162.3 (159.5–166.3) | 162.8 (159.9–169.5) | 0.997× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/8/invalid_false/Check` | 45.32 (43.46–46.35) | 44.43 (43.33–46.07) | 1.020× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/8/invalid_false/Validate` | 159.2 (157.1–164.9) | 162.1 (158.7–165.1) | 0.982× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/8/invalid_false/AllIssues` | 168.5 (167.4–170.9) | 171.3 (169–175.9) | 0.984× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/8/invalid_false/Check` | 44.02 (43.62–44.59) | 44.17 (43.01–44.49) | 0.997× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/8/invalid_false/Validate` | 163.9 (157.3–173.8) | 162.2 (161.1–171.3) | 1.010× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/8/invalid_false/AllIssues` | 161.4 (158.9–174.6) | 163.5 (158.8–171.9) | 0.987× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/8/invalid_false/Check` | 72.21 (71.03–74.32) | 72.23 (69.65–76.46) | 1.000× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/8/invalid_false/Validate` | 198.1 (195–201.6) | 200.2 (196.2–204.3) | 0.990× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/8/invalid_false/AllIssues` | 436.8 (424–464.1) | 437.1 (427.4–438.7) | 0.999× | overlap | 128 / 128 | 8 / 8 |
| `BenchmarkMapValueCopies/small/8/invalid_true/Check` | 13.28 (13.19–13.32) | 13.39 (13.13–13.55) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/8/invalid_true/Validate` | 205.2 (202.4–211) | 209.5 (201.8–212.9) | 0.979× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/small/8/invalid_true/AllIssues` | 434.5 (430.1–455.6) | 435.5 (432.8–448) | 0.998× | overlap | 192 / 192 | 8 / 8 |
| `BenchmarkMapValueCopies/boundary/8/invalid_true/Check` | 13.45 (13.39–13.63) | 13.44 (13.28–13.57) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/8/invalid_true/Validate` | 204.3 (202.3–216.1) | 204.5 (202.4–208.7) | 0.999× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/boundary/8/invalid_true/AllIssues` | 447.4 (434.1–457) | 444.9 (437.7–452) | 1.006× | overlap | 192 / 192 | 8 / 8 |
| `BenchmarkMapValueCopies/large/8/invalid_true/Check` | 13.32 (13.32–13.51) | 13.32 (13.09–13.41) | 1.000× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/8/invalid_true/Validate` | 214.1 (206.4–218.5) | 210.1 (206.6–211.9) | 1.019× | overlap | 56 / 56 | 2 / 2 |
| `BenchmarkMapValueCopies/large/8/invalid_true/AllIssues` | 458.2 (448.8–475.9) | 445.9 (433.8–456.7) | 1.028× | overlap | 192 / 192 | 8 / 8 |
| `BenchmarkMapValueCopies/large_key_rule/8/invalid_true/Check` | 73.05 (71.9–74.2) | 72.03 (70.46–74.28) | 1.014× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/8/invalid_true/Validate` | 196.7 (195.2–203.8) | 194.7 (194–197.8) | 1.010× | overlap | 48 / 48 | 2 / 2 |
| `BenchmarkMapValueCopies/large_key_rule/8/invalid_true/AllIssues` | 650.9 (638.8–670.6) | 653.7 (629–674.7) | 0.996× | overlap | 320 / 320 | 16 / 16 |
| `BenchmarkMapValueCopies/small/9/invalid_false/Check` | 85.18 (81.4–87.82) | 84.53 (83.39–86.93) | 1.008× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/9/invalid_false/Validate` | 367.4 (364.3–384.2) | 368.2 (338.5–371.9) | 0.998× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapValueCopies/small/9/invalid_false/AllIssues` | 372.3 (361.5–380) | 362.1 (335.4–373.3) | 1.028× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapValueCopies/boundary/9/invalid_false/Check` | 81.78 (78.36–83.83) | 81.55 (80.63–83.6) | 1.003× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/9/invalid_false/Validate` | 365.8 (355.9–381.6) | 363.4 (360.2–370) | 1.007× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapValueCopies/boundary/9/invalid_false/AllIssues` | 375.4 (365.9–384.1) | 375.8 (363.9–383.7) | 0.999× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapValueCopies/large/9/invalid_false/Check` | 82.9 (81.62–84.38) | 82.16 (80.74–85.22) | 1.009× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/9/invalid_false/Validate` | 362.7 (354.9–369.4) | 355.3 (335.6–365.8) | 1.021× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapValueCopies/large/9/invalid_false/AllIssues` | 358.1 (349.9–370.1) | 354 (338.3–356.6) | 1.012× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapValueCopies/large_key_rule/9/invalid_false/Check` | 80.27 (76.87–81.01) | 77.16 (76.73–80.61) | 1.040× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/9/invalid_false/Validate` | 317.6 (291.2–318.5) | 315.1 (308.5–322.3) | 1.008× | overlap | 192 / 192 | 3 / 3 |
| `BenchmarkMapValueCopies/large_key_rule/9/invalid_false/AllIssues` | 586.6 (575.2–591) | 585.3 (569.5–639.2) | 1.002× | overlap | 288 / 288 | 10 / 10 |
| `BenchmarkMapValueCopies/small/9/invalid_true/Check` | 23.46 (23.15–23.74) | 24.41 (23.41–24.6) | 0.961× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/9/invalid_true/Validate` | 356.7 (341.1–380.1) | 350.6 (344.4–352) | 1.017× | overlap | 200 / 200 | 3 / 3 |
| `BenchmarkMapValueCopies/small/9/invalid_true/AllIssues` | 611.1 (596.2–620) | 603 (588.4–609.5) | 1.013× | overlap | 360 / 360 | 10 / 10 |
| `BenchmarkMapValueCopies/boundary/9/invalid_true/Check` | 22.49 (22–22.55) | 23.16 (22.57–23.45) | 0.971× | cost | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/9/invalid_true/Validate` | 348.3 (321.8–358.4) | 344.4 (341.9–356.9) | 1.011× | overlap | 200 / 200 | 3 / 3 |
| `BenchmarkMapValueCopies/boundary/9/invalid_true/AllIssues` | 617.4 (601.4–627.6) | 608.2 (605.8–616) | 1.015× | overlap | 360 / 360 | 10 / 10 |
| `BenchmarkMapValueCopies/large/9/invalid_true/Check` | 23.19 (22.94–23.54) | 23.85 (23.34–24.37) | 0.972× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/9/invalid_true/Validate` | 322.9 (311.4–337.7) | 326.4 (315.4–332.7) | 0.989× | overlap | 200 / 200 | 3 / 3 |
| `BenchmarkMapValueCopies/large/9/invalid_true/AllIssues` | 589.3 (575.2–604.7) | 592.4 (576.6–614.6) | 0.995× | overlap | 360 / 360 | 10 / 10 |
| `BenchmarkMapValueCopies/large_key_rule/9/invalid_true/Check` | 78.88 (76.91–81.42) | 79.2 (77.74–79.43) | 0.996× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/9/invalid_true/Validate` | 311 (292.3–334.1) | 305.6 (304.1–326.4) | 1.018× | overlap | 192 / 192 | 3 / 3 |
| `BenchmarkMapValueCopies/large_key_rule/9/invalid_true/AllIssues` | 837.5 (802.1–910.5) | 837.5 (805.5–845) | 1.000× | overlap | 504 / 504 | 19 / 19 |
| `BenchmarkMapValueCopies/small/64/invalid_false/Check` | 476.6 (447.1–493.9) | 481.4 (446.6–494.8) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/64/invalid_false/Validate` | 3245 (3212–3294) | 3239 (3119–3257) | 1.002× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapValueCopies/small/64/invalid_false/AllIssues` | 3176 (3101–3279) | 3222 (3096–3292) | 0.986× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapValueCopies/boundary/64/invalid_false/Check` | 468.8 (428.4–479) | 466.1 (456.7–485.6) | 1.006× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/64/invalid_false/Validate` | 3278 (3179–3329) | 3226 (3181–3334) | 1.016× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapValueCopies/boundary/64/invalid_false/AllIssues` | 3353 (3193–3361) | 3246 (3223–3361) | 1.033× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapValueCopies/large/64/invalid_false/Check` | 461.6 (438.3–480.5) | 471.4 (441.3–496.5) | 0.979× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/64/invalid_false/Validate` | 3264 (3137–3423) | 3271 (3162–3317) | 0.998× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapValueCopies/large/64/invalid_false/AllIssues` | 3289 (3229–3321) | 3304 (3259–3376) | 0.995× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapValueCopies/large_key_rule/64/invalid_false/Check` | 90.57 (88.02–92.47) | 90.48 (89.33–91.76) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/64/invalid_false/Validate` | 2741 (2700–2861) | 2781 (2635–2909) | 0.986× | overlap | 1200 / 1200 | 3 / 3 |
| `BenchmarkMapValueCopies/large_key_rule/64/invalid_false/AllIssues` | 4895 (4811–5100) | 4919 (4857–5034) | 0.995× | overlap | 2176 / 2176 | 65 / 65 |
| `BenchmarkMapValueCopies/small/64/invalid_true/Check` | 23.78 (23.27–24.24) | 24.67 (24.14–24.91) | 0.964× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/small/64/invalid_true/Validate` | 2764 (2723–2860) | 2780 (2756–2898) | 0.994× | overlap | 1208 / 1208 | 3 / 3 |
| `BenchmarkMapValueCopies/small/64/invalid_true/AllIssues` | 4843 (4773–5106) | 4917 (4852–5074) | 0.985× | overlap | 2688 / 2688 | 65 / 65 |
| `BenchmarkMapValueCopies/boundary/64/invalid_true/Check` | 22.65 (22.57–23.46) | 23.27 (22.36–23.59) | 0.973× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/boundary/64/invalid_true/Validate` | 2840 (2786–3072) | 2789 (2701–2874) | 1.018× | overlap | 1208 / 1208 | 3 / 3 |
| `BenchmarkMapValueCopies/boundary/64/invalid_true/AllIssues` | 4959 (4831–5019) | 4995 (4836–5081) | 0.993× | overlap | 2688 / 2688 | 65 / 65 |
| `BenchmarkMapValueCopies/large/64/invalid_true/Check` | 23.35 (23.1–23.78) | 24.67 (23.63–25.25) | 0.946× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large/64/invalid_true/Validate` | 2805 (2726–2820) | 2763 (2737–2907) | 1.015× | overlap | 1208 / 1208 | 3 / 3 |
| `BenchmarkMapValueCopies/large/64/invalid_true/AllIssues` | 5063 (4972–5182) | 5055 (4950–5179) | 1.002× | overlap | 2688 / 2688 | 65 / 65 |
| `BenchmarkMapValueCopies/large_key_rule/64/invalid_true/Check` | 90.55 (90.07–94.74) | 91.14 (90.46–92.55) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapValueCopies/large_key_rule/64/invalid_true/Validate` | 2781 (2658–2884) | 2718 (2621–2856) | 1.023× | overlap | 1200 / 1200 | 3 / 3 |
| `BenchmarkMapValueCopies/large_key_rule/64/invalid_true/AllIssues` | 6563 (6372–6801) | 6667 (6520–6758) | 0.984× | overlap | 3712 / 3712 | 129 / 129 |

[Samples](bench-fixed-map-key-checks-copies-2026-10-12.txt), [medians](bench-fixed-map-key-checks-copies-2026-10-12.json), [environment](bench-fixed-map-key-checks-copies-2026-10-12.environment.json).

## sizes

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkMapSizes/0/valid/Check` | 3.966 (3.882–4.103) | 3.998 (3.989–4.15) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/0/valid/AllIssues` | 3.43 (3.355–3.519) | 3.387 (3.365–3.418) | 1.013× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/0/invalid/Check` | 3.982 (3.86–4.076) | 4.088 (3.954–4.394) | 0.974× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/0/invalid/AllIssues` | 3.417 (3.349–3.436) | 3.443 (3.331–3.454) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/1/valid/Check` | 27.63 (27.34–27.71) | 27.66 (27.07–28.08) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/1/valid/AllIssues` | 27.5 (27.12–28.19) | 27.4 (27.26–28.17) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/1/invalid/Check` | 24.24 (23.53–25.05) | 23.71 (23.12–24.92) | 1.022× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/1/invalid/AllIssues` | 54.68 (52.58–55.54) | 55.01 (52.15–55.69) | 0.994× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkMapSizes/2/valid/Check` | 32.78 (32.24–33.87) | 33.37 (32.04–34.04) | 0.982× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/2/valid/AllIssues` | 38.55 (38.39–39.16) | 39.25 (38.35–39.79) | 0.982× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/2/invalid/Check` | 23.51 (23.33–24.09) | 24.05 (23.28–24.36) | 0.978× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/2/invalid/AllIssues` | 92.05 (90.04–110.3) | 93.08 (89.38–93.45) | 0.989× | overlap | 32 / 32 | 2 / 2 |
| `BenchmarkMapSizes/3/valid/Check` | 38.02 (36.67–50.4) | 38.43 (37–38.57) | 0.989× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/3/valid/AllIssues` | 49.32 (48.66–50.95) | 49.72 (48.74–50.27) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/3/invalid/Check` | 23.12 (22.76–24.18) | 23.61 (23.03–23.65) | 0.979× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/3/invalid/AllIssues` | 127.6 (126.9–131) | 126.1 (123.5–175.1) | 1.012× | overlap | 48 / 48 | 3 / 3 |
| `BenchmarkMapSizes/8/valid/Check` | 49.06 (46.18–53.96) | 52.22 (46.97–54.68) | 0.939× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/8/valid/AllIssues` | 167.9 (165–171.2) | 169.2 (165.5–180.6) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/8/invalid/Check` | 13.34 (13.07–13.63) | 13.2 (13.19–15.96) | 1.011× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/8/invalid/AllIssues` | 427.5 (401–434.6) | 414.1 (409.9–497.9) | 1.032× | overlap | 128 / 128 | 8 / 8 |
| `BenchmarkMapSizes/9/valid/Check` | 87.71 (82.3–97.15) | 88.59 (84.05–95.75) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/9/valid/AllIssues` | 373.1 (347.3–400.7) | 372.5 (353.7–447.9) | 1.002× | overlap | 144 / 144 | 1 / 1 |
| `BenchmarkMapSizes/9/invalid/Check` | 23.74 (22.9–24.83) | 23.33 (23.02–23.85) | 1.018× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/9/invalid/AllIssues` | 587.7 (571.8–616.9) | 573 (553.3–773.3) | 1.026× | overlap | 288 / 288 | 10 / 10 |
| `BenchmarkMapSizes/64/valid/Check` | 499.9 (498.4–505.4) | 504 (462.5–510.7) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/64/valid/AllIssues` | 3307 (3237–3528) | 3293 (3254–3653) | 1.004× | overlap | 1152 / 1152 | 1 / 1 |
| `BenchmarkMapSizes/64/invalid/Check` | 23.83 (23.01–30.46) | 24.15 (23.01–24.41) | 0.987× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/64/invalid/AllIssues` | 4973 (4768–5104) | 4770 (4739–5016) | 1.043× | overlap | 2176 / 2176 | 65 / 65 |
| `BenchmarkMapSizes/1024/valid/Check` | 7888 (7750–8101) | 7939 (7778–8081) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/1024/valid/AllIssues` | 88414 (87474–90282) | 88710 (86656–90920) | 0.997× | overlap | 18432 / 18432 | 1 / 1 |
| `BenchmarkMapSizes/1024/invalid/Check` | 23.92 (23.7–24.19) | 23.99 (23.88–24.41) | 0.997× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapSizes/1024/invalid/AllIssues` | 112593 (110701–114081) | 112908 (110392–117414) | 0.997× | overlap | 34816 / 34816 | 1025 / 1025 |

[Samples](bench-fixed-map-key-checks-sizes-2026-10-12.txt), [medians](bench-fixed-map-key-checks-sizes-2026-10-12.json), [environment](bench-fixed-map-key-checks-sizes-2026-10-12.environment.json).

## paths

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkMapKeyCases/TestKeys:11831:run-1/Check` | 1.809 (1.785–1.817) | 1.792 (1.783–1.798) | 1.009× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-1/AllIssues` | 8.493 (8.462–8.818) | 8.612 (8.526–9.642) | 0.986× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-2/Check` | 1.808 (1.772–1.815) | 1.798 (1.79–1.821) | 1.006× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-2/AllIssues` | 5.101 (4.806–5.18) | 4.917 (4.877–5.346) | 1.037× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-3/Check` | 1.768 (1.756–1.795) | 1.782 (1.754–1.802) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-3/AllIssues` | 2.396 (2.261–2.424) | 2.351 (2.328–2.457) | 1.019× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-4/Check` | 1.807 (1.757–1.851) | 1.798 (1.786–1.809) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-4/AllIssues` | 5.104 (4.871–6.465) | 5.036 (4.887–5.16) | 1.014× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-5/Check` | 1.797 (1.758–1.825) | 1.805 (1.793–1.805) | 0.996× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-5/AllIssues` | 2.37 (2.336–2.452) | 2.454 (2.403–2.469) | 0.966× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-6/Check` | 1.801 (1.78–1.865) | 1.802 (1.785–1.896) | 0.999× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-6/AllIssues` | 2.804 (2.789–3.016) | 2.886 (2.847–3.047) | 0.972× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-7/Check` | 1.782 (1.75–1.823) | 1.793 (1.781–1.85) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11831:run-7/AllIssues` | 2.394 (2.35–2.426) | 2.478 (2.386–2.523) | 0.966× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-1/Check` | 74.5 (72.92–77.32) | 9.981 (9.907–10.05) | 7.464× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-1/AllIssues` | 72.36 (69.87–72.8) | 72.14 (71.39–74.91) | 1.003× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-2/Check` | 26.01 (25.59–26.99) | 6.268 (6.05–6.4) | 4.150× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-2/AllIssues` | 25.9 (25.53–26.27) | 26.12 (25.69–27.01) | 0.992× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-3/Check` | 1.771 (1.763–1.804) | 1.803 (1.762–1.832) | 0.982× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-3/AllIssues` | 1.848 (1.828–1.87) | 1.882 (1.816–1.949) | 0.982× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-4/Check` | 25.59 (24.92–25.78) | 3.23 (3.18–3.311) | 7.923× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-4/AllIssues` | 25.79 (25.08–25.9) | 25.66 (24.97–26.57) | 1.005× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-5/Check` | 1.812 (1.786–1.826) | 1.792 (1.778–1.808) | 1.011× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-5/AllIssues` | 1.905 (1.836–1.956) | 1.86 (1.832–1.961) | 1.024× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-6/Check` | 25.69 (25.4–26.6) | 3.109 (3.092–3.201) | 8.263× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-6/AllIssues` | 25.61 (24.93–25.7) | 25.88 (25.45–26.46) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-7/Check` | 1.789 (1.758–1.8) | 1.792 (1.761–1.809) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11850:run-7/AllIssues` | 1.846 (1.815–1.872) | 1.863 (1.835–1.934) | 0.991× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-1/Check` | 23.68 (23.33–24.38) | 1.91 (1.865–2.331) | 12.398× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-1/AllIssues` | 162.6 (158.9–167.6) | 160.5 (159.9–168.4) | 1.013× | overlap | 40 / 40 | 2 / 2 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-2/Check` | 23.51 (23.28–23.75) | 1.829 (1.793–1.861) | 12.854× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-2/AllIssues` | 70.91 (70.04–73.02) | 71.93 (71.22–74.78) | 0.986× | overlap | 24 / 24 | 1 / 1 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-3/Check` | 1.778 (1.771–1.808) | 1.796 (1.783–1.808) | 0.990× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-3/AllIssues` | 1.859 (1.815–1.884) | 1.863 (1.839–1.884) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-4/Check` | 23.36 (22.84–23.95) | 1.844 (1.821–1.93) | 12.668× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-4/AllIssues` | 64.99 (63.7–66.65) | 66.78 (65.07–68.23) | 0.973× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-5/Check` | 1.782 (1.763–1.797) | 1.792 (1.772–1.858) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-5/AllIssues` | 1.865 (1.842–2.039) | 1.893 (1.846–1.935) | 0.985× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-6/Check` | 25.87 (24.88–26.52) | 3.12 (3.065–3.142) | 8.292× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-6/AllIssues` | 25.7 (25.01–25.85) | 25.74 (25.3–25.96) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-7/Check` | 1.783 (1.766–1.798) | 1.793 (1.768–2.58) | 0.994× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11856:run-7/AllIssues` | 1.848 (1.816–1.927) | 1.906 (1.852–2.957) | 0.970× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-1/Check` | 23.66 (22.94–24.3) | 1.964 (1.835–2.148) | 12.047× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-1/AllIssues` | 167.5 (161.6–170.5) | 166.5 (163.5–223) | 1.006× | overlap | 40 / 40 | 2 / 2 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-2/Check` | 23.41 (23.23–24.24) | 1.861 (1.818–2.115) | 12.579× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-2/AllIssues` | 71.32 (70.34–72.69) | 71.89 (68.66–78.6) | 0.992× | overlap | 24 / 24 | 1 / 1 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-3/Check` | 1.777 (1.768–1.821) | 1.817 (1.795–1.843) | 0.978× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-3/AllIssues` | 1.872 (1.832–1.903) | 1.886 (1.839–1.949) | 0.993× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-4/Check` | 23.28 (22.87–24.36) | 1.847 (1.807–4.152) | 12.604× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-4/AllIssues` | 64.47 (63.65–67.42) | 66.05 (65.08–86.33) | 0.976× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-5/Check` | 1.801 (1.757–1.826) | 1.797 (1.775–1.908) | 1.002× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-5/AllIssues` | 1.854 (1.844–1.899) | 1.852 (1.832–2.038) | 1.001× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-6/Check` | 25.9 (25–26.4) | 3.1 (3.004–3.254) | 8.355× | gain | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-6/AllIssues` | 25.59 (24.99–26.08) | 25.33 (24.73–26.2) | 1.010× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-7/Check` | 1.785 (1.774–1.81) | 1.813 (1.784–1.965) | 0.985× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapKeyCases/TestKeys:11913:run-7/AllIssues` | 1.872 (1.841–2.024) | 1.875 (1.866–1.91) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/empty/Check` | 22.69 (22.48–23.44) | 23.18 (23.04–23.61) | 0.979× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/empty/AllIssues` | 33.15 (32.22–33.52) | 33.56 (32.21–34.19) | 0.988× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/plain/Check` | 25.28 (25.1–25.35) | 25.19 (24.69–25.59) | 1.004× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/plain/AllIssues` | 56.93 (54.94–57.18) | 57.15 (55.74–58.33) | 0.996× | overlap | 16 / 16 | 1 / 1 |
| `BenchmarkMapPathKeys/slash/Check` | 23.67 (23.35–24.34) | 23.72 (23.32–24.35) | 0.998× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/slash/AllIssues` | 81.43 (79.6–82.79) | 82.39 (82.06–84.79) | 0.988× | overlap | 24 / 24 | 2 / 2 |
| `BenchmarkMapPathKeys/tilde/Check` | 23.71 (23.2–24.63) | 24.78 (24.13–25.23) | 0.957× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/tilde/AllIssues` | 80.13 (79.21–81.74) | 82.44 (81.45–83.01) | 0.972× | overlap | 24 / 24 | 2 / 2 |
| `BenchmarkMapPathKeys/both/Check` | 24.57 (23.7–25.22) | 24.4 (24.25–25.36) | 1.007× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/both/AllIssues` | 80.73 (79.43–81.8) | 81.19 (78.11–89.21) | 0.994× | overlap | 40 / 40 | 2 / 2 |
| `BenchmarkMapPathKeys/unicode/Check` | 28.16 (27.57–28.72) | 27.69 (27.22–30.21) | 1.017× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/unicode/AllIssues` | 85.42 (83.92–87.62) | 87.13 (86.45–94.26) | 0.980× | overlap | 24 / 24 | 2 / 2 |
| `BenchmarkMapPathKeys/invalid_utf8/Check` | 25.23 (24.02–25.36) | 24.42 (24.14–26.59) | 1.033× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/invalid_utf8/AllIssues` | 84.26 (83.57–85.13) | 86.39 (85.15–91.06) | 0.975× | cost | 24 / 24 | 2 / 2 |
| `BenchmarkMapPathKeys/long/Check` | 211.4 (207.4–214.5) | 214.6 (211.4–219.4) | 0.985× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/long/AllIssues` | 375.1 (367.9–407.9) | 383.2 (379.6–399.7) | 0.979× | overlap | 704 / 704 | 1 / 1 |
| `BenchmarkMapPathKeys/long_escaped/Check` | 141.1 (139.4–143.9) | 146.2 (141.3–148.7) | 0.965× | overlap | 0 / 0 | 0 / 0 |
| `BenchmarkMapPathKeys/long_escaped/AllIssues` | 1235 (1209–1274) | 1243 (1215–1363) | 0.994× | overlap | 1984 / 1984 | 3 / 3 |

[Samples](bench-fixed-map-key-checks-paths-2026-10-12.txt), [medians](bench-fixed-map-key-checks-paths-2026-10-12.json), [environment](bench-fixed-map-key-checks-paths-2026-10-12.environment.json).

## boundary-repeat

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkMapValueCopies/boundary/9/invalid_true/Check` | 24.06 (23.61–28.98) | 28.5 (23.78–29.53) | 0.844× | overlap | 0 / 0 | 0 / 0 |

[Samples](bench-fixed-map-key-checks-boundary-repeat-2026-10-12.txt), [medians](bench-fixed-map-key-checks-boundary-repeat-2026-10-12.json), [environment](bench-fixed-map-key-checks-boundary-repeat-2026-10-12.environment.json).

## path-repeat

| Case | Before ns | After ns | Before / after | Range result | Bytes before / after | Allocations before / after |
| --- | ---: | ---: | ---: | --- | ---: | ---: |
| `BenchmarkMapPathKeys/invalid_utf8/AllIssues` | 85.84 (84.36–95.49) | 85.6 (83.83–87.08) | 1.003× | overlap | 24 / 24 | 2 / 2 |

[Samples](bench-fixed-map-key-checks-path-repeat-2026-10-12.txt), [medians](bench-fixed-map-key-checks-path-repeat-2026-10-12.json), [environment](bench-fixed-map-key-checks-path-repeat-2026-10-12.environment.json).

