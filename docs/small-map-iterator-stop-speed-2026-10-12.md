# Small map iterator stop speed

Baseline PR #9 at `5e94221` and candidate `63b0b6f` share all models and benchmark inputs. The one-entry helper now returns after yielding its entry. Two-entry and three-entry collection loops break after filling their fixed buffers. This avoids the final map iterator call for those paths. Larger maps and boolean maps retain their existing code. The API requires the map to remain unchanged during iteration.

The focused two-second repeat improves invalid complete nested diagnostics from 144.6 to 129.7 ns, or 1.115×, with separate ranges. Keys moves from 145.1 to 138.9 ns, or 1.045×, with overlapping ranges. The Keys result does not establish a clear gain. The initial nested-empty invalid case improves from 106.1 to 93.69 ns, or 1.132×, with separate ranges. All allocation and byte counts are unchanged.

Initial invalid size controls at nine and 1,024 entries have slower medians with separate ranges. Their one-second repeats have overlapping ranges: 603.9 to 611.8 ns and 115,793 to 114,974 ns. The source of those larger-map paths is unchanged. The timing cause is unproved. One unchanged standalone len Check control also has a slower median with separate ranges. Its full row remains below. No initial samples are removed.

All four modules pass generation, normal tests, race checks, and vet. Importer and generated source checks pass. Native mode fuzzing executes 257,538 inputs, map fuzzing 355,418, time fuzzing 322,856, and entry-order fuzzing 14,530. Both sealed native binaries pass the upstream and map-value unit checks. See the [check output](small-map-iterator-stop-checks-2026-10-12.txt).

All 1,685 fresh case records match PR #9 byte for byte. The immutable report is reused to avoid another copy. See the [fresh report hash evidence](small-map-iterator-stop-case-evidence-2026-10-12.json). Acceptance differences remain 22 and issue-list differences remain four. Coverage is 712 of 729 runtime statements, or 97.67%. The four new statements are covered. The same 17 prior statements remain uncovered.

The [profile and plan](small-map-iterator-stop-plan-2026-10-12.md) select this work. Profiling finishes before code changes and timing. The before binary is the sealed PR #9 paired after binary. The after binary uses the same source except for the runtime helper. Every timing source hash matches the candidate. The evidence contains 320 pairs, 640 medians, and 3,200 samples. Five alternating serial samples use GOMAXPROCS=1. Struct targets use 500ms, focused targets use two seconds, larger-map repeats use one second, and other controls use 100ms. Ranges are sample ranges, not latency percentiles. The workstation is not CPU pinned.

The full [coverage and speed matrix](upstream-matrix.md) now describes this final code. Its 7,680 samples produce 1,536 five-sample medians. All 371 input groups match PR #9. Source hashes, coverage profiles, case records, and the pinned upstream module pass the builder gates. Acceptance differences remain 22 and issue differences remain four. Invalid complete nested diagnostics is 123.6 ns. The next slowest case is interface diagnostics at 138.2 ns, followed by Keys at 134.2 ns. See the [full raw samples](bench-upstream-small-map-iterator-stop-2026-10-12.txt), [medians](bench-upstream-small-map-iterator-stop-2026-10-12.json), and [environment](bench-upstream-small-map-iterator-stop-2026-10-12.environment.json).

## Structs

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 4.872 | 5.018 | 0.971× | 4.817–5.1 | 4.917–5.148 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 134.3 | 138.4 | 0.970× | 130.5–139.1 | 133.5–146.1 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.449 | 4.482 | 0.993× | 4.41–4.609 | 4.451–4.619 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.265 | 5.281 | 0.997× | 5.22–5.286 | 5.251–5.351 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 21.7 | 22.16 | 0.979× | 21.29–21.92 | 21.76–22.67 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 137.6 | 137.5 | 1.001× | 137–188 | 137.3–149.2 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 80.09 | 81.03 | 0.988× | 79.03–86.44 | 80.23–87.17 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 89.68 | 85.03 | 1.055× | 88.79–101.6 | 82.74–96.85 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.21 | 30.06 | 0.972× | 28.34–29.86 | 28.9–33.59 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 106.1 | 93.69 | 1.132× | 105–115.2 | 92.9–104.3 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 57.56 | 57.74 | 0.997× | 56.01–62.67 | 56.8–60.36 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 66.77 | 58.29 | 1.145× | 64.27–73.86 | 57.92–75.72 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 35.57 | 35.11 | 1.013× | 34.84–36.97 | 34.95–35.58 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 88.51 | 82.75 | 1.070× | 84.75–92.54 | 81.93–90.49 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.56 | 52.56 | 1.000× | 52.04–54.43 | 52.04–60.35 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 140.7 | 125.7 | 1.119× | 137.2–144.6 | 124–138.3 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 64.15 | 65.08 | 0.986× | 62.83–64.66 | 63.32–67.25 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 75.42 | 69.06 | 1.092× | 73.67–76.69 | 66.47–74.43 | 0 / 0 | 0 / 0 |

[Raw samples](bench-small-map-iterator-stop-structs-2026-10-12.txt), [medians](bench-small-map-iterator-stop-structs-2026-10-12.json), [environment](bench-small-map-iterator-stop-structs-2026-10-12.environment.json).

