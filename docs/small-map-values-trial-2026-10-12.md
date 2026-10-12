# Rejected small map value iterator

The baseline is PR #7 at `ed1a0d5`. Candidate `0dcfd34` adds a typed entry iterator. It caches two key/value pairs and sorts them together. Larger maps sort keys and yield each value. Generated diagnostics share one validation loop. Check retains direct map traversal.

The slowest complete nested map case improves from 155.7 to 141.9 ns, or 1.097×. Keys improves from 152.4 to 143.3 ns, or 1.064×. Both sample ranges do not overlap. Allocation and byte counts are unchanged.

The large-value control rejects this implementation. A valid two-entry map with 4 KB values moves from 52.65 to 753.4 ns for Validate, or 14.31 times slower. AllIssues moves from 55.38 to 711.0 ns, or 12.84 times slower. A valid nine-entry map moves from 365.8 to 1490 ns for AllIssues. The iterator passes complete values through a generic yield function. The prior generated body loads the map value where its fields are used. These timing results establish the cost. No assembly analysis has been done to count the copies.

All four modules pass generation, normal tests, race checks, and vet. The importer and generated source checks pass. Mode, map, time, and entry-iterator fuzz runs pass. All 1,685 case records match the baseline. The candidate covers 694 of 711 runtime statements, or 97.61%. The 33 new statements are covered. There are still 22 acceptance differences and four issue-list differences.

The before binary uses all six baseline generated files. The new large-value fixture is generated separately with the baseline generator. Both binaries use the same models and benchmark code. The new runtime helper is unused by the before generated code. See the [build evidence](small-map-values-overlay-evidence-2026-10-12.json) and [check output](small-map-values-checks-2026-10-12.txt).

Five alternating serial samples run with GOMAXPROCS=1. Complete structs use 500ms samples. Value controls use 100ms samples. Correctness runs and profiling finish before timing. The workstation is not CPU pinned. Ranges are sample ranges, not latency percentiles. All candidate source hashes match both timing environments. There are 144 paired groups, 288 medians, and 1,440 timing samples.

The next trial will yield ordered keys only. It will keep value loads in the generated body. The large-value fixture and early-error controls remain. The current full matrix describes the accepted PR #7 code until a replacement trial passes all gates.

## Complete structs

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| TestInterfaceErrValidation/invalid/Check/Velo | 4.95 | 4.875 | 1.015× | 4.874–5.002 | 4.819–4.897 | 0 / 0 | 0 / 0 |
| TestInterfaceErrValidation/invalid/AllIssues/Velo | 135.1 | 135.7 | 0.996× | 128–143.4 | 130.9–136.9 | 96 / 96 | 6 / 6 |
| TestInterfaceErrValidation/valid/Check/Velo | 4.495 | 4.498 | 0.999× | 4.412–4.583 | 4.407–4.637 | 0 / 0 | 0 / 0 |
| TestInterfaceErrValidation/valid/AllIssues/Velo | 5.264 | 5.279 | 0.997× | 5.166–5.53 | 5.182–5.327 | 0 / 0 | 0 / 0 |
| TestKeys/invalid/Check/Velo | 21.47 | 22.01 | 0.975× | 21.2–22.06 | 21.56–22.02 | 0 / 0 | 0 / 0 |
| TestKeys/invalid/AllIssues/Velo | 152.4 | 143.3 | 1.064× | 150.4–154.9 | 137.7–144.3 | 26 / 26 | 1 / 1 |
| TestKeys/valid/Check/Velo | 80.42 | 80.94 | 0.994× | 79.34–82.98 | 78.61–92.72 | 0 / 0 | 0 / 0 |
| TestKeys/valid/AllIssues/Velo | 95.83 | 91.52 | 1.047× | 94.42–102 | 89.1–91.83 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/invalid/Check/Velo | 29.01 | 29.5 | 0.983× | 28.65–30.58 | 29.07–29.58 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 118.6 | 109.1 | 1.087× | 117.9–125.2 | 102.6–109.2 | 16 / 16 | 1 / 1 |
| TestMapNestedEmptyStructs/valid/Check/Velo | 56.33 | 58.15 | 0.969× | 55.52–59.86 | 57.08–58.68 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/valid/AllIssues/Velo | 76.21 | 69.17 | 1.102× | 74.96–77.96 | 66.5–70.14 | 0 / 0 | 0 / 0 |
| TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 34.76 | 35.16 | 0.989× | 34.62–35.66 | 34.44–35.33 | 0 / 0 | 0 / 0 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 101.2 | 87.64 | 1.155× | 99.73–103.7 | 86.11–89.45 | 16 / 16 | 1 / 1 |
| TestThreeLevelNestedStructs/invalid/Check/Velo | 51.87 | 52.56 | 0.987× | 51.18–54.29 | 51.94–53.42 | 0 / 0 | 0 / 0 |
| TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 155.7 | 141.9 | 1.097× | 153.8–165.8 | 138.5–144 | 32 / 32 | 1 / 1 |
| TestThreeLevelNestedStructs/valid/Check/Velo | 65.08 | 64.19 | 1.014× | 64.25–65.42 | 62.83–66.79 | 0 / 0 | 0 / 0 |
| TestThreeLevelNestedStructs/valid/AllIssues/Velo | 88.8 | 76.1 | 1.167× | 87.09–89.79 | 74.19–77.51 | 0 / 0 | 0 / 0 |

