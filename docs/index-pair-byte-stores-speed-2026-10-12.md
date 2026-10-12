# Direct index byte stores speed

Candidate `60e4fe4` writes the three single-digit index bytes directly into the existing 16-byte path buffer. Baseline is PR #10 at `925e75e`. Short paths avoid the temporary index array and its copy. Long fragments and larger or negative indices retain their prior formatter. No generator or model changes are needed.

The two-second interface repeat improves invalid complete diagnostics from 135.7 to 120.4 ns, or 1.127×, with separate ranges (133.1–139.0 and 117.9–122.2 ns). The first two-second run has overlapping ranges, with medians 148.4 and 133.4 ns. The 500ms array diagnostic case improves from 84.82 to 74.92 ns, or 1.132×, with separate ranges. Other medians and every sample remain below. No control has separate slower ranges. All allocation and byte counts are unchanged.

All four modules pass generation, normal tests, race checks, and vet. Importer and generated source checks pass. Native mode, map, time, and pair-path fuzzing pass. The pair fuzzer executes 1,206,946 inputs. All 1,685 case records match the reused immutable report byte for byte. Acceptance differences remain 22 and issue-list differences remain four. Coverage is 713 of 730 runtime statements, or 97.67%. See [checks](index-pair-byte-stores-checks-2026-10-12.txt) and [case evidence](index-pair-byte-stores-case-evidence-2026-10-12.json).

Timing uses sealed before and after binaries in five alternating serial rounds at GOMAXPROCS=1. Struct controls use 500ms, path and index controls use 100ms, and the two target runs use two seconds. This report contains 116 pairs, 232 medians, and 1160 samples. Every source hash matches the candidate. Fuzzing and correctness finish before timing. Ranges are sample ranges, not latency percentiles. The workstation is not CPU pinned.

The full [coverage and speed matrix](upstream-matrix.md) now records this candidate. All 7,680 samples produce 1,536 five-sample medians. All 371 input groups match PR #10. Source hashes, case records, coverage profiles, and the pinned upstream module pass the builder gates. Interface diagnostics is 122.5 ns. Map-key diagnostics is now slowest at 135.1 ns, followed by nested diagnostics at 124.3 ns. See [full samples](bench-upstream-index-pair-byte-stores-2026-10-12.txt), [medians](bench-upstream-index-pair-byte-stores-2026-10-12.json), and [environment](bench-upstream-index-pair-byte-stores-2026-10-12.environment.json).

## Focus

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 148.4 | 133.4 | 1.112× | 141.5–152.1 | 125.6–147.1 | 96 / 96 | 6 / 6 |

[Samples](bench-index-pair-byte-stores-focus-2026-10-12.txt), [medians](bench-index-pair-byte-stores-focus-2026-10-12.json), [environment](bench-index-pair-byte-stores-focus-2026-10-12.environment.json).

## Structs

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestArrayDiveValidation/invalid/Check/Velo | 5.165 | 5.119 | 1.009× | 5.07–6.676 | 5.054–5.175 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestArrayDiveValidation/invalid/AllIssues/Velo | 84.82 | 74.92 | 1.132× | 82.33–103.6 | 74.23–77.12 | 53 / 53 | 3 / 3 |
| UpstreamStructs/TestGtField/invalid/Check/Velo | 15.44 | 15.03 | 1.027× | 15.13–19.16 | 14.97–15.35 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestGtField/invalid/AllIssues/Velo | 18.04 | 17.2 | 1.049× | 17.02–20.17 | 17.12–18.27 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestGtField/valid/Check/Velo | 15.94 | 15.21 | 1.048× | 15.54–17.69 | 15.14–15.76 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestGtField/valid/AllIssues/Velo | 17.33 | 17 | 1.019× | 17.15–21.29 | 16.7–17.6 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 5.391 | 5.331 | 1.011× | 5.072–7.798 | 4.935–5.644 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 137.5 | 119.9 | 1.147× | 135.3–163.4 | 118.7–157 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.53 | 4.459 | 1.016× | 4.448–5.002 | 4.413–5.111 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.293 | 5.216 | 1.015× | 5.26–5.984 | 5.196–5.95 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 21.98 | 21.47 | 1.024× | 21.41–24 | 21.16–22.37 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 136.4 | 135 | 1.010× | 132.7–158.4 | 133.8–138.8 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 82.78 | 79.36 | 1.043× | 79.37–93.6 | 78.5–81.83 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 84.28 | 82.7 | 1.019× | 82.37–96.44 | 82.41–84.19 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.58 | 51.67 | 1.018× | 51.3–60.12 | 50.97–52.6 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 127.3 | 122.4 | 1.040× | 121.4–146.2 | 120.7–125.4 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 64.42 | 63.46 | 1.015× | 62.93–72.98 | 62.93–64.97 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 68.24 | 67.51 | 1.011× | 67.14–75.39 | 65.98–72.14 | 0 / 0 | 0 / 0 |