## Copies

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/small/0/invalid_false/Check | 4.09 | 4.096 | 0.999× | 4.005–6.13 | 3.962–8.417 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/Validate | 2.511 | 2.412 | 1.041× | 2.282–3.737 | 2.309–5.66 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/AllIssues | 3.287 | 3.201 | 1.027× | 3.158–5.303 | 3.131–9.916 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Check | 4.241 | 4.053 | 1.046× | 3.911–6.358 | 3.869–11.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Validate | 2.555 | 2.355 | 1.085× | 2.305–4.134 | 2.31–5.687 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/AllIssues | 3.325 | 3.237 | 1.027× | 3.161–4.67 | 3.194–3.77 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Check | 4.08 | 4.021 | 1.015× | 3.877–6.745 | 3.934–4.098 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Validate | 6.24 | 6.298 | 0.991× | 6.101–8.608 | 6.144–6.422 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/AllIssues | 6.641 | 6.577 | 1.010× | 6.416–9.765 | 6.482–6.866 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Check | 4.178 | 4.071 | 1.026× | 3.931–6.234 | 3.828–4.252 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Validate | 6.588 | 6.25 | 1.054× | 6.088–9.648 | 6.151–7.115 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/AllIssues | 7.019 | 6.526 | 1.076× | 6.307–12.81 | 6.409–6.698 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Check | 4.314 | 4.036 | 1.069× | 4.017–6.722 | 3.833–4.168 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Validate | 2.396 | 2.378 | 1.008× | 2.271–3.06 | 2.305–2.644 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/AllIssues | 3.464 | 3.268 | 1.060× | 3.138–9.719 | 3.233–5.099 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Check | 4.268 | 4.143 | 1.030× | 4.051–6.471 | 4.043–9.517 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Validate | 2.464 | 2.407 | 1.024× | 2.336–2.778 | 2.27–5.367 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/AllIssues | 3.396 | 3.22 | 1.055× | 3.207–3.749 | 3.168–7.89 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Check | 4.084 | 4.02 | 1.016× | 3.994–5.426 | 3.846–12.99 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Validate | 6.313 | 6.214 | 1.016× | 6.059–7.174 | 6.136–16.77 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/AllIssues | 6.531 | 6.543 | 0.998× | 6.403–6.932 | 6.5–14.35 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Check | 4.12 | 4.036 | 1.021× | 3.992–4.458 | 3.903–6.235 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Validate | 6.312 | 6.304 | 1.001× | 6.187–7.343 | 6.228–7.01 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 6.666 | 6.465 | 1.031× | 6.35–7.17 | 6.375–12.36 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Check | 28.46 | 28.32 | 1.005× | 27.38–30.4 | 27.63–70 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Validate | 29.86 | 25.92 | 1.152× | 29.41–32.04 | 25.7–53.81 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/AllIssues | 30.98 | 27.99 | 1.107× | 30.68–31.4 | 26.85–63.17 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Check | 28.04 | 28.37 | 0.988× | 27.92–28.46 | 27.95–60.41 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Validate | 30.25 | 26.52 | 1.141× | 29.02–31.5 | 25.61–70.24 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/AllIssues | 30.4 | 27.02 | 1.125× | 30.09–31.89 | 26.27–76.86 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Check | 28.1 | 27.99 | 1.004× | 27.29–28.87 | 26.75–60.59 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Validate | 39.48 | 39.15 | 1.008× | 37.53–41.27 | 38.09–86.11 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/AllIssues | 40.23 | 40.07 | 1.004× | 39.34–42.96 | 39.8–125.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Check | 85.34 | 85.31 | 1.000× | 78.66–87.21 | 78.07–226.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Validate | 81.41 | 80.27 | 1.014× | 79.9–82.85 | 79.56–250.6 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_false/AllIssues | 75.91 | 76.5 | 0.992× | 74.13–80.37 | 74.27–203 | 16 / 16 | 1 / 1 |
| MapValueCopies/small/1/invalid_true/Check | 25.08 | 24.93 | 1.006× | 24.46–25.37 | 24.52–62.65 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_true/Validate | 79.23 | 76.43 | 1.037× | 77.68–82.5 | 74.66–182.9 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/1/invalid_true/AllIssues | 63.67 | 58.23 | 1.093× | 62.5–66.77 | 57.66–126.4 | 24 / 24 | 1 / 1 |
| MapValueCopies/boundary/1/invalid_true/Check | 24.31 | 24.86 | 0.978× | 23.86–24.82 | 24–59.22 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_true/Validate | 78.81 | 77.76 | 1.014× | 72.96–84.51 | 74.9–181.2 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/1/invalid_true/AllIssues | 63.08 | 60.39 | 1.045× | 62.62–65.94 | 57.71–90.07 | 24 / 24 | 1 / 1 |
| MapValueCopies/large/1/invalid_true/Check | 24.57 | 24.46 | 1.004× | 24.09–24.8 | 23.7–25.32 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_true/Validate | 91.11 | 92.14 | 0.989× | 90.62–97.48 | 86.18–95.07 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/1/invalid_true/AllIssues | 75.37 | 77.67 | 0.970× | 74.34–77.63 | 73.97–84.27 | 24 / 24 | 1 / 1 |
| MapValueCopies/large_key_rule/1/invalid_true/Check | 78.08 | 85.92 | 0.909× | 77.45–86.93 | 77.71–86.58 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_true/Validate | 82.35 | 82.95 | 0.993× | 80.26–98.29 | 80.26–87.53 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_true/AllIssues | 103.1 | 103.2 | 0.999× | 100.5–106.7 | 100.2–106.3 | 40 / 40 | 2 / 2 |
| MapValueCopies/small/2/invalid_false/Check | 33.68 | 33.46 | 1.007× | 33.22–33.77 | 32.53–34.15 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/Validate | 39.18 | 36.97 | 1.060× | 38.63–39.38 | 35.87–37.25 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/AllIssues | 41.62 | 38.6 | 1.078× | 40.78–42.33 | 38.05–39.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Check | 32.46 | 32.57 | 0.997× | 32.33–39.12 | 31.93–33.23 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Validate | 40.61 | 38.47 | 1.056× | 39.42–47.23 | 37.81–39.08 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/AllIssues | 41.76 | 40.48 | 1.032× | 41.11–47.05 | 39.41–42.74 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Check | 32.98 | 33.31 | 0.990× | 32.23–42.51 | 32.65–33.55 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Validate | 53.04 | 53.28 | 0.995× | 51.87–55.27 | 52.57–53.93 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/AllIssues | 55.42 | 54.86 | 1.010× | 54.17–55.97 | 54–56.51 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Check | 86.61 | 84.96 | 1.019× | 78.65–89.42 | 77.06–85.16 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Validate | 93.93 | 93.72 | 1.002× | 89.69–94.72 | 90.91–95.21 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_false/AllIssues | 117.9 | 118 | 0.999× | 114.5–120.9 | 116–134.8 | 32 / 32 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/Check | 24.57 | 24.71 | 0.994× | 23.96–24.75 | 24.3–25.63 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_true/Validate | 92.42 | 85.62 | 1.079× | 91.36–98.43 | 85.42–87.9 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/AllIssues | 104.1 | 97.96 | 1.063× | 101.6–104.5 | 96.6–101.3 | 48 / 48 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/Check | 24.24 | 24.31 | 0.997× | 24.18–24.68 | 23.86–24.39 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_true/Validate | 93.35 | 87.74 | 1.064× | 91.97–101.6 | 87.06–89.7 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/AllIssues | 103.5 | 99.59 | 1.039× | 102–106.8 | 98.25–99.85 | 48 / 48 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/Check | 23.88 | 24.2 | 0.987× | 23.46–24.1 | 23.63–24.92 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_true/Validate | 102.9 | 102.4 | 1.005× | 101.4–103.7 | 96.88–104.4 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/AllIssues | 124.1 | 123.1 | 1.008× | 119.6–128.2 | 117.3–127 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/Check | 78.51 | 78.72 | 0.997× | 77.5–80.36 | 76.3–97.19 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_true/Validate | 93.95 | 91.03 | 1.032× | 91.71–96.45 | 88.48–116.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/AllIssues | 180.5 | 183.9 | 0.982× | 178.5–185.6 | 176–194.4 | 80 / 80 | 4 / 4 |
| MapValueCopies/small/3/invalid_false/Check | 38.45 | 38.36 | 1.002× | 37.14–45.07 | 37.47–39.45 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/Validate | 49.31 | 46.14 | 1.069× | 47.74–58.87 | 45.61–47.36 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/AllIssues | 51.83 | 48.28 | 1.074× | 51.09–58.77 | 47.75–50.36 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Check | 37.46 | 37.7 | 0.994× | 36.41–39.02 | 36.78–38.19 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Validate | 51.51 | 48.04 | 1.072× | 50.48–54.11 | 47.66–52.85 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/AllIssues | 53.35 | 50.45 | 1.057× | 51.73–57 | 49.45–58.56 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Check | 37.8 | 37.05 | 1.020× | 37.34–42.34 | 36.81–62.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Validate | 72.17 | 72.02 | 1.002× | 71.08–88.05 | 70.15–104.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/AllIssues | 73.48 | 76.55 | 0.960× | 72.51–93.53 | 73.22–80.51 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Check | 79.08 | 79.02 | 1.001× | 76.76–114.9 | 76.26–82.77 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Validate | 110.6 | 109.5 | 1.010× | 107.2–185.9 | 102.5–111.6 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_false/AllIssues | 173.2 | 175.7 | 0.986× | 170.2–273 | 172.8–178.9 | 48 / 48 | 3 / 3 |
| MapValueCopies/small/3/invalid_true/Check | 24.55 | 24.7 | 0.994× | 24.11–29.5 | 24.03–24.78 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_true/Validate | 102 | 98.47 | 1.036× | 98.13–146.9 | 94.23–107.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/3/invalid_true/AllIssues | 149.2 | 140.6 | 1.061× | 142.5–218.9 | 139–146.6 | 72 / 72 | 3 / 3 |
| MapValueCopies/boundary/3/invalid_true/Check | 23.72 | 23.42 | 1.013× | 23.2–31 | 22.67–41.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_true/Validate | 106.5 | 100.2 | 1.063× | 103.2–188.4 | 95.8–208.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/3/invalid_true/AllIssues | 146.5 | 141.6 | 1.035× | 145.1–227.7 | 137.7–171.7 | 72 / 72 | 3 / 3 |
| MapValueCopies/large/3/invalid_true/Check | 23.57 | 23.51 | 1.003× | 23.31–26.34 | 23.12–24.22 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_true/Validate | 118.7 | 118.8 | 0.999× | 117.2–139.2 | 112.4–128.7 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/3/invalid_true/AllIssues | 183.3 | 183.5 | 0.999× | 178.4–198.6 | 173.4–301.8 | 72 / 72 | 3 / 3 |
| MapValueCopies/large_key_rule/3/invalid_true/Check | 78.99 | 80.07 | 0.987× | 76.79–82.39 | 76.92–94.19 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_true/Validate | 108.3 | 112.4 | 0.964× | 107.5–137.7 | 109.1–115.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_true/AllIssues | 265.3 | 257.4 | 1.031× | 253.4–274 | 247.8–344.7 | 120 / 120 | 6 / 6 |
| MapValueCopies/small/8/invalid_false/Check | 47.89 | 46.73 | 1.025× | 45.54–49.03 | 45.48–54.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/Validate | 165.4 | 165 | 1.002× | 158.5–166.3 | 160.9–208.2 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/AllIssues | 165.4 | 166.8 | 0.992× | 161–174.3 | 161.3–328.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Check | 46.19 | 45.81 | 1.008× | 44.89–46.79 | 44.86–75.81 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Validate | 163.1 | 165.1 | 0.988× | 161.5–167.8 | 161.8–493.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/AllIssues | 166.5 | 167 | 0.997× | 162.5–168.3 | 163–214.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Check | 44.7 | 44.85 | 0.997× | 44.33–46.62 | 44.28–184.2 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Validate | 168.1 | 164.4 | 1.023× | 162.1–180.7 | 161.8–294.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/AllIssues | 165.8 | 166.4 | 0.996× | 164.2–178 | 161.9–244.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Check | 73.05 | 73.42 | 0.995× | 72.54–75.3 | 71.69–82.28 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Validate | 207.1 | 209.7 | 0.988× | 204.1–214.5 | 202.8–382 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_false/AllIssues | 450.5 | 460.9 | 0.977× | 446.1–471 | 445–1018 | 128 / 128 | 8 / 8 |
| MapValueCopies/small/8/invalid_true/Check | 13.49 | 14.19 | 0.951× | 13.38–17.57 | 13.85–59.47 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_true/Validate | 210.4 | 211.3 | 0.996× | 208.9–213.6 | 200.3–518.2 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/8/invalid_true/AllIssues | 443.9 | 446.2 | 0.995× | 434–445.5 | 436–892.9 | 192 / 192 | 8 / 8 |
| MapValueCopies/boundary/8/invalid_true/Check | 13.68 | 13.54 | 1.010× | 13.51–15.4 | 13.41–21.15 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_true/Validate | 213.5 | 212 | 1.007× | 208.4–220.4 | 205.7–266.3 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/8/invalid_true/AllIssues | 448.7 | 441.5 | 1.016× | 443.9–476.2 | 436.5–538.8 | 192 / 192 | 8 / 8 |
| MapValueCopies/large/8/invalid_true/Check | 13.41 | 13.43 | 0.999× | 13.34–13.79 | 13.34–17.42 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_true/Validate | 218.3 | 224.5 | 0.972× | 211.1–236.8 | 215.9–498.6 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/8/invalid_true/AllIssues | 456.4 | 468.2 | 0.975× | 452.3–512.1 | 453.2–540.9 | 192 / 192 | 8 / 8 |
| MapValueCopies/large_key_rule/8/invalid_true/Check | 73.66 | 73.99 | 0.996× | 72.23–76.48 | 72.1–80.22 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_true/Validate | 214.3 | 213.1 | 1.006× | 203.4–226.3 | 201.4–219.2 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_true/AllIssues | 726.1 | 687.8 | 1.056× | 657.7–1029 | 673–753.5 | 320 / 320 | 16 / 16 |
| MapValueCopies/small/9/invalid_false/Check | 84.99 | 82.01 | 1.036× | 81.53–288.5 | 81.33–84.98 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_false/Validate | 379.3 | 372 | 1.020× | 353.9–896.5 | 365.6–384.9 | 144 / 144 | 1 / 1 |
| MapValueCopies/small/9/invalid_false/AllIssues | 383.2 | 373.8 | 1.025× | 346.6–1130 | 360.7–385.6 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/Check | 86.57 | 83.33 | 1.039× | 81.55–283.7 | 79.7–86.57 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_false/Validate | 372.7 | 375.8 | 0.992× | 369.6–614.3 | 355.5–384.4 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/AllIssues | 383.6 | 376.9 | 1.018× | 366.9–403.6 | 363.5–400 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/Check | 81.84 | 83.18 | 0.984× | 77.06–93.9 | 78.78–84.56 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_false/Validate | 363.2 | 370.1 | 0.981× | 345.5–625.5 | 346–379.8 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/AllIssues | 376.4 | 381.1 | 0.988× | 346–808.9 | 370.8–490.8 | 144 / 144 | 1 / 1 |
| MapValueCopies/large_key_rule/9/invalid_false/Check | 80.84 | 79.96 | 1.011× | 79.7–541.8 | 78.11–130.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_false/Validate | 328.6 | 339.4 | 0.968× | 321.4–464.4 | 326.2–350.5 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_false/AllIssues | 608.7 | 616.2 | 0.988× | 598.8–699.4 | 580.1–639.6 | 288 / 288 | 10 / 10 |
| MapValueCopies/small/9/invalid_true/Check | 24.15 | 23.36 | 1.034× | 23.43–26.35 | 22.79–24.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_true/Validate | 359.5 | 362.4 | 0.992× | 358–459.2 | 350.7–369.6 | 200 / 200 | 3 / 3 |
| MapValueCopies/small/9/invalid_true/AllIssues | 620.9 | 629.3 | 0.987× | 612.8–720.2 | 618.2–643.6 | 360 / 360 | 10 / 10 |
| MapValueCopies/boundary/9/invalid_true/Check | 22.87 | 22.81 | 1.003× | 22.39–23.21 | 22.39–23.69 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_true/Validate | 368.3 | 351.1 | 1.049× | 344.1–408.5 | 333.7–373.7 | 200 / 200 | 3 / 3 |
| MapValueCopies/boundary/9/invalid_true/AllIssues | 628.7 | 624.7 | 1.006× | 601.4–666.4 | 596.1–659.8 | 360 / 360 | 10 / 10 |
| MapValueCopies/large/9/invalid_true/Check | 23.55 | 23.57 | 0.999× | 23.09–25.22 | 22.67–24.96 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_true/Validate | 345.7 | 342.4 | 1.010× | 342.8–368.2 | 306.7–347.5 | 200 / 200 | 3 / 3 |
| MapValueCopies/large/9/invalid_true/AllIssues | 621.1 | 617.2 | 1.006× | 595.5–648.8 | 589.1–641.6 | 360 / 360 | 10 / 10 |
| MapValueCopies/large_key_rule/9/invalid_true/Check | 79.97 | 81.22 | 0.985× | 77.24–81.11 | 79.2–82.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_true/Validate | 331 | 338.2 | 0.979× | 302.2–340.9 | 321.3–343.5 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_true/AllIssues | 870.1 | 872.6 | 0.997× | 811–883 | 831.9–910.3 | 504 / 504 | 19 / 19 |
| MapValueCopies/small/64/invalid_false/Check | 497.8 | 479.2 | 1.039× | 474.8–549.4 | 466.8–499.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_false/Validate | 3330 | 3413 | 0.976× | 3255–4349 | 3229–3441 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/small/64/invalid_false/AllIssues | 3366 | 3328 | 1.011× | 3260–4462 | 3221–3458 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/Check | 459.2 | 463.2 | 0.991× | 454.8–1425 | 430.5–487.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_false/Validate | 3289 | 3477 | 0.946× | 3258–7804 | 3183–3575 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/AllIssues | 3278 | 3325 | 0.986× | 3177–3611 | 3226–3646 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/Check | 495.9 | 454.4 | 1.091× | 464–504.2 | 446.1–499.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_false/Validate | 3481 | 3384 | 1.029× | 3334–3881 | 3297–3518 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/AllIssues | 3597 | 3358 | 1.071× | 3212–3614 | 3237–3645 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large_key_rule/64/invalid_false/Check | 91.93 | 91.76 | 1.002× | 88.32–95.86 | 90.36–94.82 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_false/Validate | 2838 | 2854 | 0.994× | 2748–3104 | 2641–2988 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_false/AllIssues | 5151 | 5264 | 0.979× | 4977–5539 | 4843–5319 | 2176 / 2176 | 65 / 65 |
| MapValueCopies/small/64/invalid_true/Check | 23.79 | 23.91 | 0.995× | 23.24–24.68 | 22.38–26.12 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_true/Validate | 2833 | 2851 | 0.994× | 2711–3230 | 2810–3254 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/small/64/invalid_true/AllIssues | 5059 | 5196 | 0.974× | 4852–5793 | 5017–6017 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/boundary/64/invalid_true/Check | 23.8 | 23.51 | 1.012× | 22.52–24.32 | 21.87–24.42 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_true/Validate | 2893 | 2888 | 1.002× | 2865–3240 | 2763–3129 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/boundary/64/invalid_true/AllIssues | 5077 | 5076 | 1.000× | 4964–5639 | 4960–5538 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large/64/invalid_true/Check | 23.71 | 23.47 | 1.010× | 23.43–25.52 | 23.29–24.96 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_true/Validate | 2836 | 2848 | 0.996× | 2693–5019 | 2737–3111 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/large/64/invalid_true/AllIssues | 5161 | 5124 | 1.007× | 5015–10853 | 5065–5625 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large_key_rule/64/invalid_true/Check | 91.42 | 92.7 | 0.986× | 90.2–318.4 | 90.42–95 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_true/Validate | 2758 | 2853 | 0.967× | 2751–8459 | 2722–3081 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_true/AllIssues | 6927 | 6877 | 1.007× | 6569–12285 | 6734–7428 | 3712 / 3712 | 129 / 129 |

