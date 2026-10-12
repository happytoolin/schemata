# Known map key count speed

Candidate aeb1f7a changes the generator's fallback key collector. It sizes the key slice to len(map), writes keys by index, and stops after that count. It skips the buffer and iterator for an empty map. The eight-key stack buffer, sorting, and later value loads remain. Baseline is PR #11 at 2fcd220. All generated code comes from normal generation.

The three-second Keys repeat improves invalid complete diagnostics from 136.0 to 128.4 ns, or 1.059×, with separate ranges (132.5–138.2 and 126.4–131.2 ns). The struct control run confirms a 134.5 to 129.9 ns gain (1.035×), with separate ranges. The first two-second run has overlapping ranges. Empty key-only complete diagnostics improves from 6.495 to 2.612 ns, or 2.487×, with separate ranges. Allocation and byte counts are unchanged throughout.

Two eight-entry boundary controls have initial slower medians with separate ranges: 163.1 to 173.5 ns for valid complete diagnostics and 438.8 to 453.3 ns for invalid complete diagnostics. Their one-second repeats overlap: 164.1 to 170.0 ns and 441.3 to 443.9 ns. All five BoundaryMap method bodies are source-identical. The timing cause is unproved. No other final control has separate slower ranges. All initial samples and repeats remain below. The earlier candidate and its empty-map cost remain in [the initial trial report](map-key-count-initial-trial-2026-10-12.md).

All four modules pass generation, tests, race checks, and vet. Importer and generated source checks pass. Mode, map, time, and entry-order fuzzing pass. All 1,685 case records are byte-identical to the reused immutable report. Acceptance differences remain 22 and issue-list differences four. All 664 generated Check methods are source-identical. Runtime coverage remains 713/730 statements (97.67%). See [checks](map-key-count-zero-checks-2026-10-12.txt), [case evidence](map-key-count-zero-case-evidence-2026-10-12.json), and [source evidence](map-key-count-zero-source-evidence-2026-10-12.json).

The [profile and plan](map-key-count-plan-2026-10-12.md) select the trial. Timing uses sealed binaries, five alternating serial rounds, and GOMAXPROCS=1. This report contains 301 pairs, 602 medians, and 3010 samples. Source hashes match the final candidate. Correctness, fuzzing, and profiling finish before timing. Ranges are sample ranges, not latency percentiles. The workstation is not CPU pinned.

The full [coverage and speed matrix](upstream-matrix.md) now records this candidate. All 7,680 samples produce 1,536 five-sample medians. All 371 input groups match PR #11. Source hashes, case records, coverage profiles, and the pinned upstream module pass the builder gates. Keys diagnostics is 128.7 ns and remains slowest. Nested diagnostics is 123.0 ns and interface diagnostics is 119.3 ns. See [full samples](bench-upstream-map-key-count-zero-2026-10-12.txt), [medians](bench-upstream-map-key-count-zero-2026-10-12.json), and [environment](bench-upstream-map-key-count-zero-2026-10-12.environment.json).

## Focus

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 138.2 | 130 | 1.063× | 136.9–152.7 | 129.5–138.1 | 26 / 26 | 1 / 1 |

[Samples](bench-map-key-count-zero-focus-2026-10-12.txt), [medians](bench-map-key-count-zero-focus-2026-10-12.json), [environment](bench-map-key-count-zero-focus-2026-10-12.environment.json).

## Empty

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 6.495 | 2.612 | 2.487× | 6.402–6.74 | 2.545–3.091 | 0 / 0 | 0 / 0 |

[Samples](bench-map-key-count-zero-empty-2026-10-12.txt), [medians](bench-map-key-count-zero-empty-2026-10-12.json), [environment](bench-map-key-count-zero-empty-2026-10-12.environment.json).

## Structs

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 4.931 | 4.879 | 1.011× | 4.872–6.141 | 4.796–5.265 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 120.1 | 118.6 | 1.013× | 117.2–127.6 | 116.6–129.5 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.441 | 4.484 | 0.990× | 4.417–4.63 | 4.424–5.957 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.214 | 5.22 | 0.999× | 5.161–5.256 | 5.186–5.23 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 21.47 | 21.66 | 0.991× | 21.28–21.57 | 21.37–21.92 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 134.5 | 129.9 | 1.035× | 133.4–135.9 | 128.4–132.5 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 79.21 | 81.29 | 0.974× | 78.93–81.01 | 80.34–81.58 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 82.85 | 80.78 | 1.026× | 81.33–84.64 | 78.49–81.13 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.27 | 29.32 | 0.998× | 29.1–29.51 | 28.94–32.78 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 92.44 | 92.74 | 0.997× | 90.77–93.13 | 92.67–95.43 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 57.32 | 56.82 | 1.009× | 56.13–58.04 | 56.21–57.8 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 58 | 58.35 | 0.994× | 56.4–58.27 | 57.82–58.94 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/Check/Velo | 31.68 | 31.85 | 0.995× | 31.2–31.81 | 31.45–32.14 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo | 68.13 | 68.65 | 0.992× | 66.25–68.65 | 67.16–69.44 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/valid/Check/Velo | 32.93 | 33.08 | 0.995× | 32.35–33.2 | 32.46–33.7 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/valid/AllIssues/Velo | 33.51 | 34.46 | 0.972× | 32.87–34.18 | 33.4–34.71 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 34.72 | 35.26 | 0.985× | 34.29–35.25 | 34.96–35.55 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 81.72 | 82.73 | 0.988× | 81.18–83.19 | 80.87–84.55 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.82 | 53 | 0.997× | 51.46–57.47 | 52.68–53.53 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 126.9 | 123.2 | 1.030× | 120.2–127.1 | 120.1–124.7 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 64.26 | 65.09 | 0.987× | 64.1–67.58 | 62.76–65.77 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 68.55 | 67.5 | 1.016× | 66.51–69.97 | 66.64–69.59 | 0 / 0 | 0 / 0 |