[Raw samples](bench-small-map-values-structs-2026-10-12.txt), [medians](bench-small-map-values-structs-2026-10-12.json), [environment](bench-small-map-values-structs-2026-10-12.environment.json).

## Value copy controls

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| small/0/invalid_false/Check | 3.987 | 4.02 | 0.992× | 3.832–4.084 | 3.908–4.089 | 0 / 0 | 0 / 0 |
| small/0/invalid_false/Validate | 6.346 | 2.373 | 2.674× | 6.275–6.41 | 2.368–2.386 | 0 / 0 | 0 / 0 |
| small/0/invalid_false/AllIssues | 6.603 | 3.175 | 2.080× | 6.495–6.722 | 3.16–3.204 | 0 / 0 | 0 / 0 |
| large/0/invalid_false/Check | 3.969 | 3.989 | 0.995× | 3.874–4.123 | 3.84–4.107 | 0 / 0 | 0 / 0 |
| large/0/invalid_false/Validate | 6.231 | 2.562 | 2.432× | 6.147–6.386 | 2.489–2.589 | 0 / 0 | 0 / 0 |
| large/0/invalid_false/AllIssues | 6.551 | 3.211 | 2.040× | 6.44–6.648 | 3.153–3.234 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_false/Check | 3.9 | 3.985 | 0.979× | 3.736–4.116 | 3.841–4.188 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_false/Validate | 6.186 | 2.52 | 2.455× | 6.018–6.274 | 2.489–2.617 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_false/AllIssues | 6.558 | 3.198 | 2.051× | 6.444–6.846 | 3.137–3.299 | 0 / 0 | 0 / 0 |
| small/0/invalid_true/Check | 4.023 | 4.062 | 0.990× | 3.911–4.072 | 3.968–4.112 | 0 / 0 | 0 / 0 |
| small/0/invalid_true/Validate | 6.209 | 2.298 | 2.702× | 6.11–6.268 | 2.27–2.454 | 0 / 0 | 0 / 0 |
| small/0/invalid_true/AllIssues | 6.562 | 3.188 | 2.058× | 6.444–6.644 | 3.173–3.238 | 0 / 0 | 0 / 0 |
| large/0/invalid_true/Check | 3.909 | 4 | 0.977× | 3.757–4.067 | 3.809–4.265 | 0 / 0 | 0 / 0 |
| large/0/invalid_true/Validate | 6.194 | 2.626 | 2.359× | 6.122–6.344 | 2.531–2.743 | 0 / 0 | 0 / 0 |
| large/0/invalid_true/AllIssues | 6.444 | 3.191 | 2.019× | 6.371–6.497 | 3.161–3.254 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_true/Check | 3.918 | 3.883 | 1.009× | 3.82–4.083 | 3.808–4.018 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_true/Validate | 6.139 | 2.544 | 2.413× | 6.072–6.224 | 2.521–2.568 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_true/AllIssues | 6.459 | 3.232 | 1.998× | 6.371–6.844 | 3.174–3.246 | 0 / 0 | 0 / 0 |
| small/1/invalid_false/Check | 27.86 | 27.87 | 1.000× | 27.31–29.45 | 27.78–28.36 | 0 / 0 | 0 / 0 |
| small/1/invalid_false/Validate | 34.98 | 29.56 | 1.183× | 34.64–36.12 | 29.2–30.67 | 0 / 0 | 0 / 0 |
| small/1/invalid_false/AllIssues | 36.32 | 30.68 | 1.184× | 35.8–36.76 | 29.44–31.28 | 0 / 0 | 0 / 0 |
| large/1/invalid_false/Check | 28.05 | 28.06 | 1.000× | 27.54–29.13 | 27.56–28.76 | 0 / 0 | 0 / 0 |
| large/1/invalid_false/Validate | 39.07 | 150.5 | 0.260× | 38.31–39.8 | 141.4–156.4 | 0 / 0 | 0 / 0 |
| large/1/invalid_false/AllIssues | 41.17 | 150.7 | 0.273× | 39.57–41.3 | 145.3–154.3 | 0 / 0 | 0 / 0 |
| large_key_rule/1/invalid_false/Check | 85.97 | 78.4 | 1.097× | 77.44–88.15 | 76.26–89.21 | 0 / 0 | 0 / 0 |
| large_key_rule/1/invalid_false/Validate | 82.01 | 196.7 | 0.417× | 78.79–85.06 | 188–210.8 | 48 / 48 | 2 / 2 |
| large_key_rule/1/invalid_false/AllIssues | 75.23 | 189.4 | 0.397× | 74.27–76.42 | 187.5–194.3 | 16 / 16 | 1 / 1 |
| small/1/invalid_true/Check | 24.54 | 25.15 | 0.976× | 24.13–24.68 | 24.92–25.73 | 0 / 0 | 0 / 0 |
| small/1/invalid_true/Validate | 88.83 | 76.33 | 1.164× | 86.81–91.06 | 73.99–78.62 | 56 / 56 | 2 / 2 |
| small/1/invalid_true/AllIssues | 71.46 | 63.09 | 1.133× | 69.75–72.77 | 61.62–63.78 | 24 / 24 | 1 / 1 |
| large/1/invalid_true/Check | 24.17 | 24.25 | 0.997× | 23.63–24.81 | 23.3–24.7 | 0 / 0 | 0 / 0 |
| large/1/invalid_true/Validate | 92.37 | 201.5 | 0.458× | 91.14–94.65 | 197.9–207 | 56 / 56 | 2 / 2 |
| large/1/invalid_true/AllIssues | 76.63 | 192.5 | 0.398× | 74.28–77.36 | 184.8–196 | 24 / 24 | 1 / 1 |
| large_key_rule/1/invalid_true/Check | 78.65 | 84.24 | 0.934× | 77.37–83.98 | 79.3–85.24 | 0 / 0 | 0 / 0 |
| large_key_rule/1/invalid_true/Validate | 83.63 | 199.3 | 0.420× | 81.55–84.77 | 194.1–209.8 | 48 / 48 | 2 / 2 |
| large_key_rule/1/invalid_true/AllIssues | 103.6 | 216.6 | 0.478× | 99.39–107.6 | 213.5–230.8 | 40 / 40 | 2 / 2 |
| small/2/invalid_false/Check | 32.75 | 32.82 | 0.998× | 31.98–33.33 | 32.72–33.01 | 0 / 0 | 0 / 0 |
| small/2/invalid_false/Validate | 49.6 | 39.49 | 1.256× | 49.18–50.19 | 39.17–39.55 | 0 / 0 | 0 / 0 |
| small/2/invalid_false/AllIssues | 48.91 | 40.86 | 1.197× | 48.52–49.38 | 40.63–41.86 | 0 / 0 | 0 / 0 |
| large/2/invalid_false/Check | 33.27 | 33.14 | 1.004× | 33.02–33.78 | 32.13–33.56 | 0 / 0 | 0 / 0 |
| large/2/invalid_false/Validate | 52.65 | 753.4 | 0.070× | 52.58–54.17 | 742.9–768.3 | 0 / 0 | 0 / 0 |
| large/2/invalid_false/AllIssues | 55.38 | 711 | 0.078× | 55.04–56.42 | 708.2–718.9 | 0 / 0 | 0 / 0 |
| large_key_rule/2/invalid_false/Check | 84.9 | 79.28 | 1.071× | 77.45–85.69 | 76.26–84.72 | 0 / 0 | 0 / 0 |
| large_key_rule/2/invalid_false/Validate | 92.33 | 734.7 | 0.126× | 90.28–95.12 | 726.2–740 | 48 / 48 | 2 / 2 |
| large_key_rule/2/invalid_false/AllIssues | 118.2 | 787.2 | 0.150× | 116.2–119.7 | 768.1–794.9 | 32 / 32 | 2 / 2 |
| small/2/invalid_true/Check | 23.9 | 24.51 | 0.975× | 23.8–24.59 | 24.02–25.24 | 0 / 0 | 0 / 0 |
| small/2/invalid_true/Validate | 98.53 | 92.79 | 1.062× | 95.6–100.2 | 90.21–93.38 | 56 / 56 | 2 / 2 |
| small/2/invalid_true/AllIssues | 114.9 | 102.7 | 1.119× | 109–116.7 | 100.5–107.9 | 48 / 48 | 2 / 2 |
| large/2/invalid_true/Check | 24.41 | 24.01 | 1.017× | 23.95–25.14 | 23.73–24.37 | 0 / 0 | 0 / 0 |
| large/2/invalid_true/Validate | 102.7 | 752.3 | 0.137× | 102.2–105.8 | 747.2–760.9 | 56 / 56 | 2 / 2 |
| large/2/invalid_true/AllIssues | 124.7 | 800.1 | 0.156× | 117.4–126.2 | 771.1–802.8 | 48 / 48 | 2 / 2 |
| large_key_rule/2/invalid_true/Check | 77.85 | 78.45 | 0.992× | 76.29–78.89 | 77.55–79.95 | 0 / 0 | 0 / 0 |
| large_key_rule/2/invalid_true/Validate | 94.45 | 731 | 0.129× | 90.3–95.58 | 725.7–737 | 48 / 48 | 2 / 2 |
| large_key_rule/2/invalid_true/AllIssues | 177.6 | 848.5 | 0.209× | 170.7–185.3 | 824.1–851 | 80 / 80 | 4 / 4 |
| small/3/invalid_false/Check | 37.38 | 37.71 | 0.991× | 37.37–37.74 | 37.08–37.75 | 0 / 0 | 0 / 0 |
| small/3/invalid_false/Validate | 67.42 | 68.58 | 0.983× | 66.91–68.59 | 67.6–71.83 | 0 / 0 | 0 / 0 |
| small/3/invalid_false/AllIssues | 67.11 | 69.3 | 0.968× | 65.25–72.82 | 68.54–71.25 | 0 / 0 | 0 / 0 |
| large/3/invalid_false/Check | 37.59 | 37.69 | 0.997× | 37.19–38.29 | 36.66–37.82 | 0 / 0 | 0 / 0 |
| large/3/invalid_false/Validate | 71.08 | 434.7 | 0.164× | 70.49–72.64 | 407.4–448.6 | 0 / 0 | 0 / 0 |
| large/3/invalid_false/AllIssues | 72.56 | 434.3 | 0.167× | 71.55–74.52 | 410.3–449.7 | 0 / 0 | 0 / 0 |
| large_key_rule/3/invalid_false/Check | 78.74 | 76.89 | 1.024× | 76.98–79.32 | 75.99–79.81 | 0 / 0 | 0 / 0 |
| large_key_rule/3/invalid_false/Validate | 109.9 | 246 | 0.447× | 104.9–110.1 | 240.6–275.8 | 48 / 48 | 2 / 2 |
| large_key_rule/3/invalid_false/AllIssues | 174.7 | 535.6 | 0.326× | 168.3–176.3 | 528.2–558.2 | 48 / 48 | 3 / 3 |
| small/3/invalid_true/Check | 23.73 | 24.02 | 0.988× | 22.99–24.28 | 23.44–25.42 | 0 / 0 | 0 / 0 |
| small/3/invalid_true/Validate | 113.1 | 114.1 | 0.991× | 108.4–113.8 | 112.1–117.1 | 56 / 56 | 2 / 2 |
| small/3/invalid_true/AllIssues | 165.3 | 165.7 | 0.998× | 159–167.9 | 163.3–168.1 | 72 / 72 | 3 / 3 |
| large/3/invalid_true/Check | 23.37 | 23.13 | 1.010× | 23.2–23.56 | 22.73–23.74 | 0 / 0 | 0 / 0 |
| large/3/invalid_true/Validate | 119.1 | 248.5 | 0.479× | 116.1–120.5 | 240.9–259.3 | 56 / 56 | 2 / 2 |
| large/3/invalid_true/AllIssues | 177.2 | 561.1 | 0.316× | 175.5–181 | 555–591.7 | 72 / 72 | 3 / 3 |
| large_key_rule/3/invalid_true/Check | 77.91 | 77.39 | 1.007× | 76.91–78.53 | 75.09–78.57 | 0 / 0 | 0 / 0 |
| large_key_rule/3/invalid_true/Validate | 108.3 | 246.5 | 0.439× | 107–118.3 | 239.7–257.2 | 48 / 48 | 2 / 2 |
| large_key_rule/3/invalid_true/AllIssues | 254.8 | 624 | 0.408× | 247.5–256.3 | 602.3–638.9 | 120 / 120 | 6 / 6 |
| small/8/invalid_false/Check | 46.63 | 46.69 | 0.999× | 46.33–47 | 45.7–48.09 | 0 / 0 | 0 / 0 |
| small/8/invalid_false/Validate | 159.9 | 160.1 | 0.999× | 156.9–163.8 | 158.3–164.8 | 0 / 0 | 0 / 0 |
| small/8/invalid_false/AllIssues | 158.4 | 161.8 | 0.979× | 156.1–163.3 | 155.7–169.6 | 0 / 0 | 0 / 0 |
| large/8/invalid_false/Check | 45.13 | 44.27 | 1.019× | 44.15–45.52 | 43.69–44.59 | 0 / 0 | 0 / 0 |
| large/8/invalid_false/Validate | 165.2 | 1063 | 0.155× | 162.6–167.5 | 1052–1159 | 0 / 0 | 0 / 0 |
| large/8/invalid_false/AllIssues | 166.2 | 1106 | 0.150× | 163.2–169.6 | 1050–1150 | 0 / 0 | 0 / 0 |
| large_key_rule/8/invalid_false/Check | 74.95 | 74.88 | 1.001× | 70.93–75.44 | 71.43–75.09 | 0 / 0 | 0 / 0 |
| large_key_rule/8/invalid_false/Validate | 207.6 | 339.3 | 0.612× | 204.4–209.6 | 334.9–361.1 | 48 / 48 | 2 / 2 |
| large_key_rule/8/invalid_false/AllIssues | 454.6 | 1401 | 0.324× | 445–460.8 | 1391–1463 | 128 / 128 | 8 / 8 |
| small/8/invalid_true/Check | 13.72 | 14.06 | 0.976× | 13.58–13.91 | 13.61–14.44 | 0 / 0 | 0 / 0 |
| small/8/invalid_true/Validate | 208 | 214.1 | 0.972× | 204.5–223 | 209.3–215.5 | 56 / 56 | 2 / 2 |
| small/8/invalid_true/AllIssues | 448.2 | 446.1 | 1.005× | 436–1050 | 436.9–451.1 | 192 / 192 | 8 / 8 |
| large/8/invalid_true/Check | 13.51 | 13.44 | 1.005× | 13.41–13.73 | 13.29–13.63 | 0 / 0 | 0 / 0 |
| large/8/invalid_true/Validate | 223.4 | 355 | 0.629× | 221–231.4 | 338.5–370.3 | 56 / 56 | 2 / 2 |
| large/8/invalid_true/AllIssues | 461.8 | 1478 | 0.312× | 458.3–484.3 | 1400–1539 | 192 / 192 | 8 / 8 |
| large_key_rule/8/invalid_true/Check | 73.59 | 72.39 | 1.017× | 71.74–74.54 | 70.5–73.88 | 0 / 0 | 0 / 0 |
| large_key_rule/8/invalid_true/Validate | 208.7 | 341.9 | 0.610× | 203.5–210.4 | 324.3–349.8 | 48 / 48 | 2 / 2 |
| large_key_rule/8/invalid_true/AllIssues | 675.8 | 1687 | 0.401× | 665.6–690.4 | 1606–1692 | 320 / 320 | 16 / 16 |
| small/9/invalid_false/Check | 84.26 | 84.06 | 1.002× | 83.49–84.46 | 81.06–84.97 | 0 / 0 | 0 / 0 |
| small/9/invalid_false/Validate | 372.4 | 376.9 | 0.988× | 365.5–377.7 | 367.6–385.1 | 144 / 144 | 1 / 1 |
| small/9/invalid_false/AllIssues | 370.3 | 374.5 | 0.989× | 362.6–385.4 | 370–386.8 | 144 / 144 | 1 / 1 |
| large/9/invalid_false/Check | 81.4 | 84.28 | 0.966× | 80.32–84.17 | 79.23–84.57 | 0 / 0 | 0 / 0 |
| large/9/invalid_false/Validate | 373.9 | 1529 | 0.245× | 360.2–382 | 1344–1579 | 144 / 144 | 1 / 1 |
| large/9/invalid_false/AllIssues | 365.8 | 1490 | 0.246× | 356.8–382.4 | 1416–1662 | 144 / 144 | 1 / 1 |
| large_key_rule/9/invalid_false/Check | 79.08 | 78.29 | 1.010× | 77.64–86.57 | 77.58–81.61 | 0 / 0 | 0 / 0 |
| large_key_rule/9/invalid_false/Validate | 327 | 465.8 | 0.702× | 324.2–350.7 | 456.5–498 | 192 / 192 | 3 / 3 |
| large_key_rule/9/invalid_false/AllIssues | 608.5 | 1760 | 0.346× | 591.3–618.3 | 1620–1840 | 288 / 288 | 10 / 10 |
| small/9/invalid_true/Check | 22.63 | 22.7 | 0.997× | 22.47–22.91 | 22.33–23.35 | 0 / 0 | 0 / 0 |
| small/9/invalid_true/Validate | 342.4 | 348.5 | 0.982× | 335.2–353.2 | 345.4–375.1 | 200 / 200 | 3 / 3 |
| small/9/invalid_true/AllIssues | 603.4 | 619.4 | 0.974× | 590.3–612.1 | 599.2–636.5 | 360 / 360 | 10 / 10 |
| large/9/invalid_true/Check | 23.38 | 23.41 | 0.999× | 23.06–23.7 | 22.22–23.55 | 0 / 0 | 0 / 0 |
| large/9/invalid_true/Validate | 343.9 | 478.3 | 0.719× | 336.6–354.7 | 449.6–488.5 | 200 / 200 | 3 / 3 |
| large/9/invalid_true/AllIssues | 616.3 | 1791 | 0.344× | 594.5–622.9 | 1727–1793 | 360 / 360 | 10 / 10 |
| large_key_rule/9/invalid_true/Check | 78.93 | 77.86 | 1.014× | 76.19–80.75 | 77.47–80.72 | 0 / 0 | 0 / 0 |
| large_key_rule/9/invalid_true/Validate | 332 | 460.2 | 0.721× | 328.8–335.8 | 442.8–480.8 | 192 / 192 | 3 / 3 |
| large_key_rule/9/invalid_true/AllIssues | 857.9 | 1915 | 0.448× | 824.6–873 | 1909–2299 | 504 / 504 | 19 / 19 |
| small/64/invalid_false/Check | 466.3 | 480.7 | 0.970× | 457.3–476.6 | 474–786.3 | 0 / 0 | 0 / 0 |
| small/64/invalid_false/Validate | 3293 | 3291 | 1.001× | 3225–3384 | 3210–3380 | 1152 / 1152 | 1 / 1 |
| small/64/invalid_false/AllIssues | 3314 | 3352 | 0.989× | 3183–3463 | 3174–3465 | 1152 / 1152 | 1 / 1 |
| large/64/invalid_false/Check | 451 | 446.7 | 1.010× | 430.1–479.6 | 425.5–492.3 | 0 / 0 | 0 / 0 |
| large/64/invalid_false/Validate | 3331 | 12210 | 0.273× | 3301–3491 | 11946–12804 | 1152 / 1152 | 1 / 1 |
| large/64/invalid_false/AllIssues | 3379 | 12321 | 0.274× | 3294–3398 | 12178–12478 | 1152 / 1152 | 1 / 1 |
| large_key_rule/64/invalid_false/Check | 91.78 | 91.92 | 0.998× | 90.17–93.17 | 91.34–96.51 | 0 / 0 | 0 / 0 |
| large_key_rule/64/invalid_false/Validate | 2817 | 2983 | 0.944× | 2801–2874 | 2833–3146 | 1200 / 1200 | 3 / 3 |
| large_key_rule/64/invalid_false/AllIssues | 5081 | 14560 | 0.349× | 5015–5149 | 14253–15168 | 2176 / 2176 | 65 / 65 |
| small/64/invalid_true/Check | 23.2 | 22.71 | 1.022× | 22.64–24.19 | 22.44–23.36 | 0 / 0 | 0 / 0 |
| small/64/invalid_true/Validate | 2824 | 2867 | 0.985× | 2765–2915 | 2812–2931 | 1208 / 1208 | 3 / 3 |
| small/64/invalid_true/AllIssues | 4908 | 5054 | 0.971× | 4842–5096 | 4904–5140 | 2688 / 2688 | 65 / 65 |
| large/64/invalid_true/Check | 23.56 | 23.33 | 1.010× | 23.25–25.06 | 22.86–23.57 | 0 / 0 | 0 / 0 |
| large/64/invalid_true/Validate | 2828 | 2973 | 0.951× | 2800–2920 | 2891–3116 | 1208 / 1208 | 3 / 3 |
| large/64/invalid_true/AllIssues | 5109 | 15067 | 0.339× | 5057–5248 | 14345–15474 | 2688 / 2688 | 65 / 65 |
| large_key_rule/64/invalid_true/Check | 92.1 | 93.27 | 0.987× | 90.95–92.56 | 90.95–93.63 | 0 / 0 | 0 / 0 |
| large_key_rule/64/invalid_true/Validate | 2823 | 2997 | 0.942× | 2766–2944 | 2949–3251 | 1200 / 1200 | 3 / 3 |
| large_key_rule/64/invalid_true/AllIssues | 6828 | 16473 | 0.414× | 6663–6894 | 15968–16939 | 3712 / 3712 | 129 / 129 |

[Raw samples](bench-small-map-values-copies-2026-10-12.txt), [medians](bench-small-map-values-copies-2026-10-12.json), [environment](bench-small-map-values-copies-2026-10-12.environment.json).