[Raw samples](bench-small-map-iterator-stop-copies-2026-10-12.txt), [medians](bench-small-map-iterator-stop-copies-2026-10-12.json), [environment](bench-small-map-iterator-stop-copies-2026-10-12.environment.json).

## Controls

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapKeyCases/TestKeys:11831:run-1/Check | 1.835 | 1.809 | 1.014× | 1.792–1.906 | 1.791–1.87 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-1/AllIssues | 10.51 | 10.44 | 1.007× | 10.12–12.24 | 10.34–10.8 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/Check | 1.825 | 1.815 | 1.006× | 1.8–1.857 | 1.782–1.872 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/AllIssues | 4.949 | 4.922 | 1.005× | 4.865–5.133 | 4.882–4.999 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/Check | 1.821 | 1.811 | 1.006× | 1.786–1.886 | 1.777–1.84 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/AllIssues | 2.437 | 2.423 | 1.006× | 2.422–2.529 | 2.386–4.252 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/Check | 1.819 | 1.81 | 1.005× | 1.774–1.928 | 1.782–2.32 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/AllIssues | 5.03 | 4.898 | 1.027× | 4.836–5.218 | 4.859–7.778 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/Check | 1.812 | 1.781 | 1.017× | 1.784–1.868 | 1.767–5.202 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/AllIssues | 2.456 | 2.421 | 1.014× | 2.382–2.696 | 2.377–5.075 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/Check | 1.813 | 1.831 | 0.990× | 1.792–1.884 | 1.78–2.122 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/AllIssues | 6.489 | 6.437 | 1.008× | 6.398–6.913 | 6.226–7.791 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/Check | 1.87 | 1.829 | 1.022× | 1.781–2.341 | 1.763–1.84 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/AllIssues | 2.404 | 2.423 | 0.992× | 2.326–3.309 | 2.316–2.528 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/Check | 75.73 | 76.63 | 0.988× | 74.64–78.53 | 74.59–85.54 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/AllIssues | 83.51 | 77.1 | 1.083× | 82.16–85.98 | 75.59–81.61 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/Check | 26.03 | 26.54 | 0.981× | 25.65–26.99 | 25.68–27 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/AllIssues | 29.12 | 26.58 | 1.096× | 28.84–30.3 | 25.77–27.92 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/Check | 1.812 | 1.808 | 1.002× | 1.798–1.872 | 1.794–1.867 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/AllIssues | 1.875 | 1.867 | 1.004× | 1.851–1.94 | 1.842–1.91 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/Check | 26.04 | 26.4 | 0.986× | 25.63–27.13 | 25.35–27.58 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/AllIssues | 28.85 | 25.68 | 1.123× | 28.5–37.59 | 25.28–26.66 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/Check | 1.794 | 1.818 | 0.987× | 1.794–2.237 | 1.793–1.94 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/AllIssues | 1.844 | 1.874 | 0.984× | 1.842–3.954 | 1.836–1.974 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/Check | 26.7 | 26.34 | 1.014× | 26.24–29.59 | 26.04–33.05 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/AllIssues | 28.37 | 28.39 | 0.999× | 27.93–39.48 | 28.04–33 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/Check | 1.816 | 1.834 | 0.990× | 1.805–1.918 | 1.797–1.926 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/AllIssues | 1.845 | 1.869 | 0.987× | 1.843–1.891 | 1.841–1.949 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/Check | 24.25 | 24.31 | 0.998× | 23.37–24.42 | 24.11–28.51 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/AllIssues | 182 | 174.6 | 1.042× | 175.1–281.6 | 169.9–214.3 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11856:run-2/Check | 23.36 | 23.92 | 0.977× | 23.16–26.91 | 23.78–25.26 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-2/AllIssues | 75.84 | 73.12 | 1.037× | 74.53–84.11 | 71.05–75.23 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-3/Check | 1.801 | 1.818 | 0.991× | 1.776–1.886 | 1.775–2.8 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-3/AllIssues | 1.845 | 1.869 | 0.987× | 1.843–1.932 | 1.844–4.623 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/Check | 24.27 | 24.23 | 1.002× | 23.61–25.05 | 22.92–140.5 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/AllIssues | 68.63 | 67 | 1.024× | 66.67–77.18 | 65.06–164.1 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-5/Check | 1.818 | 1.824 | 0.997× | 1.769–1.897 | 1.796–3.097 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-5/AllIssues | 1.864 | 1.883 | 0.990× | 1.841–2.351 | 1.847–2.788 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/Check | 26.22 | 26.1 | 1.005× | 25.62–27.24 | 25.93–32.54 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/AllIssues | 28.5 | 28.4 | 1.004× | 27.62–30.76 | 28.11–31.25 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/Check | 1.818 | 1.822 | 0.998× | 1.794–2.424 | 1.769–3.641 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/AllIssues | 1.848 | 1.858 | 0.995× | 1.841–2.921 | 1.82–3.873 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/Check | 23.99 | 24.22 | 0.991× | 23.49–27.53 | 23.91–27.32 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/AllIssues | 183.9 | 179.9 | 1.022× | 179.7–186.9 | 175.1–249.8 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11913:run-2/Check | 23.97 | 24.26 | 0.988× | 23.06–24.56 | 23.32–25.24 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-2/AllIssues | 77.21 | 73.07 | 1.057× | 75.53–83.23 | 71.72–92.81 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-3/Check | 1.832 | 1.819 | 1.007× | 1.809–1.852 | 1.795–2.774 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-3/AllIssues | 1.858 | 1.881 | 0.988× | 1.842–1.953 | 1.841–2.52 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/Check | 24.26 | 24.13 | 1.005× | 23.58–24.71 | 23.77–27.03 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/AllIssues | 69.56 | 67.21 | 1.035× | 68.84–69.9 | 64.55–125.7 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-5/Check | 1.806 | 1.833 | 0.985× | 1.777–1.831 | 1.788–2.479 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-5/AllIssues | 1.847 | 1.87 | 0.988× | 1.833–1.901 | 1.842–3.603 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/Check | 25.9 | 26.47 | 0.978× | 25.49–26.46 | 26.07–99.23 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/AllIssues | 28.48 | 28.2 | 1.010× | 27.63–29.08 | 27.38–48.13 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/Check | 1.797 | 1.826 | 0.984× | 1.789–1.814 | 1.779–2.167 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/AllIssues | 1.848 | 1.961 | 0.942× | 1.841–2.026 | 1.845–2.193 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/Check | 4.038 | 4.045 | 0.998× | 4.006–4.126 | 3.99–4.795 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/AllIssues | 3.395 | 3.478 | 0.976× | 3.376–3.612 | 3.385–3.688 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/Check | 4.06 | 4.146 | 0.979× | 3.973–4.194 | 3.995–4.305 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/AllIssues | 3.424 | 3.439 | 0.996× | 3.381–5.748 | 3.397–3.546 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/Check | 27.56 | 28.3 | 0.974× | 27.04–29.6 | 27.49–33.4 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/AllIssues | 31.41 | 28.07 | 1.119× | 30.67–31.98 | 27.95–35.68 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/Check | 24.37 | 24.69 | 0.987× | 23.4–24.86 | 24.08–29.4 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/AllIssues | 60.44 | 57.86 | 1.045× | 59.57–63.46 | 56.61–68.62 | 16 / 16 | 1 / 1 |
| MapSizes/2/valid/Check | 33.48 | 33.66 | 0.995× | 32.01–34.32 | 33.12–35.43 | 0 / 0 | 0 / 0 |
| MapSizes/2/valid/AllIssues | 42.29 | 39.97 | 1.058× | 40.87–43.04 | 38.9–41.92 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/Check | 24.12 | 24.05 | 1.003× | 23.48–24.65 | 23.71–24.89 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/AllIssues | 96.26 | 95.37 | 1.009× | 94.41–98.28 | 91.11–96.68 | 32 / 32 | 2 / 2 |
| MapSizes/3/valid/Check | 37.5 | 38.18 | 0.982× | 36.9–39.5 | 38.02–39.42 | 0 / 0 | 0 / 0 |
| MapSizes/3/valid/AllIssues | 52.58 | 50.28 | 1.046× | 51.71–53.47 | 49.58–60.23 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/Check | 23.51 | 23.79 | 0.988× | 23.42–24.05 | 23.27–26.12 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/AllIssues | 135.8 | 133.9 | 1.014× | 133.5–137.8 | 131.1–151.3 | 48 / 48 | 3 / 3 |
| MapSizes/8/valid/Check | 47.7 | 48.49 | 0.984× | 47.15–49.03 | 47.04–51.3 | 0 / 0 | 0 / 0 |
| MapSizes/8/valid/AllIssues | 168.5 | 171.4 | 0.983× | 167–173.7 | 167.2–173.4 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/Check | 13.53 | 13.63 | 0.993× | 13.35–13.71 | 13.6–13.98 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/AllIssues | 418.8 | 429.8 | 0.974× | 414–434.6 | 417.3–445.1 | 128 / 128 | 8 / 8 |
| MapSizes/9/valid/Check | 88.04 | 87.98 | 1.001× | 83.91–89.1 | 87.03–89.13 | 0 / 0 | 0 / 0 |
| MapSizes/9/valid/AllIssues | 378.6 | 384.8 | 0.984× | 365.8–394.7 | 377.4–397.3 | 144 / 144 | 1 / 1 |
| MapSizes/9/invalid/Check | 23.21 | 23.64 | 0.982× | 22.79–23.74 | 22.77–24.11 | 0 / 0 | 0 / 0 |
| MapSizes/9/invalid/AllIssues | 589.7 | 648.9 | 0.909× | 574.5–593.4 | 598.3–1869 | 288 / 288 | 10 / 10 |
| MapSizes/64/valid/Check | 488.8 | 530.3 | 0.922× | 467.4–505.4 | 481.2–1242 | 0 / 0 | 0 / 0 |
| MapSizes/64/valid/AllIssues | 3446 | 3857 | 0.893× | 3354–3609 | 3420–7696 | 1152 / 1152 | 1 / 1 |
| MapSizes/64/invalid/Check | 22.94 | 24.13 | 0.951× | 22.53–23.88 | 23.42–55.67 | 0 / 0 | 0 / 0 |
| MapSizes/64/invalid/AllIssues | 4819 | 5274 | 0.914× | 4761–4972 | 4971–5958 | 2176 / 2176 | 65 / 65 |
| MapSizes/1024/valid/Check | 7937 | 8543 | 0.929× | 7801–8019 | 7929–27552 | 0 / 0 | 0 / 0 |
| MapSizes/1024/valid/AllIssues | 89607 | 93450 | 0.959× | 89029–118859 | 90538–102762 | 18432 / 18432 | 1 / 1 |
| MapSizes/1024/invalid/Check | 23.98 | 27.56 | 0.870× | 23.63–25.02 | 24.14–52.61 | 0 / 0 | 0 / 0 |
| MapSizes/1024/invalid/AllIssues | 113689 | 132286 | 0.859× | 113057–114274 | 116279–172331 | 34816 / 34816 | 1025 / 1025 |
| MapPathKeys/empty/Check | 23.21 | 24.38 | 0.952× | 22.73–23.98 | 23.66–26.61 | 0 / 0 | 0 / 0 |
| MapPathKeys/empty/AllIssues | 36.16 | 34.27 | 1.055× | 35.35–37.34 | 33.28–56.87 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/Check | 24.99 | 25.75 | 0.970× | 24.21–25.77 | 24.59–46.96 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/AllIssues | 62.31 | 58.59 | 1.063× | 60.41–63.57 | 57.91–98.7 | 16 / 16 | 1 / 1 |
| MapPathKeys/slash/Check | 23.59 | 24.61 | 0.959× | 23.47–24.71 | 23.95–50.63 | 0 / 0 | 0 / 0 |
| MapPathKeys/slash/AllIssues | 89.34 | 87.59 | 1.020× | 87.48–91.08 | 82.59–251.8 | 24 / 24 | 2 / 2 |
| MapPathKeys/tilde/Check | 23.71 | 25.36 | 0.935× | 23.01–24.21 | 23.73–54.92 | 0 / 0 | 0 / 0 |
| MapPathKeys/tilde/AllIssues | 91.1 | 83.81 | 1.087× | 89.76–92.84 | 83.6–145.9 | 24 / 24 | 2 / 2 |
| MapPathKeys/both/Check | 25.64 | 26.07 | 0.984× | 24.91–26.2 | 25.71–41.02 | 0 / 0 | 0 / 0 |
| MapPathKeys/both/AllIssues | 91.06 | 82.29 | 1.107× | 87.01–91.43 | 80.49–110.5 | 40 / 40 | 2 / 2 |
| MapPathKeys/unicode/Check | 27.5 | 28.2 | 0.975× | 26.49–28.81 | 27.14–34.9 | 0 / 0 | 0 / 0 |
| MapPathKeys/unicode/AllIssues | 95.77 | 90.2 | 1.062× | 94.52–96.92 | 86.43–359.8 | 24 / 24 | 2 / 2 |
| MapPathKeys/invalid_utf8/Check | 25.13 | 26.2 | 0.959× | 24.43–25.98 | 25.42–35.71 | 0 / 0 | 0 / 0 |
| MapPathKeys/invalid_utf8/AllIssues | 94.65 | 86.97 | 1.088× | 93.3–96.49 | 85.67–127.7 | 24 / 24 | 2 / 2 |
| MapPathKeys/long/Check | 210.8 | 214.8 | 0.981× | 207.4–213.8 | 212.8–257.2 | 0 / 0 | 0 / 0 |
| MapPathKeys/long/AllIssues | 393.8 | 398.2 | 0.989× | 384.6–404 | 395.6–454.8 | 704 / 704 | 1 / 1 |
| MapPathKeys/long_escaped/Check | 145.3 | 145.5 | 0.999× | 142.7–150 | 144.9–156.1 | 0 / 0 | 0 / 0 |
| MapPathKeys/long_escaped/AllIssues | 1266 | 1297 | 0.976× | 1235–1363 | 1286–1666 | 1984 / 1984 | 3 / 3 |