[Samples](bench-map-key-count-zero-structs-2026-10-12.txt), [medians](bench-map-key-count-zero-structs-2026-10-12.json), [environment](bench-map-key-count-zero-structs-2026-10-12.environment.json).

## Copies

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/small/0/invalid_false/Check | 3.967 | 3.85 | 1.030× | 3.924–4.119 | 3.751–4.026 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/Validate | 2.299 | 2.284 | 1.007× | 2.241–2.373 | 2.245–2.311 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/AllIssues | 3.196 | 3.17 | 1.008× | 3.124–3.206 | 3.108–3.222 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Check | 3.942 | 3.998 | 0.986× | 3.835–4.063 | 3.878–4.11 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Validate | 2.343 | 2.302 | 1.018× | 2.327–2.408 | 2.261–2.368 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/AllIssues | 3.3 | 3.188 | 1.035× | 3.184–3.961 | 3.139–3.26 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Check | 4.027 | 3.922 | 1.027× | 3.843–4.084 | 3.833–4.057 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Validate | 6.256 | 2.57 | 2.434× | 6.158–6.33 | 2.502–2.658 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/AllIssues | 6.539 | 2.59 | 2.525× | 6.406–6.625 | 2.562–2.694 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Check | 4.128 | 3.958 | 1.043× | 3.799–4.159 | 3.801–4.115 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Validate | 6.219 | 2.548 | 2.441× | 6.203–6.285 | 2.499–2.575 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/AllIssues | 6.446 | 2.549 | 2.529× | 6.418–6.498 | 2.536–2.581 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Check | 3.936 | 3.948 | 0.997× | 3.808–4.301 | 3.848–3.969 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Validate | 2.271 | 2.287 | 0.993× | 2.262–2.384 | 2.238–2.365 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/AllIssues | 3.173 | 3.195 | 0.993× | 3.138–3.294 | 3.105–3.31 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Check | 4.051 | 4.013 | 1.009× | 3.961–4.092 | 3.851–6.598 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Validate | 2.428 | 2.447 | 0.992× | 2.254–2.493 | 2.278–3.323 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/AllIssues | 3.187 | 3.203 | 0.995× | 3.136–4.426 | 3.146–4.505 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Check | 3.964 | 3.96 | 1.001× | 3.872–5.569 | 3.82–4.194 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Validate | 6.13 | 2.562 | 2.393× | 6.102–6.537 | 2.514–2.581 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/AllIssues | 6.453 | 2.658 | 2.428× | 6.426–6.91 | 2.636–2.73 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Check | 4.042 | 3.915 | 1.032× | 3.773–4.289 | 3.84–4.127 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Validate | 6.188 | 2.531 | 2.445× | 6.131–6.607 | 2.51–2.566 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 6.347 | 2.561 | 2.478× | 6.319–6.891 | 2.494–2.584 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Check | 27.52 | 27.67 | 0.995× | 26.91–28.48 | 27.33–28.43 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Validate | 25.95 | 25.97 | 0.999× | 25.33–27.26 | 25.27–26.65 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/AllIssues | 27.74 | 27.18 | 1.021× | 26.44–28.26 | 26.8–27.39 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Check | 28.46 | 27.94 | 1.019× | 27.73–29.11 | 27.66–28.16 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Validate | 26.87 | 25.87 | 1.039× | 25.45–27.56 | 25.35–26.73 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/AllIssues | 27.51 | 27.07 | 1.016× | 27.08–28.95 | 27.04–27.36 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Check | 27.72 | 27.89 | 0.994× | 27–27.9 | 27.61–28.28 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Validate | 38.12 | 36.84 | 1.035× | 37.22–39.27 | 35.59–38.18 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/AllIssues | 40.26 | 37.27 | 1.080× | 39.9–40.88 | 36.56–37.65 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Check | 85.56 | 77.43 | 1.105× | 77.24–86.75 | 76.97–78.58 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Validate | 81.24 | 75.12 | 1.081× | 77.76–83.2 | 73.35–76.64 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_false/AllIssues | 76.2 | 68.28 | 1.116× | 73.27–76.86 | 67.7–70.29 | 16 / 16 | 1 / 1 |
| MapValueCopies/small/1/invalid_true/Check | 25.64 | 24.39 | 1.051× | 24.97–26.11 | 23.62–25.67 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_true/Validate | 75.33 | 75.32 | 1.000× | 73.07–78.48 | 73.32–83.2 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/1/invalid_true/AllIssues | 57.9 | 58.42 | 0.991× | 56.41–59.49 | 55.65–60.52 | 24 / 24 | 1 / 1 |
| MapValueCopies/boundary/1/invalid_true/Check | 24.83 | 24.5 | 1.013× | 24.4–25.43 | 23.88–25.36 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_true/Validate | 77.25 | 76.02 | 1.016× | 75.66–79.93 | 75.79–77.4 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/1/invalid_true/AllIssues | 58.33 | 58.6 | 0.995× | 56.94–65.26 | 56.35–60.21 | 24 / 24 | 1 / 1 |
| MapValueCopies/large/1/invalid_true/Check | 24.62 | 24.23 | 1.016× | 23.97–25.07 | 23.93–25.54 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_true/Validate | 93.98 | 86.76 | 1.083× | 89.66–96.63 | 86–127.4 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/1/invalid_true/AllIssues | 74.98 | 71.31 | 1.051× | 73.2–76.79 | 68.75–149 | 24 / 24 | 1 / 1 |
| MapValueCopies/large_key_rule/1/invalid_true/Check | 78.72 | 85.67 | 0.919× | 76.06–86.29 | 84.67–87.85 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_true/Validate | 82.2 | 77.38 | 1.062× | 78.67–83.09 | 75.05–79.52 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_true/AllIssues | 101.6 | 96.92 | 1.048× | 99.34–105.4 | 95.86–100.1 | 40 / 40 | 2 / 2 |
| MapValueCopies/small/2/invalid_false/Check | 33.5 | 33.97 | 0.986× | 32.72–33.9 | 32.95–34.15 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/Validate | 36.7 | 36.47 | 1.006× | 36.3–37.4 | 36.21–36.72 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/AllIssues | 38.77 | 39.08 | 0.992× | 38.15–39.72 | 37.77–40.51 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Check | 32.45 | 32.62 | 0.995× | 32.27–33.39 | 31.58–32.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Validate | 38.5 | 39.09 | 0.985× | 37.9–39.22 | 38.57–39.44 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/AllIssues | 41.03 | 40.27 | 1.019× | 39.55–41.36 | 39.53–40.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Check | 32.65 | 33.06 | 0.988× | 31.75–33.14 | 32.51–33.41 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Validate | 52.46 | 50.9 | 1.031× | 51.67–54.85 | 49.98–51.07 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/AllIssues | 54.85 | 52.9 | 1.037× | 54.49–55.27 | 52.17–53.01 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Check | 83.13 | 79.41 | 1.047× | 77.06–89.29 | 77.46–79.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Validate | 91.93 | 88.26 | 1.042× | 89.72–94.33 | 83.5–92.88 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_false/AllIssues | 119.9 | 115.1 | 1.042× | 112.9–122.2 | 109.7–120.7 | 32 / 32 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/Check | 24.59 | 24.23 | 1.015× | 24.31–24.82 | 23.89–25.04 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_true/Validate | 85.92 | 88.24 | 0.974× | 83.4–87.62 | 85.14–91.91 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/AllIssues | 97.94 | 98.48 | 0.995× | 93.88–104.1 | 97–103.1 | 48 / 48 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/Check | 24.13 | 24.12 | 1.000× | 23.97–24.8 | 23.74–25.02 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_true/Validate | 87.96 | 91.47 | 0.962× | 86.29–90.4 | 86.06–93.43 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/AllIssues | 97.48 | 101.4 | 0.961× | 96.75–99.6 | 97.37–101.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/Check | 23.27 | 23.81 | 0.977× | 23.15–24.2 | 23.5–24.33 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_true/Validate | 100.7 | 98.36 | 1.024× | 96.44–104.7 | 91.95–99.12 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/AllIssues | 119.5 | 115.9 | 1.031× | 117.2–125.8 | 112.5–117.5 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/Check | 78.51 | 78.37 | 1.002× | 75.71–80.6 | 77.53–79.32 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_true/Validate | 92.18 | 87.18 | 1.057× | 90.13–96.05 | 85.22–90.01 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/AllIssues | 179.3 | 172.1 | 1.042× | 174.8–185.8 | 167.3–178.5 | 80 / 80 | 4 / 4 |
| MapValueCopies/small/3/invalid_false/Check | 37.79 | 38.27 | 0.987× | 37.47–38.51 | 37.27–38.79 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/Validate | 45.81 | 45.73 | 1.002× | 44.66–47.25 | 45.29–46.59 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/AllIssues | 47.81 | 48.6 | 0.984× | 46.99–48.95 | 48.29–50.37 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Check | 36.84 | 37.32 | 0.987× | 36.22–74.98 | 36.84–37.62 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Validate | 49.02 | 48.82 | 1.004× | 48.5–58.79 | 48.2–49 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/AllIssues | 50.49 | 50.64 | 0.997× | 49.76–51.64 | 50.27–54.26 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Check | 37.09 | 37.59 | 0.987× | 37.08–39.22 | 36.82–37.84 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Validate | 71.14 | 69.01 | 1.031× | 69.73–80.89 | 67.95–69.61 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/AllIssues | 72.64 | 69.99 | 1.038× | 71.49–73.48 | 67.68–71.25 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Check | 77.66 | 78.03 | 0.995× | 76.33–78.31 | 77.2–78.54 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Validate | 108.2 | 103.3 | 1.047× | 104.6–114 | 101.9–107.2 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_false/AllIssues | 174.4 | 171.5 | 1.017× | 170–186.6 | 167.8–171.9 | 48 / 48 | 3 / 3 |
| MapValueCopies/small/3/invalid_true/Check | 24.46 | 23.73 | 1.031× | 24.2–27.05 | 23.46–23.78 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_true/Validate | 97.17 | 97.43 | 0.997× | 94.81–112.3 | 95.27–98.59 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/3/invalid_true/AllIssues | 140.4 | 141 | 0.996× | 136.4–148.9 | 137.3–143.3 | 72 / 72 | 3 / 3 |
| MapValueCopies/boundary/3/invalid_true/Check | 23.51 | 23.49 | 1.001× | 23.37–23.77 | 22.66–23.99 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_true/Validate | 98.82 | 98.59 | 1.002× | 95.78–105.2 | 98.25–103 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/3/invalid_true/AllIssues | 140.1 | 142.6 | 0.982× | 134.1–147.6 | 138.1–147.3 | 72 / 72 | 3 / 3 |
| MapValueCopies/large/3/invalid_true/Check | 23.46 | 23.48 | 0.999× | 22.47–25.98 | 23.29–43.32 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_true/Validate | 120 | 113.9 | 1.054× | 114.1–123 | 111.1–122.1 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/3/invalid_true/AllIssues | 177.5 | 174.5 | 1.017× | 172–181.9 | 170.6–179.9 | 72 / 72 | 3 / 3 |
| MapValueCopies/large_key_rule/3/invalid_true/Check | 78 | 79.37 | 0.983× | 77.09–79.58 | 77.34–81.75 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_true/Validate | 108.4 | 106.1 | 1.022× | 105.6–163.6 | 99.25–107.5 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_true/AllIssues | 258 | 256.7 | 1.005× | 249.3–273.5 | 241.9–257.3 | 120 / 120 | 6 / 6 |
| MapValueCopies/small/8/invalid_false/Check | 46.25 | 46.24 | 1.000× | 45.38–47.39 | 45.56–46.67 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/Validate | 161.9 | 161.7 | 1.001× | 160.6–166.8 | 160.4–164.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/AllIssues | 163.5 | 163.4 | 1.001× | 161–164.8 | 161.2–167 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Check | 45.84 | 45.83 | 1.000× | 44.54–46.41 | 45.36–46.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Validate | 162 | 160.6 | 1.009× | 160.1–167.2 | 159–161.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/AllIssues | 163.1 | 173.5 | 0.940× | 160.4–165.4 | 167.6–175.2 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Check | 44.28 | 44.71 | 0.990× | 43.16–44.76 | 43.64–45.97 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Validate | 163.5 | 163.4 | 1.001× | 159.5–175 | 159.2–165.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/AllIssues | 163.3 | 163.5 | 0.999× | 161.7–177.2 | 158.1–165.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Check | 73.21 | 73.51 | 0.996× | 71.92–75.91 | 71.7–76.21 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Validate | 207.9 | 200.7 | 1.036× | 201.6–216.4 | 198.8–227.1 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_false/AllIssues | 451.8 | 446.9 | 1.011× | 444.1–456.3 | 439.2–538.1 | 128 / 128 | 8 / 8 |
| MapValueCopies/small/8/invalid_true/Check | 14.18 | 14.03 | 1.011× | 13.79–14.45 | 13.5–14.83 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_true/Validate | 209.6 | 210.4 | 0.996× | 207–217.1 | 207.3–229.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/8/invalid_true/AllIssues | 444.6 | 448 | 0.992× | 438.6–465.3 | 435.7–481.6 | 192 / 192 | 8 / 8 |
| MapValueCopies/boundary/8/invalid_true/Check | 13.69 | 13.7 | 0.999× | 13.5–20.32 | 13.55–14.23 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_true/Validate | 214.9 | 213.2 | 1.008× | 209–290.2 | 205.6–378.1 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/8/invalid_true/AllIssues | 438.8 | 453.3 | 0.968× | 436.2–446 | 448.6–488.7 | 192 / 192 | 8 / 8 |
| MapValueCopies/large/8/invalid_true/Check | 13.5 | 13.57 | 0.995× | 13.44–13.69 | 13.33–13.62 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_true/Validate | 220.8 | 211.5 | 1.044× | 213.6–327.6 | 210.5–216.2 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/8/invalid_true/AllIssues | 465.7 | 453.4 | 1.027× | 448–804.3 | 449–465.1 | 192 / 192 | 8 / 8 |
| MapValueCopies/large_key_rule/8/invalid_true/Check | 73.43 | 75.05 | 0.978× | 72.98–76.73 | 72.7–77.15 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_true/Validate | 205.8 | 203.8 | 1.010× | 203.9–210.7 | 195.8–205.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_true/AllIssues | 671 | 667.7 | 1.005× | 654.5–694.4 | 655–672.7 | 320 / 320 | 16 / 16 |
| MapValueCopies/small/9/invalid_false/Check | 84.57 | 80.78 | 1.047× | 82.49–86.87 | 79.71–85.12 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_false/Validate | 370.9 | 367.1 | 1.010× | 367.6–381.2 | 359.4–419.1 | 144 / 144 | 1 / 1 |
| MapValueCopies/small/9/invalid_false/AllIssues | 370.5 | 362.4 | 1.022× | 360.8–406 | 352.6–379.1 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/Check | 81.09 | 83.05 | 0.976× | 80.39–84.22 | 78.7–83.77 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_false/Validate | 369 | 366.9 | 1.006× | 350.5–372.7 | 350.8–378.3 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/AllIssues | 368 | 375.2 | 0.981× | 354–375 | 357–388.2 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/Check | 84.29 | 84.54 | 0.997× | 82.76–85.19 | 80.02–86.14 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_false/Validate | 375.5 | 357.8 | 1.049× | 363.6–391.1 | 353.3–368.3 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/AllIssues | 376.4 | 358.4 | 1.050× | 363–392.8 | 348.3–367.3 | 144 / 144 | 1 / 1 |
| MapValueCopies/large_key_rule/9/invalid_false/Check | 77.63 | 77.8 | 0.998× | 77.19–82.4 | 76.23–79.31 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_false/Validate | 317.8 | 319.5 | 0.995× | 310.1–378.5 | 297–330.5 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_false/AllIssues | 608.2 | 590 | 1.031× | 593.2–648.3 | 581.9–594.1 | 288 / 288 | 10 / 10 |
| MapValueCopies/small/9/invalid_true/Check | 23.42 | 23.47 | 0.998× | 22.47–23.65 | 23.1–23.59 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_true/Validate | 355.9 | 352.5 | 1.010× | 338.6–366.2 | 337.1–362.5 | 200 / 200 | 3 / 3 |
| MapValueCopies/small/9/invalid_true/AllIssues | 617.8 | 616.1 | 1.003× | 600.1–627 | 613.1–619.6 | 360 / 360 | 10 / 10 |
| MapValueCopies/boundary/9/invalid_true/Check | 22.62 | 22.58 | 1.002× | 22.52–22.95 | 22.42–23.04 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_true/Validate | 351.4 | 352.6 | 0.997× | 339–356.6 | 336.2–358.9 | 200 / 200 | 3 / 3 |
| MapValueCopies/boundary/9/invalid_true/AllIssues | 611.7 | 617.2 | 0.991× | 597.7–629.7 | 598.2–634.2 | 360 / 360 | 10 / 10 |
| MapValueCopies/large/9/invalid_true/Check | 23.31 | 23.48 | 0.993× | 22.57–23.69 | 22.95–25.34 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_true/Validate | 340.7 | 331.9 | 1.027× | 334.4–350.3 | 320.8–352.7 | 200 / 200 | 3 / 3 |
| MapValueCopies/large/9/invalid_true/AllIssues | 605.5 | 608 | 0.996× | 589.2–652 | 586.4–614.7 | 360 / 360 | 10 / 10 |
| MapValueCopies/large_key_rule/9/invalid_true/Check | 78.07 | 78.87 | 0.990× | 77.27–79.9 | 77.29–79.82 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_true/Validate | 329.1 | 324.4 | 1.014× | 316.1–341.7 | 277.8–327.2 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_true/AllIssues | 841.9 | 833.3 | 1.010× | 821.2–861.9 | 783.9–842.5 | 504 / 504 | 19 / 19 |
| MapValueCopies/small/64/invalid_false/Check | 474.4 | 462.8 | 1.025× | 445–490 | 447.6–477.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_false/Validate | 3348 | 3226 | 1.038× | 3206–3430 | 3185–3445 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/small/64/invalid_false/AllIssues | 3302 | 3223 | 1.025× | 3212–3467 | 3152–3389 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/Check | 470 | 471 | 0.998× | 453.9–487.8 | 461.4–477.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_false/Validate | 3220 | 3304 | 0.975× | 3114–3306 | 3196–3355 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/AllIssues | 3263 | 3339 | 0.977× | 3158–3339 | 3303–3441 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/Check | 461.7 | 461 | 1.002× | 452.8–484.6 | 457–475.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_false/Validate | 3359 | 3324 | 1.011× | 3293–3471 | 3147–3382 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/AllIssues | 3397 | 3316 | 1.024× | 3286–3426 | 3186–3870 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large_key_rule/64/invalid_false/Check | 90.42 | 90.77 | 0.996× | 89.95–92.8 | 89.04–92.06 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_false/Validate | 2774 | 2816 | 0.985× | 2764–2894 | 2677–2922 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_false/AllIssues | 5002 | 4953 | 1.010× | 4909–5067 | 4831–5211 | 2176 / 2176 | 65 / 65 |
| MapValueCopies/small/64/invalid_true/Check | 23.49 | 23.69 | 0.992× | 22.33–24.39 | 23.48–24.45 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_true/Validate | 2797 | 2831 | 0.988× | 2767–3237 | 2761–3074 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/small/64/invalid_true/AllIssues | 4981 | 4840 | 1.029× | 4884–5021 | 4820–5090 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/boundary/64/invalid_true/Check | 22.57 | 22.88 | 0.986× | 22.3–23.53 | 22.45–23.48 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_true/Validate | 2791 | 2850 | 0.979× | 2700–2874 | 2771–2934 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/boundary/64/invalid_true/AllIssues | 4942 | 5022 | 0.984× | 4754–5083 | 4832–5188 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large/64/invalid_true/Check | 23.85 | 23.68 | 1.007× | 22.28–24.08 | 23.21–24.12 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_true/Validate | 2754 | 2778 | 0.991× | 2740–2962 | 2756–2882 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/large/64/invalid_true/AllIssues | 5074 | 5022 | 1.010× | 5012–5117 | 4889–5121 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large_key_rule/64/invalid_true/Check | 91.89 | 90.48 | 1.016× | 90.08–92.74 | 89.36–93.14 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_true/Validate | 2823 | 2799 | 1.009× | 2679–2919 | 2731–2925 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_true/AllIssues | 6745 | 6710 | 1.005× | 6521–6866 | 6538–6954 | 3712 / 3712 | 129 / 129 |