[Samples](bench-index-pair-byte-stores-structs-2026-10-12.txt), [medians](bench-index-pair-byte-stores-structs-2026-10-12.json), [environment](bench-index-pair-byte-stores-structs-2026-10-12.environment.json).

## Paths

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| PointerIndexPairs/empty/0_9 | 11.97 | 10 | 1.197× | 11.39–12.24 | 9.835–10.52 | 3 / 3 | 1 / 1 |
| PointerIndexPairs/empty/9_10 | 22.93 | 23.26 | 0.986× | 21.88–26.95 | 22.36–24.72 | 4 / 4 | 1 / 1 |
| PointerIndexPairs/empty/100_1024 | 40.09 | 39.36 | 1.019× | 39.03–45.87 | 38.85–43.63 | 16 / 16 | 3 / 3 |
| PointerIndexPairs/empty/-1_9 | 30.02 | 29.85 | 1.006× | 29.77–36.88 | 28.81–31.42 | 8 / 8 | 2 / 2 |
| PointerIndexPairs/field/0_9 | 15.67 | 13.99 | 1.120× | 14.92–18.98 | 13.06–14.87 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/field/9_10 | 27.39 | 27.68 | 0.990× | 26.39–30.27 | 26.3–29.16 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/field/100_1024 | 46.45 | 45.3 | 1.025× | 46.06–50.96 | 43.09–57.17 | 24 / 24 | 3 / 3 |
| PointerIndexPairs/field/-1_9 | 34.77 | 34.54 | 1.007× | 33.18–41.44 | 32.95–38.23 | 16 / 16 | 2 / 2 |
| PointerIndexPairs/child/0_9 | 15.98 | 14.59 | 1.095× | 15.31–33.29 | 13.33–15.01 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/child/9_10 | 26.07 | 26.05 | 1.001× | 25.04–29.07 | 25.55–29.85 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/child/100_1024 | 45.55 | 44.66 | 1.020× | 44.6–47.26 | 43.91–66.95 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/child/-1_9 | 34.64 | 35.25 | 0.983× | 31.77–35.75 | 33.11–38.5 | 18 / 18 | 2 / 2 |
| PointerIndexPairs/unicode/0_9 | 15.49 | 14.45 | 1.072× | 14.95–15.61 | 13.49–15.44 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/unicode/9_10 | 25.99 | 25.93 | 1.002× | 25.6–26.51 | 25.17–55.73 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/unicode/100_1024 | 46.04 | 45.78 | 1.006× | 45.21–46.94 | 45.74–66.75 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/unicode/-1_9 | 34.21 | 34.59 | 0.989× | 32.91–35.09 | 33.46–35.95 | 18 / 18 | 2 / 2 |
| PointerIndexPairs/invalid_utf8/0_9 | 15.58 | 13.8 | 1.129× | 15.16–16.22 | 13.25–15.65 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/invalid_utf8/9_10 | 26.9 | 27.49 | 0.979× | 26.7–28.13 | 26.57–27.65 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/invalid_utf8/100_1024 | 48.43 | 48.3 | 1.003× | 46.72–49.59 | 47.79–52.7 | 24 / 24 | 3 / 3 |
| PointerIndexPairs/invalid_utf8/-1_9 | 35.13 | 34.44 | 1.020× | 31.6–35.62 | 33.81–35.85 | 16 / 16 | 2 / 2 |
| PointerIndexPairs/prefix_12/0_9 | 15.23 | 13.38 | 1.138× | 14.71–15.55 | 13.05–14.64 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/prefix_12/9_10 | 25.02 | 25.33 | 0.988× | 24.51–29.96 | 24.22–26.09 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/prefix_12/100_1024 | 45.84 | 45.69 | 1.003× | 44.2–50.41 | 44.68–79.13 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/prefix_12/-1_9 | 33.51 | 32.62 | 1.027× | 31.67–37.51 | 31.96–41.54 | 18 / 18 | 2 / 2 |
| PointerIndexPairs/prefix_13/0_9 | 14.33 | 12.41 | 1.155× | 13.82–15.12 | 12.13–22.71 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/prefix_13/9_10 | 26.32 | 25.65 | 1.026× | 24.51–26.87 | 25.37–41.46 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/prefix_13/100_1024 | 47.07 | 46.2 | 1.019× | 44.38–48.34 | 45.54–55.11 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/prefix_13/-1_9 | 34.39 | 33.5 | 1.027× | 33.3–35.52 | 32.73–34.52 | 26 / 26 | 2 / 2 |
| PointerIndexPairs/prefix_14/0_9 | 20.81 | 20.45 | 1.018× | 20.26–21.19 | 20.14–22.81 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/prefix_14/9_10 | 25.69 | 25.15 | 1.021× | 24.16–28.36 | 24.27–35.15 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/prefix_14/100_1024 | 45.87 | 45.76 | 1.002× | 44.62–47.52 | 44.39–66.9 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/prefix_14/-1_9 | 33.77 | 32.67 | 1.034× | 32.94–35.25 | 32.47–39.25 | 26 / 26 | 2 / 2 |
| PointerIndexPairs/suffix_13/0_9 | 14.44 | 12.71 | 1.136× | 13.84–14.97 | 12.19–18.4 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/suffix_13/9_10 | 26.76 | 26.35 | 1.016× | 26.18–27.7 | 25.36–32.03 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/suffix_13/100_1024 | 46.05 | 45.75 | 1.007× | 45.24–48.26 | 43.62–49.13 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/suffix_13/-1_9 | 35.31 | 33.74 | 1.047× | 33.66–39.78 | 33.14–36.78 | 26 / 26 | 2 / 2 |
| PointerIndexPairs/suffix_14/0_9 | 21.06 | 20.96 | 1.005× | 20.32–24.33 | 20.2–42.62 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/suffix_14/9_10 | 26.51 | 26.42 | 1.003× | 25.43–30.45 | 25.2–81.37 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/suffix_14/100_1024 | 45.73 | 45.54 | 1.004× | 45.07–54.17 | 44.03–106.9 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/suffix_14/-1_9 | 35.11 | 34.52 | 1.017× | 33.82–37.71 | 32.9–165.9 | 26 / 26 | 2 / 2 |
| PointerIndexPairs/split_13/0_9 | 15.46 | 13.49 | 1.146× | 14.75–19.64 | 13.06–69.82 | 16 / 16 | 1 / 1 |
| PointerIndexPairs/split_13/9_10 | 27.4 | 27.73 | 0.988× | 26.69–31.33 | 26.62–50.93 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/split_13/100_1024 | 45.42 | 47.84 | 0.949× | 43.75–47.05 | 44.46–102.9 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/split_13/-1_9 | 35.84 | 35.47 | 1.010× | 34.87–38 | 33.42–65.58 | 26 / 26 | 2 / 2 |
| PointerIndexPairs/split_14/0_9 | 22.17 | 21.15 | 1.048× | 20.86–23.86 | 20.56–30 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/split_14/9_10 | 26.5 | 26.31 | 1.007× | 26.19–28.09 | 26.21–35.27 | 24 / 24 | 1 / 1 |
| PointerIndexPairs/split_14/100_1024 | 45.39 | 45.21 | 1.004× | 43.99–47.04 | 43.42–58.12 | 32 / 32 | 3 / 3 |
| PointerIndexPairs/split_14/-1_9 | 35.54 | 34.45 | 1.032× | 34.74–37.58 | 34.29–59.09 | 26 / 26 | 2 / 2 |
| PointerIndexPairs/long/0_9 | 80.55 | 75.72 | 1.064× | 80.07–96.25 | 73.9–302.3 | 1024 / 1024 | 1 / 1 |
| PointerIndexPairs/long/9_10 | 81.88 | 80.5 | 1.017× | 81.44–95.25 | 79.99–195.8 | 1024 / 1024 | 1 / 1 |
| PointerIndexPairs/long/100_1024 | 102.8 | 98.26 | 1.046× | 99.17–110 | 97.75–157.2 | 1032 / 1032 | 3 / 3 |
| PointerIndexPairs/long/-1_9 | 91.01 | 89.08 | 1.022× | 90.32–93.62 | 85.65–119.8 | 1026 / 1026 | 2 / 2 |