[Raw samples](bench-small-map-iterator-stop-controls-2026-10-12.txt), [medians](bench-small-map-iterator-stop-controls-2026-10-12.json), [environment](bench-small-map-iterator-stop-controls-2026-10-12.environment.json).

## Maps

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamMaps/dive/invalid/Check/Velo | 33.19 | 33.26 | 0.998× | 32.94–34.17 | 33.02–33.34 | 0 / 0 | 0 / 0 |
| UpstreamMaps/dive/invalid/AllIssues/Velo | 80.66 | 76.54 | 1.054× | 79.61–85.3 | 75.82–97.48 | 16 / 16 | 0 / 0 |
| UpstreamMaps/dive/valid/Check/Velo | 36.39 | 36.4 | 1.000× | 36.07–37.46 | 36.08–37.3 | 0 / 0 | 0 / 0 |
| UpstreamMaps/dive/valid/AllIssues/Velo | 42.18 | 38.29 | 1.102× | 41.74–44.39 | 38.08–38.61 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/invalid/Check/Velo | 17.13 | 17.17 | 0.998× | 17.11–17.26 | 17.07–17.18 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/invalid/AllIssues/Velo | 46.49 | 45.23 | 1.028× | 46.1–47.23 | 45.16–45.78 | 8 / 8 | 0 / 0 |
| UpstreamMaps/gt/valid/Check/Velo | 13 | 13.04 | 0.997× | 12.91–13.12 | 12.98–13.12 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/valid/AllIssues/Velo | 15.13 | 14.63 | 1.034× | 15.06–15.32 | 14.52–14.72 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/invalid/Check/Velo | 13.66 | 13.57 | 1.007× | 13.47–13.73 | 13.42–13.79 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/invalid/AllIssues/Velo | 29.18 | 27.66 | 1.055× | 27.42–31.12 | 26.03–28.94 | 2 / 2 | 0 / 0 |
| UpstreamMaps/len/valid/Check/Velo | 4.736 | 4.903 | 0.966× | 4.699–4.745 | 4.781–5.098 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/valid/AllIssues/Velo | 5.89 | 5.898 | 0.999× | 5.848–5.906 | 5.867–6.138 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/invalid/Check/Velo | 4.786 | 4.817 | 0.994× | 4.748–4.977 | 4.775–4.825 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/invalid/AllIssues/Velo | 6.759 | 6.789 | 0.996× | 6.634–6.774 | 6.68–7.046 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/valid/Check/Velo | 4.835 | 4.831 | 1.001× | 4.766–4.868 | 4.813–4.943 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/valid/AllIssues/Velo | 5.874 | 5.903 | 0.995× | 5.812–5.925 | 5.873–5.995 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/invalid/Check/Velo | 22.94 | 23.21 | 0.988× | 22.61–23.33 | 23.14–23.89 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/invalid/AllIssues/Velo | 54.62 | 52.49 | 1.041× | 51.73–55.55 | 52.26–54.55 | 10 / 10 | 0 / 0 |
| UpstreamMaps/required/valid/Check/Velo | 4.664 | 4.661 | 1.001× | 4.608–4.677 | 4.649–5.037 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/valid/AllIssues/Velo | 5.816 | 5.849 | 0.994× | 5.744–5.892 | 5.808–5.981 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/invalid/Check/Velo | 37.91 | 37.78 | 1.003× | 37.37–38.74 | 37.62–38.41 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/invalid/AllIssues/Velo | 40.13 | 40.49 | 0.991× | 39.74–40.7 | 39.89–40.84 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/valid/Check/Velo | 34.47 | 34.92 | 0.987× | 33.65–35.59 | 34.43–36.49 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/valid/AllIssues/Velo | 36.01 | 36.61 | 0.984× | 35.45–37.06 | 36.12–36.77 | 0 / 0 | 0 / 0 |