[Samples](bench-map-key-count-zero-copies-2026-10-12.txt), [medians](bench-map-key-count-zero-copies-2026-10-12.json), [environment](bench-map-key-count-zero-copies-2026-10-12.environment.json).

## Sizes

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapSizes/0/valid/Check | 3.958 | 3.979 | 0.995× | 3.814–4.225 | 3.895–4.16 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/AllIssues | 3.391 | 3.434 | 0.987× | 3.378–3.416 | 3.372–3.491 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/Check | 3.957 | 4.043 | 0.979× | 3.878–4.176 | 3.879–4.152 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/AllIssues | 3.433 | 3.425 | 1.002× | 3.345–3.484 | 3.367–3.475 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/Check | 27.85 | 27.91 | 0.998× | 27.44–28.19 | 27.42–28.47 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/AllIssues | 27.59 | 27.51 | 1.003× | 27.25–28.4 | 26.94–28.15 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/Check | 24.29 | 24.38 | 0.996× | 23.77–24.99 | 23.78–24.65 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/AllIssues | 54.58 | 54.53 | 1.001× | 52.91–56.72 | 53.27–55.29 | 16 / 16 | 1 / 1 |
| MapSizes/2/valid/Check | 33.17 | 33.48 | 0.991× | 32.61–33.47 | 33.18–34.1 | 0 / 0 | 0 / 0 |
| MapSizes/2/valid/AllIssues | 39.14 | 38.87 | 1.007× | 37.89–39.75 | 38.79–39.48 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/Check | 24.12 | 24.11 | 1.000× | 23.64–24.29 | 23.42–24.43 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/AllIssues | 92.06 | 91.39 | 1.007× | 90.76–92.27 | 90.49–95.96 | 32 / 32 | 2 / 2 |
| MapSizes/3/valid/Check | 37.77 | 38.17 | 0.990× | 37.16–38.84 | 37.6–38.48 | 0 / 0 | 0 / 0 |
| MapSizes/3/valid/AllIssues | 49.26 | 49.54 | 0.994× | 48.41–50.26 | 49.45–49.83 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/Check | 23.37 | 23.13 | 1.010× | 22.78–23.63 | 22.88–23.43 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/AllIssues | 128.8 | 129.7 | 0.993× | 125.7–131.7 | 127–131.9 | 48 / 48 | 3 / 3 |
| MapSizes/8/valid/Check | 49.49 | 48 | 1.031× | 46.57–50.34 | 47.66–50.1 | 0 / 0 | 0 / 0 |
| MapSizes/8/valid/AllIssues | 166.9 | 166.9 | 1.000× | 164.3–169.8 | 164–172.5 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/Check | 13.42 | 13.45 | 0.998× | 13.16–13.6 | 13.13–13.53 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/AllIssues | 420.9 | 418.7 | 1.005× | 415.5–434.5 | 414.2–446.2 | 128 / 128 | 8 / 8 |
| MapSizes/9/valid/Check | 87.77 | 87.58 | 1.002× | 85.34–88.88 | 83.95–90.22 | 0 / 0 | 0 / 0 |
| MapSizes/9/valid/AllIssues | 375.6 | 376.5 | 0.998× | 366.4–631.9 | 362.7–401.9 | 144 / 144 | 1 / 1 |
| MapSizes/9/invalid/Check | 23.22 | 23.7 | 0.980× | 23.05–44.22 | 23.18–23.83 | 0 / 0 | 0 / 0 |
| MapSizes/9/invalid/AllIssues | 580.7 | 589.5 | 0.985× | 570.7–664.3 | 581.7–614.4 | 288 / 288 | 10 / 10 |
| MapSizes/64/valid/Check | 499.5 | 502.5 | 0.994× | 479.8–511.3 | 478.2–509.8 | 0 / 0 | 0 / 0 |
| MapSizes/64/valid/AllIssues | 3452 | 3420 | 1.009× | 3270–3902 | 3227–4299 | 1152 / 1152 | 1 / 1 |
| MapSizes/64/invalid/Check | 24.02 | 23.47 | 1.023× | 23.73–24.62 | 23.19–23.94 | 0 / 0 | 0 / 0 |
| MapSizes/64/invalid/AllIssues | 4853 | 4893 | 0.992× | 4804–5039 | 4769–5012 | 2176 / 2176 | 65 / 65 |
| MapSizes/1024/valid/Check | 7934 | 7934 | 1.000× | 7895–8275 | 7879–8146 | 0 / 0 | 0 / 0 |
| MapSizes/1024/valid/AllIssues | 89341 | 90429 | 0.988× | 88284–90367 | 88875–92128 | 18432 / 18432 | 1 / 1 |
| MapSizes/1024/invalid/Check | 24.2 | 23.91 | 1.012× | 23.86–24.4 | 23.8–24.65 | 0 / 0 | 0 / 0 |
| MapSizes/1024/invalid/AllIssues | 114221 | 114646 | 0.996× | 111246–116882 | 110949–116531 | 34816 / 34816 | 1025 / 1025 |