[Samples](bench-index-pair-byte-stores-paths-2026-10-12.txt), [medians](bench-index-pair-byte-stores-paths-2026-10-12.json), [environment](bench-index-pair-byte-stores-paths-2026-10-12.environment.json).

## Indices

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| NestedIndexPaths/0_0/valid/Check | 2.041 | 2.041 | 1.000× | 1.99–2.092 | 2.005–2.092 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_0/valid/AllIssues | 3.333 | 3.311 | 1.007× | 3.254–3.37 | 3.257–3.322 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_0/invalid/Check | 1.841 | 1.825 | 1.009× | 1.819–1.945 | 1.787–1.971 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_0/invalid/AllIssues | 22.56 | 20.71 | 1.089× | 21.52–23.24 | 19.52–23.25 | 16 / 16 | 1 / 1 |
| NestedIndexPaths/0_9/valid/Check | 4.976 | 5.007 | 0.994× | 4.883–5.086 | 4.953–5.207 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_9/valid/AllIssues | 11.62 | 11.72 | 0.991× | 11.58–11.84 | 11.56–13.65 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_9/invalid/Check | 4.822 | 4.827 | 0.999× | 4.786–4.888 | 4.782–5.123 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_9/invalid/AllIssues | 30.68 | 29.36 | 1.045× | 29.79–31.16 | 28.87–31.25 | 16 / 16 | 1 / 1 |
| NestedIndexPaths/9_9/valid/Check | 8.119 | 8.193 | 0.991× | 7.905–8.177 | 7.948–8.27 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/9_9/valid/AllIssues | 15.56 | 15.56 | 1.000× | 15.31–15.71 | 15.3–16.31 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/9_9/invalid/Check | 7.207 | 7.324 | 0.984× | 7.083–7.382 | 6.934–7.821 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/9_9/invalid/AllIssues | 35.72 | 34.29 | 1.042× | 35.1–55.84 | 33.47–36.01 | 16 / 16 | 1 / 1 |
| NestedIndexPaths/0_10/valid/Check | 5.359 | 5.381 | 0.996× | 5.33–11.38 | 5.315–5.58 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_10/valid/AllIssues | 12.78 | 12.66 | 1.009× | 12.73–15.86 | 12.55–12.99 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_10/invalid/Check | 5.227 | 5.185 | 1.008× | 5.186–5.33 | 5.132–5.364 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_10/invalid/AllIssues | 42.3 | 42.83 | 0.988× | 42.06–44.04 | 40.96–45.3 | 16 / 16 | 1 / 1 |
| NestedIndexPaths/10_10/valid/Check | 8.887 | 8.759 | 1.015× | 8.435–9.041 | 8.475–9.079 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/10_10/valid/AllIssues | 17.51 | 17.17 | 1.020× | 16.92–18.18 | 16.97–20.26 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/10_10/invalid/Check | 8.274 | 8.144 | 1.016× | 7.979–10.12 | 7.963–8.411 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/10_10/invalid/AllIssues | 48.39 | 48.22 | 1.004× | 47.05–59.14 | 48.09–49.33 | 24 / 24 | 1 / 1 |
| NestedIndexPaths/0_99/valid/Check | 44.87 | 44.87 | 1.000× | 44.11–47.06 | 44.18–45.53 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_99/valid/AllIssues | 110.6 | 110 | 1.005× | 109.5–118.2 | 109.5–113.6 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_99/invalid/Check | 45.77 | 45.41 | 1.008× | 45.39–51.58 | 45.37–48.99 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_99/invalid/AllIssues | 147 | 148.4 | 0.991× | 145.3–154.7 | 141.8–155.8 | 16 / 16 | 1 / 1 |
| NestedIndexPaths/99_99/valid/Check | 87.08 | 84.53 | 1.030× | 83.11–88.46 | 82.15–85.77 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/99_99/valid/AllIssues | 164.1 | 163.4 | 1.004× | 163.4–177.6 | 160.4–166.1 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/99_99/invalid/Check | 86.1 | 85.35 | 1.009× | 85.14–91.38 | 84.2–87.59 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/99_99/invalid/AllIssues | 199.5 | 203.3 | 0.981× | 197.9–205.5 | 197.1–319.8 | 24 / 24 | 1 / 1 |
| NestedIndexPaths/0_100/valid/Check | 45.36 | 44.92 | 1.010× | 44.73–49.29 | 44.79–92.83 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_100/valid/AllIssues | 114 | 112.1 | 1.017× | 110.4–115.4 | 110.2–121.1 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_100/invalid/Check | 45.41 | 45.48 | 0.998× | 44.7–46.57 | 44.37–45.68 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_100/invalid/AllIssues | 160.5 | 160.1 | 1.002× | 153.7–166 | 151.8–189.9 | 27 / 27 | 2 / 2 |
| NestedIndexPaths/100_100/valid/Check | 85.8 | 85.65 | 1.002× | 83.72–91.38 | 83.5–86.24 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/100_100/valid/AllIssues | 164.6 | 166.4 | 0.989× | 163.7–232.6 | 162.3–167.7 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/100_100/invalid/Check | 90.13 | 90.04 | 1.001× | 88.89–378.9 | 89.6–91.56 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/100_100/invalid/AllIssues | 222.2 | 222.7 | 0.998× | 219.2–1850 | 219.8–226 | 30 / 30 | 3 / 3 |
| NestedIndexPaths/0_1024/valid/Check | 400.9 | 398.7 | 1.006× | 393.9–442.3 | 395.9–401.4 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_1024/valid/AllIssues | 1061 | 1060 | 1.001× | 1045–1090 | 1047–1073 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_1024/invalid/Check | 402.3 | 404 | 0.996× | 400.5–422 | 393.1–429 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/0_1024/invalid/AllIssues | 1105 | 1122 | 0.985× | 1081–1121 | 1080–1144 | 28 / 28 | 2 / 2 |
| NestedIndexPaths/1024_1024/valid/Check | 771.5 | 781 | 0.988× | 756.6–806.2 | 755.3–797.1 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/1024_1024/valid/AllIssues | 1608 | 1615 | 0.996× | 1603–1858 | 1583–1660 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/1024_1024/invalid/Check | 778.2 | 777.5 | 1.001× | 772.9–792.4 | 766.2–787.1 | 0 / 0 | 0 / 0 |
| NestedIndexPaths/1024_1024/invalid/AllIssues | 1670 | 1674 | 0.998× | 1652–1677 | 1660–1685 | 32 / 32 | 3 / 3 |

[Samples](bench-index-pair-byte-stores-indices-2026-10-12.txt), [medians](bench-index-pair-byte-stores-indices-2026-10-12.json), [environment](bench-index-pair-byte-stores-indices-2026-10-12.environment.json).

## Repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 135.7 | 120.4 | 1.127× | 133.1–139 | 117.9–122.2 | 96 / 96 | 6 / 6 |

[Samples](bench-index-pair-byte-stores-repeat-2026-10-12.txt), [medians](bench-index-pair-byte-stores-repeat-2026-10-12.json), [environment](bench-index-pair-byte-stores-repeat-2026-10-12.environment.json).