[Raw samples](bench-small-map-iterator-stop-maps-2026-10-12.txt), [medians](bench-small-map-iterator-stop-maps-2026-10-12.json), [environment](bench-small-map-iterator-stop-maps-2026-10-12.environment.json).

## Large-repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapSizes/9/invalid/AllIssues | 603.9 | 611.8 | 0.987× | 588.4–639.2 | 588.7–633.2 | 288 / 288 | 10 / 10 |
| MapSizes/1024/invalid/AllIssues | 115793 | 114974 | 1.007× | 114719–121754 | 113863–120828 | 34816 / 34816 | 1025 / 1025 |

[Raw samples](bench-small-map-iterator-stop-large-repeat-2026-10-12.txt), [medians](bench-small-map-iterator-stop-large-repeat-2026-10-12.json), [environment](bench-small-map-iterator-stop-large-repeat-2026-10-12.environment.json).

## Focus

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 145.1 | 138.9 | 1.045× | 139.3–149.4 | 137.8–139.6 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 144.6 | 129.7 | 1.115× | 139.8–147.4 | 127.1–137.9 | 32 / 32 | 1 / 1 |

[Raw samples](bench-small-map-iterator-stop-focus-2026-10-12.txt), [medians](bench-small-map-iterator-stop-focus-2026-10-12.json), [environment](bench-small-map-iterator-stop-focus-2026-10-12.environment.json).