[Samples](bench-map-key-count-zero-sizes-2026-10-12.txt), [medians](bench-map-key-count-zero-sizes-2026-10-12.json), [environment](bench-map-key-count-zero-sizes-2026-10-12.environment.json).

## Paths

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapKeyCases/TestKeys:11831:run-1/Check | 1.819 | 1.814 | 1.003× | 1.806–1.974 | 1.805–1.833 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-1/AllIssues | 10.64 | 8.459 | 1.258× | 10.33–11.35 | 8.382–8.743 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/Check | 1.857 | 1.805 | 1.029× | 1.821–3.165 | 1.785–1.819 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/AllIssues | 4.925 | 4.909 | 1.003× | 4.914–7.115 | 4.888–5.267 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/Check | 1.791 | 1.804 | 0.993× | 1.78–1.851 | 1.779–1.809 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/AllIssues | 2.432 | 2.423 | 1.004× | 2.35–2.538 | 2.388–2.444 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/Check | 1.837 | 1.796 | 1.023× | 1.792–1.865 | 1.783–1.834 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/AllIssues | 4.926 | 4.94 | 0.997× | 4.854–5.048 | 4.827–5.102 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/Check | 1.798 | 1.79 | 1.004× | 1.778–1.834 | 1.773–2.055 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/AllIssues | 2.46 | 2.426 | 1.014× | 2.388–2.516 | 2.374–2.483 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/Check | 1.802 | 1.811 | 0.995× | 1.766–1.843 | 1.788–1.835 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/AllIssues | 6.369 | 2.913 | 2.186× | 6.33–6.798 | 2.845–3.037 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/Check | 1.797 | 1.793 | 1.002× | 1.767–1.805 | 1.783–1.829 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/AllIssues | 2.419 | 2.425 | 0.998× | 2.365–2.489 | 2.378–2.462 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/Check | 75.77 | 75.45 | 1.004× | 74.66–77.08 | 74.31–76.96 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/AllIssues | 76.48 | 73.32 | 1.043× | 75.35–85.37 | 72.88–74.97 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/Check | 26.48 | 26 | 1.018× | 25.25–35.02 | 25.08–26.82 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/AllIssues | 27.15 | 26.15 | 1.038× | 25.5–56.46 | 25.85–26.57 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/Check | 1.833 | 1.811 | 1.012× | 1.785–1.98 | 1.77–1.822 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/AllIssues | 1.871 | 1.891 | 0.989× | 1.846–1.917 | 1.844–1.925 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/Check | 25.81 | 25.68 | 1.005× | 25.48–26.55 | 25.24–27.03 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/AllIssues | 26.1 | 25.85 | 1.010× | 25.69–27.41 | 25.33–26.52 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/Check | 1.789 | 1.805 | 0.991× | 1.767–2.001 | 1.778–1.823 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/AllIssues | 1.852 | 1.878 | 0.986× | 1.82–1.929 | 1.828–1.952 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/Check | 26.43 | 25.95 | 1.018× | 25.21–27.31 | 25.74–26.86 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/AllIssues | 28.26 | 25.84 | 1.094× | 28.04–29.09 | 25.26–25.95 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/Check | 1.811 | 1.796 | 1.008× | 1.786–1.867 | 1.771–1.8 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/AllIssues | 1.863 | 1.872 | 0.995× | 1.824–1.917 | 1.847–1.938 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/Check | 24.13 | 24.32 | 0.992× | 23.13–25.38 | 23.75–24.38 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/AllIssues | 170.9 | 164 | 1.042× | 168.9–171.6 | 158.1–172.8 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11856:run-2/Check | 23.94 | 23.7 | 1.010× | 23.43–24.46 | 23.27–24.1 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-2/AllIssues | 71.45 | 71.69 | 0.997× | 69.35–73.66 | 71.34–71.93 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-3/Check | 1.819 | 1.781 | 1.021× | 1.781–1.838 | 1.773–1.801 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-3/AllIssues | 1.871 | 1.847 | 1.013× | 1.838–2.038 | 1.824–1.95 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/Check | 23.56 | 23.42 | 1.006× | 23.33–24.17 | 22.99–23.85 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/AllIssues | 67.13 | 66.73 | 1.006× | 66.09–68.48 | 66.23–67.97 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-5/Check | 1.815 | 1.784 | 1.017× | 1.76–1.891 | 1.754–1.797 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-5/AllIssues | 1.887 | 1.844 | 1.023× | 1.82–2.147 | 1.822–1.901 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/Check | 26.24 | 25.57 | 1.026× | 24.97–26.4 | 25.44–26.29 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/AllIssues | 28.08 | 25.42 | 1.105× | 27.76–28.42 | 25.2–25.83 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/Check | 1.783 | 1.778 | 1.003× | 1.779–1.794 | 1.757–1.816 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/AllIssues | 1.848 | 1.851 | 0.998× | 1.839–1.862 | 1.829–1.929 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/Check | 23.79 | 24.13 | 0.986× | 23.37–24.01 | 23.69–24.42 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/AllIssues | 171.5 | 167.2 | 1.026× | 168.3–180 | 165.5–170 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11913:run-2/Check | 23.46 | 23.62 | 0.993× | 23.25–24.18 | 23.21–23.83 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-2/AllIssues | 71.15 | 71.89 | 0.990× | 69.39–72.04 | 70.73–73.34 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-3/Check | 1.842 | 1.825 | 1.009× | 1.78–2.415 | 1.788–1.849 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-3/AllIssues | 1.856 | 1.829 | 1.015× | 1.823–2.137 | 1.821–1.9 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/Check | 23.54 | 23.79 | 0.989× | 23.25–24.19 | 23.49–24.49 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/AllIssues | 65.64 | 66.5 | 0.987× | 63.6–67.66 | 64.84–66.82 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-5/Check | 1.8 | 1.789 | 1.006× | 1.778–1.843 | 1.783–1.798 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-5/AllIssues | 1.848 | 1.85 | 0.999× | 1.837–1.9 | 1.824–1.885 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/Check | 26.24 | 25.79 | 1.017× | 25.3–26.43 | 25.51–27.03 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/AllIssues | 28.25 | 25.89 | 1.091× | 27.34–29.32 | 24.79–26.65 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/Check | 1.79 | 1.787 | 1.002× | 1.785–1.819 | 1.772–1.811 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/AllIssues | 1.852 | 1.859 | 0.996× | 1.845–1.896 | 1.82–1.921 | 0 / 0 | 0 / 0 |
| MapPathKeys/empty/Check | 23.35 | 23.87 | 0.978× | 22.7–24.06 | 22.89–24.33 | 0 / 0 | 0 / 0 |
| MapPathKeys/empty/AllIssues | 33.38 | 33.29 | 1.003× | 32.8–34.34 | 33.21–33.43 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/Check | 25.4 | 25.2 | 1.008× | 24.87–25.7 | 24.55–25.96 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/AllIssues | 57.25 | 56.99 | 1.005× | 55.76–58.33 | 56.66–57.69 | 16 / 16 | 1 / 1 |
| MapPathKeys/slash/Check | 24.18 | 24.27 | 0.996× | 23.23–24.64 | 24.14–24.91 | 0 / 0 | 0 / 0 |
| MapPathKeys/slash/AllIssues | 82.57 | 82.56 | 1.000× | 81.44–85.34 | 82.07–83.58 | 24 / 24 | 2 / 2 |
| MapPathKeys/tilde/Check | 24.18 | 24.23 | 0.998× | 23.39–24.43 | 23.45–25.35 | 0 / 0 | 0 / 0 |
| MapPathKeys/tilde/AllIssues | 82.79 | 82.83 | 1.000× | 79.2–83.76 | 80.38–83.16 | 24 / 24 | 2 / 2 |
| MapPathKeys/both/Check | 24.94 | 24.69 | 1.010× | 24.64–26.12 | 24.25–25.22 | 0 / 0 | 0 / 0 |
| MapPathKeys/both/AllIssues | 80.65 | 80.88 | 0.997× | 80.2–83.57 | 78.07–82.02 | 40 / 40 | 2 / 2 |
| MapPathKeys/unicode/Check | 27.82 | 27.56 | 1.009× | 27.31–28.01 | 26.36–28.33 | 0 / 0 | 0 / 0 |
| MapPathKeys/unicode/AllIssues | 86.92 | 86.94 | 1.000× | 86.51–88.25 | 86.26–89.03 | 24 / 24 | 2 / 2 |
| MapPathKeys/invalid_utf8/Check | 25.18 | 25.39 | 0.992× | 25.05–25.77 | 24.71–25.61 | 0 / 0 | 0 / 0 |
| MapPathKeys/invalid_utf8/AllIssues | 86.26 | 86.94 | 0.992× | 83.55–86.76 | 84.3–87.66 | 24 / 24 | 2 / 2 |
| MapPathKeys/long/Check | 213.6 | 212.9 | 1.003× | 209.3–214.7 | 210.7–215 | 0 / 0 | 0 / 0 |
| MapPathKeys/long/AllIssues | 387.5 | 390.6 | 0.992× | 379.8–396.4 | 384.4–393 | 704 / 704 | 1 / 1 |
| MapPathKeys/long_escaped/Check | 145.3 | 145.4 | 0.999× | 140.7–145.7 | 143.4–147 | 0 / 0 | 0 / 0 |
| MapPathKeys/long_escaped/AllIssues | 1273 | 1265 | 1.006× | 1246–1339 | 1222–1280 | 1984 / 1984 | 3 / 3 |

[Samples](bench-map-key-count-zero-paths-2026-10-12.txt), [medians](bench-map-key-count-zero-paths-2026-10-12.json), [environment](bench-map-key-count-zero-paths-2026-10-12.environment.json).

## Repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 136 | 128.4 | 1.059× | 132.5–138.2 | 126.4–131.2 | 26 / 26 | 1 / 1 |

[Samples](bench-map-key-count-zero-repeat-2026-10-12.txt), [medians](bench-map-key-count-zero-repeat-2026-10-12.json), [environment](bench-map-key-count-zero-repeat-2026-10-12.environment.json).

## Boundary-Repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/boundary/8/invalid_false/AllIssues | 164.1 | 170 | 0.965× | 159.5–183.9 | 168.6–172.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_true/AllIssues | 441.3 | 443.9 | 0.994× | 437.9–452.8 | 443.5–464.3 | 192 / 192 | 8 / 8 |

[Samples](bench-map-key-count-zero-boundary-repeat-2026-10-12.txt), [medians](bench-map-key-count-zero-boundary-repeat-2026-10-12.json), [environment](bench-map-key-count-zero-boundary-repeat-2026-10-12.environment.json).
