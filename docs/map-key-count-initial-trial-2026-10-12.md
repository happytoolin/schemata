# Initial map key count trial

Candidate b329e76 sizes the key slice to len(map), writes each key by index, and stops after that count. Baseline is PR #11 at 2fcd220. The two-second Keys target improves from 135.4 to 129.3 ns (1.047×), with separate ranges. The struct control run confirms a 137.8 to 129.5 ns gain (1.064×), with separate ranges.

Two copy controls have initial separate slower ranges: empty large-key-rule complete diagnostics (6.632 to 7.044 ns) and boundary two-entry Check (24.11 to 24.86 ns). Their one-second repeats overlap (6.64 to 7.32 ns and 26.85 to 25.41 ns). The Check method source is unchanged. Its timing cause is unproved. The empty-map median remains slower. Revise the collector to skip buffer setup and iteration when the count is zero before accepting the change. The canonical matrix retains PR #11.

All four modules pass generation, tests, race checks, and vet. Importer and generated source checks pass. Mode, map, time, and entry fuzzing pass. All 1,685 case records are byte-identical. All 664 Check methods are source-identical. See [checks](map-key-count-checks-2026-10-12.txt), [case evidence](map-key-count-case-evidence-2026-10-12.json), and [source evidence](map-key-count-source-evidence-2026-10-12.json).

There are 225 pairs, 450 medians, and 2250 samples. Five alternating serial rounds use GOMAXPROCS=1. Allocation and byte counts are unchanged. Every candidate source hash matches b329e76. Fuzzing and correctness finish before timing. Ranges are sample ranges, not latency percentiles. All initial and repeat rows remain below.

## Focus

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 135.4 | 129.3 | 1.047× | 132.4–156.2 | 128.3–130.2 | 26 / 26 | 1 / 1 |

[Samples](bench-map-key-count-focus-2026-10-12.txt), [medians](bench-map-key-count-focus-2026-10-12.json), [environment](bench-map-key-count-focus-2026-10-12.environment.json).

## Structs

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 5.019 | 4.928 | 1.018× | 4.947–5.756 | 4.873–6.352 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 122.3 | 120.4 | 1.016× | 118.7–131.2 | 115.9–122.2 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.575 | 4.526 | 1.011× | 4.526–4.71 | 4.41–4.738 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.298 | 5.186 | 1.022× | 5.278–5.841 | 5.157–5.316 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 21.81 | 21.43 | 1.018× | 21.6–22.1 | 21.36–21.49 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 137.8 | 129.5 | 1.064× | 135.9–141.9 | 128.5–130.4 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 80.8 | 79.24 | 1.020× | 80.52–82.01 | 79.03–79.69 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 84.12 | 79.02 | 1.065× | 83.77–86.12 | 77.82–83.36 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.52 | 28.79 | 1.025× | 29.29–29.75 | 28.51–33.19 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 93.08 | 91.67 | 1.015× | 92.86–93.73 | 90.88–94.91 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 57.48 | 56.11 | 1.024× | 56.46–58.16 | 55.05–57.73 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 58.01 | 56.93 | 1.019× | 57.15–60.27 | 56.4–58.11 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/Check/Velo | 31.71 | 31.46 | 1.008× | 31.19–39.3 | 31.42–34.01 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/invalid/AllIssues/Velo | 68.44 | 66.28 | 1.033× | 66.74–84.15 | 65.96–69.12 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/valid/Check/Velo | 33.14 | 32.57 | 1.018× | 32.47–33.32 | 32.08–32.68 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructFallbackWithKeysOnly/valid/AllIssues/Velo | 34.21 | 33.67 | 1.016× | 33.09–35.99 | 33.4–34.55 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 35.02 | 34.64 | 1.011× | 34.46–37.09 | 34.28–37.05 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 82.42 | 82.13 | 1.004× | 80.57–88.96 | 80.11–83.96 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.36 | 52.53 | 0.997× | 51.17–55.84 | 51.55–53.52 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 124.5 | 123.7 | 1.006× | 120.6–140.4 | 121.1–124.9 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 65.52 | 64.41 | 1.017× | 62.87–69.84 | 63.73–65.38 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 67.95 | 67.12 | 1.012× | 66.59–72.48 | 66.7–68.9 | 0 / 0 | 0 / 0 |

[Samples](bench-map-key-count-structs-2026-10-12.txt), [medians](bench-map-key-count-structs-2026-10-12.json), [environment](bench-map-key-count-structs-2026-10-12.environment.json).

## Copies

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/small/0/invalid_false/Check | 4.024 | 4.053 | 0.993× | 3.857–4.287 | 3.864–4.159 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/Validate | 2.312 | 2.348 | 0.985× | 2.288–2.734 | 2.293–2.499 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/AllIssues | 3.201 | 3.319 | 0.964× | 3.143–3.446 | 3.226–3.416 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Check | 4.048 | 4.227 | 0.958× | 3.96–4.144 | 4.059–4.562 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Validate | 2.435 | 2.434 | 1.000× | 2.322–2.474 | 2.297–2.476 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/AllIssues | 3.267 | 3.374 | 0.968× | 3.162–3.33 | 3.253–4.937 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Check | 3.984 | 4.18 | 0.953× | 3.953–4.223 | 3.922–4.772 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Validate | 6.244 | 7.39 | 0.845× | 6.128–6.894 | 6.652–18.68 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/AllIssues | 6.716 | 7.199 | 0.933× | 6.531–49.83 | 6.9–9.095 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Check | 3.968 | 3.963 | 1.001× | 3.861–98.19 | 3.821–4.103 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Validate | 6.267 | 6.274 | 0.999× | 6.136–7.495 | 6.057–6.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/AllIssues | 6.512 | 6.916 | 0.942× | 6.456–7.339 | 6.849–8.941 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Check | 4.083 | 3.922 | 1.041× | 3.837–4.832 | 3.823–5.25 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Validate | 2.407 | 2.384 | 1.010× | 2.244–2.833 | 2.372–2.464 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/AllIssues | 3.444 | 3.363 | 1.024× | 3.101–3.714 | 3.233–3.708 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Check | 4.196 | 4.246 | 0.988× | 3.803–4.594 | 3.896–14.75 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Validate | 2.42 | 2.524 | 0.959× | 2.283–2.589 | 2.394–10.58 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/AllIssues | 3.314 | 3.373 | 0.983× | 3.152–3.449 | 3.183–4.352 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Check | 4.047 | 4.111 | 0.984× | 3.828–4.442 | 3.846–5.814 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Validate | 6.366 | 7.335 | 0.868× | 6.041–6.676 | 6.574–7.992 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/AllIssues | 6.699 | 7.755 | 0.864× | 6.393–7.026 | 6.947–9.929 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Check | 4.105 | 4.153 | 0.988× | 3.939–4.306 | 3.998–5.702 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Validate | 6.402 | 6.514 | 0.983× | 6.192–6.635 | 6.071–8.782 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 6.632 | 7.044 | 0.942× | 6.362–6.645 | 6.95–7.308 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Check | 29.04 | 29.02 | 1.001× | 27.26–30.37 | 27.89–33.94 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Validate | 26.85 | 27.25 | 0.985× | 25.46–29.37 | 25.56–28.85 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/AllIssues | 28.52 | 27.86 | 1.024× | 26.64–30.32 | 27.45–44.43 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Check | 29.32 | 29.86 | 0.982× | 26.76–31.57 | 28.52–38.27 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Validate | 27.06 | 27.11 | 0.998× | 25.71–31.24 | 26.53–36.99 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/AllIssues | 27.75 | 27.44 | 1.011× | 26.26–29.33 | 26.64–95.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Check | 28.09 | 28.17 | 0.997× | 27.27–30.22 | 27.34–215.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Validate | 38.55 | 37.1 | 1.039× | 37.65–38.99 | 35.36–85.83 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/AllIssues | 40.47 | 37.96 | 1.066× | 39.62–42.02 | 36.54–49.88 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Check | 79.78 | 86.34 | 0.924× | 75.69–86.72 | 78.52–104.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Validate | 85.3 | 77.89 | 1.095× | 76.43–145.9 | 74.62–113.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_false/AllIssues | 77.2 | 69.92 | 1.104× | 71.61–92.11 | 69.53–93.09 | 16 / 16 | 1 / 1 |
| MapValueCopies/small/1/invalid_true/Check | 25.7 | 24.99 | 1.028× | 24.86–27.01 | 24.23–30.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_true/Validate | 76.53 | 78.37 | 0.977× | 74.79–83.11 | 76.5–90.39 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/1/invalid_true/AllIssues | 58.28 | 61.39 | 0.949× | 56.9–67.96 | 58.17–63.84 | 24 / 24 | 1 / 1 |
| MapValueCopies/boundary/1/invalid_true/Check | 24.65 | 25.54 | 0.965× | 23.78–32.64 | 25.22–29.63 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_true/Validate | 77.36 | 81.18 | 0.953× | 75.38–376.5 | 78.01–97.35 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/1/invalid_true/AllIssues | 60.79 | 59.85 | 1.016× | 55.95–83.74 | 58.73–62.99 | 24 / 24 | 1 / 1 |
| MapValueCopies/large/1/invalid_true/Check | 24.25 | 24.37 | 0.995× | 23.86–26.86 | 24.3–26.63 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_true/Validate | 90.69 | 88.31 | 1.027× | 88.49–109.5 | 87.29–93.53 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/1/invalid_true/AllIssues | 75.22 | 70.17 | 1.072× | 73.22–129.7 | 68.29–77.09 | 24 / 24 | 1 / 1 |
| MapValueCopies/large_key_rule/1/invalid_true/Check | 86.66 | 81.21 | 1.067× | 78.57–154.3 | 79.08–89.13 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_true/Validate | 82.73 | 82.06 | 1.008× | 80.76–136 | 74.42–87.57 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_true/AllIssues | 102.3 | 100.9 | 1.014× | 101.7–124.7 | 92.93–110.3 | 40 / 40 | 2 / 2 |
| MapValueCopies/small/2/invalid_false/Check | 33.19 | 34.3 | 0.968× | 32.72–34.39 | 32.91–36.19 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/Validate | 36.75 | 37.3 | 0.985× | 35.93–37.77 | 36.22–38.01 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/AllIssues | 38.97 | 39.74 | 0.981× | 38.21–42.24 | 38.05–44.82 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Check | 32.61 | 33.46 | 0.975× | 32.35–48.4 | 32.25–37.57 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Validate | 38.82 | 39.7 | 0.978× | 38.44–39.18 | 38.86–46.04 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/AllIssues | 40.57 | 41.49 | 0.978× | 39.95–41.54 | 40.93–48.97 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Check | 34.6 | 35.1 | 0.986× | 32.85–52.43 | 32.23–71.69 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Validate | 56.71 | 52.34 | 1.083× | 52.42–63.12 | 51.01–75.61 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/AllIssues | 55.93 | 54.41 | 1.028× | 54.25–64.4 | 51.82–63.39 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Check | 80.03 | 96.04 | 0.833× | 78.21–90.04 | 76.89–106.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Validate | 99.21 | 111.7 | 0.888× | 87.62–102 | 85.94–157.3 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_false/AllIssues | 123 | 128.7 | 0.956× | 114.9–130.3 | 110.9–673.2 | 32 / 32 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/Check | 25.3 | 26.29 | 0.962× | 24.69–27.16 | 24.3–42.94 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_true/Validate | 90 | 100.4 | 0.896× | 85.1–94.96 | 86.61–123.3 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/AllIssues | 102.9 | 104.8 | 0.982× | 96.91–111.6 | 97.91–126.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/Check | 24.11 | 24.86 | 0.970× | 23.86–24.59 | 24.62–26.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_true/Validate | 88.05 | 95.83 | 0.919× | 85.6–97.78 | 87.67–100.3 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/AllIssues | 102 | 100.2 | 1.018× | 96.05–118.2 | 96.71–109.3 | 48 / 48 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/Check | 24.88 | 24.11 | 1.032× | 23.39–33.03 | 23.45–24.68 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_true/Validate | 116.3 | 99.88 | 1.164× | 99.61–160.2 | 96.88–115.2 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/AllIssues | 126.1 | 118.9 | 1.061× | 118.4–152.4 | 116.3–132.1 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/Check | 80.07 | 80.18 | 0.999× | 77.06–83.7 | 76.9–85.94 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_true/Validate | 94.23 | 87.61 | 1.076× | 92.9–142.8 | 85.68–113 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/AllIssues | 178.1 | 172.3 | 1.034× | 171.3–283.1 | 169.2–246.7 | 80 / 80 | 4 / 4 |
| MapValueCopies/small/3/invalid_false/Check | 38.23 | 38.44 | 0.995× | 37.45–42.31 | 37.74–53.78 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/Validate | 45.93 | 47.18 | 0.974× | 45.45–47.21 | 44.8–62.27 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/AllIssues | 48.82 | 48.59 | 1.005× | 47.99–50.95 | 47.67–60.22 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Check | 37.38 | 37.35 | 1.001× | 36.68–38.23 | 37.1–47.31 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Validate | 48.63 | 48.32 | 1.006× | 48.22–52.72 | 47.96–58.96 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/AllIssues | 50.78 | 50.95 | 0.997× | 49.04–60.71 | 49.58–69.16 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Check | 37.57 | 37.69 | 0.997× | 36.56–41.96 | 37–42.57 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Validate | 72.37 | 69.88 | 1.036× | 69.21–80.71 | 67.29–165.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/AllIssues | 76.03 | 70.5 | 1.078× | 71.83–106 | 69.86–104.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Check | 79.53 | 79.47 | 1.001× | 77.42–132.5 | 77.57–94.77 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Validate | 113.2 | 104.5 | 1.083× | 105.8–394.2 | 103–119 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_false/AllIssues | 176.5 | 169.2 | 1.043× | 174–1148 | 164.6–190.2 | 48 / 48 | 3 / 3 |
| MapValueCopies/small/3/invalid_true/Check | 25.09 | 24.05 | 1.043× | 23.96–209.8 | 23.31–27.41 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_true/Validate | 99.12 | 99.17 | 0.999× | 92.51–525.8 | 94.62–109 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/3/invalid_true/AllIssues | 168.4 | 138.3 | 1.218× | 151.5–276.4 | 135.2–168.8 | 72 / 72 | 3 / 3 |
| MapValueCopies/boundary/3/invalid_true/Check | 24.15 | 24.33 | 0.993× | 23.7–27.96 | 23.34–28.2 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_true/Validate | 104.4 | 100.2 | 1.042× | 102.3–106 | 98.21–121.7 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/3/invalid_true/AllIssues | 149.5 | 142.2 | 1.051× | 147.1–174.4 | 139.5–827 | 72 / 72 | 3 / 3 |
| MapValueCopies/large/3/invalid_true/Check | 24.52 | 23.86 | 1.028× | 23.31–31.03 | 22.88–34.89 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_true/Validate | 122.1 | 116.3 | 1.050× | 118.1–175.6 | 111.1–209.3 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/3/invalid_true/AllIssues | 183.8 | 172.5 | 1.066× | 176.6–383.1 | 171.7–269.5 | 72 / 72 | 3 / 3 |
| MapValueCopies/large_key_rule/3/invalid_true/Check | 80.94 | 83.29 | 0.972× | 77.96–821.2 | 80.02–93.26 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_true/Validate | 113.9 | 108.3 | 1.052× | 104.6–167.9 | 105.6–118.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_true/AllIssues | 261.4 | 264 | 0.990× | 250.6–330.1 | 246.8–479.9 | 120 / 120 | 6 / 6 |
| MapValueCopies/small/8/invalid_false/Check | 47.81 | 46.55 | 1.027× | 46.12–118.5 | 45.97–54.54 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/Validate | 226.7 | 164.7 | 1.376× | 159.6–577.6 | 162.5–184.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/AllIssues | 170 | 164.7 | 1.032× | 164–460.3 | 162.3–222.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Check | 54.46 | 45.69 | 1.192× | 46.34–101.2 | 44.68–54.94 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Validate | 184.9 | 163.2 | 1.133× | 162.7–777.1 | 159.3–186.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/AllIssues | 180.4 | 165.8 | 1.088× | 169.6–411.5 | 165–187.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Check | 46.35 | 44.6 | 1.039× | 46.02–62.15 | 43.67–53.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Validate | 169.5 | 161.9 | 1.047× | 164.6–280.8 | 160.9–208.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/AllIssues | 169 | 164.2 | 1.029× | 164.6–232.6 | 163.5–201.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Check | 79.11 | 72.95 | 1.084× | 72.4–115.8 | 69.44–87.81 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Validate | 220.6 | 200.8 | 1.099× | 203.7–361.8 | 197–231.1 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_false/AllIssues | 503.2 | 442.8 | 1.136× | 440.6–2001 | 431.2–500.6 | 128 / 128 | 8 / 8 |
| MapValueCopies/small/8/invalid_true/Check | 14.61 | 13.57 | 1.077× | 13.94–191.5 | 13.11–14.07 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_true/Validate | 238.3 | 212.5 | 1.121× | 217.8–531.8 | 207.7–244.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/8/invalid_true/AllIssues | 518.2 | 444.1 | 1.167× | 446.5–1134 | 437.4–502.8 | 192 / 192 | 8 / 8 |
| MapValueCopies/boundary/8/invalid_true/Check | 15.41 | 13.61 | 1.132× | 13.4–34.85 | 13.21–15.23 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_true/Validate | 233.1 | 214.4 | 1.087× | 210.6–387.8 | 206–227.3 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/8/invalid_true/AllIssues | 481 | 435.9 | 1.103× | 445.4–669.1 | 435–470.5 | 192 / 192 | 8 / 8 |
| MapValueCopies/large/8/invalid_true/Check | 13.95 | 13.6 | 1.026× | 13.67–29.98 | 13.14–13.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_true/Validate | 235.3 | 212.1 | 1.109× | 227.2–398.6 | 203.4–249.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/8/invalid_true/AllIssues | 487.4 | 447 | 1.090× | 469.8–712.8 | 438.5–494.2 | 192 / 192 | 8 / 8 |
| MapValueCopies/large_key_rule/8/invalid_true/Check | 76.33 | 73.34 | 1.041× | 74.11–94.35 | 71.56–77.55 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_true/Validate | 215.3 | 200.1 | 1.076× | 210–251.2 | 197.2–233.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_true/AllIssues | 705.3 | 678.7 | 1.039× | 664.8–1547 | 642.5–753.4 | 320 / 320 | 16 / 16 |
| MapValueCopies/small/9/invalid_false/Check | 87.4 | 82.8 | 1.056× | 85.45–112.1 | 79.54–90.82 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_false/Validate | 411 | 372 | 1.105× | 396.8–437.6 | 362.2–414.7 | 144 / 144 | 1 / 1 |
| MapValueCopies/small/9/invalid_false/AllIssues | 398.2 | 379 | 1.051× | 386.5–1811 | 361.8–386.2 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/Check | 89.21 | 86.31 | 1.034× | 83.15–481.3 | 82.4–86.82 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_false/Validate | 385 | 384.4 | 1.002× | 371.2–584.2 | 342.9–416.9 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/AllIssues | 392.4 | 380 | 1.033× | 375.9–476.6 | 344.6–390.9 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/Check | 88.35 | 82.8 | 1.067× | 82.79–104.9 | 80.16–85.59 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_false/Validate | 401.8 | 371.9 | 1.080× | 378.7–471.2 | 365.7–377.5 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/AllIssues | 391.7 | 366.8 | 1.068× | 368.4–970.1 | 357.4–372.2 | 144 / 144 | 1 / 1 |
| MapValueCopies/large_key_rule/9/invalid_false/Check | 82.19 | 80.06 | 1.027× | 76.56–333 | 77.94–82.35 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_false/Validate | 355.7 | 329.7 | 1.079× | 331.1–707.7 | 315.7–356.1 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_false/AllIssues | 636.4 | 602.1 | 1.057× | 615.8–2866 | 584.7–607.4 | 288 / 288 | 10 / 10 |
| MapValueCopies/small/9/invalid_true/Check | 24.67 | 23.53 | 1.048× | 23.38–77.26 | 22.55–28.5 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_true/Validate | 406.1 | 361.8 | 1.122× | 362.6–897.8 | 343.2–578.5 | 200 / 200 | 3 / 3 |
| MapValueCopies/small/9/invalid_true/AllIssues | 651.8 | 619.6 | 1.052× | 627.1–1352 | 591.4–967.9 | 360 / 360 | 10 / 10 |
| MapValueCopies/boundary/9/invalid_true/Check | 23.72 | 22.97 | 1.033× | 22.45–41.67 | 22.54–24.71 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_true/Validate | 383.5 | 356.7 | 1.075× | 360.7–654.9 | 349.7–415.8 | 200 / 200 | 3 / 3 |
| MapValueCopies/boundary/9/invalid_true/AllIssues | 650.8 | 619.7 | 1.050× | 628.9–1108 | 606.3–626.7 | 360 / 360 | 10 / 10 |
| MapValueCopies/large/9/invalid_true/Check | 25.13 | 23.33 | 1.077× | 23.5–31.4 | 22.44–23.45 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_true/Validate | 360.7 | 335.7 | 1.074× | 345.9–512.8 | 319.9–398.1 | 200 / 200 | 3 / 3 |
| MapValueCopies/large/9/invalid_true/AllIssues | 632.2 | 612.6 | 1.032× | 623.8–7237 | 585.5–710.9 | 360 / 360 | 10 / 10 |
| MapValueCopies/large_key_rule/9/invalid_true/Check | 84.01 | 79.45 | 1.057× | 78.77–156.1 | 76.64–110.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_true/Validate | 350.6 | 332 | 1.056× | 337.8–759 | 315.8–523.5 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_true/AllIssues | 894.6 | 880.6 | 1.016× | 869.7–997 | 823.3–1064 | 504 / 504 | 19 / 19 |
| MapValueCopies/small/64/invalid_false/Check | 487.5 | 469.5 | 1.038× | 461–518.6 | 445.1–578 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_false/Validate | 3384 | 3319 | 1.020× | 3280–4046 | 3142–4877 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/small/64/invalid_false/AllIssues | 3382 | 3371 | 1.003× | 3324–4115 | 3118–4426 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/Check | 526.5 | 471 | 1.118× | 468–593.6 | 436–567.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_false/Validate | 3443 | 3292 | 1.046× | 3242–3514 | 3201–4657 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/AllIssues | 3424 | 3276 | 1.045× | 3375–3463 | 3256–4203 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/Check | 470.1 | 475.7 | 0.988× | 450.8–571.2 | 445.6–526 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_false/Validate | 3474 | 3399 | 1.022× | 3301–4088 | 3298–3732 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/AllIssues | 4046 | 3310 | 1.222× | 3323–4204 | 3297–3793 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large_key_rule/64/invalid_false/Check | 102.6 | 90.61 | 1.132× | 92.38–111.5 | 88.83–98.69 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_false/Validate | 3252 | 2818 | 1.154× | 2913–3408 | 2683–3209 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_false/AllIssues | 5282 | 4933 | 1.071× | 5127–7373 | 4922–5218 | 2176 / 2176 | 65 / 65 |
| MapValueCopies/small/64/invalid_true/Check | 26.59 | 23.38 | 1.137× | 23.07–62.84 | 22.29–24.08 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_true/Validate | 3035 | 2819 | 1.077× | 2774–12879 | 2792–2913 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/small/64/invalid_true/AllIssues | 5114 | 5008 | 1.021× | 4969–56987 | 4911–5255 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/boundary/64/invalid_true/Check | 23.31 | 23.3 | 1.000× | 22.26–117.9 | 22.75–24.05 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_true/Validate | 2939 | 2821 | 1.042× | 2879–7844 | 2761–2904 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/boundary/64/invalid_true/AllIssues | 5825 | 5000 | 1.165× | 4979–6168 | 4854–5363 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large/64/invalid_true/Check | 25.57 | 24.04 | 1.064× | 22.92–41.25 | 22.92–32.47 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_true/Validate | 3126 | 2963 | 1.055× | 2831–3706 | 2865–5004 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/large/64/invalid_true/AllIssues | 5944 | 5175 | 1.149× | 5128–6257 | 5142–5916 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large_key_rule/64/invalid_true/Check | 96.64 | 94.01 | 1.028× | 91.64–119.5 | 90.85–101.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_true/Validate | 2878 | 2873 | 1.002× | 2830–5499 | 2743–3024 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_true/AllIssues | 7190 | 6887 | 1.044× | 6888–9255 | 6702–9417 | 3712 / 3712 | 129 / 129 |

[Samples](bench-map-key-count-copies-2026-10-12.txt), [medians](bench-map-key-count-copies-2026-10-12.json), [environment](bench-map-key-count-copies-2026-10-12.environment.json).

## Sizes

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapSizes/0/valid/Check | 4.118 | 4.097 | 1.005× | 3.96–98.09 | 3.884–4.257 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/AllIssues | 3.47 | 3.441 | 1.008× | 3.42–31.82 | 3.378–3.61 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/Check | 5 | 4.152 | 1.204× | 4.132–6.666 | 3.867–4.254 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/AllIssues | 3.679 | 3.458 | 1.064× | 3.395–12.57 | 3.361–3.557 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/Check | 32.13 | 28.62 | 1.123× | 27.83–75.93 | 28.05–30.55 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/AllIssues | 33.55 | 28.58 | 1.174× | 27.79–81.75 | 27.37–30.96 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/Check | 27.42 | 26.51 | 1.034× | 24.91–39.82 | 25.02–26.66 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/AllIssues | 59.21 | 59.3 | 0.998× | 54.51–86.96 | 55.15–59.77 | 16 / 16 | 1 / 1 |
| MapSizes/2/valid/Check | 35.89 | 35.32 | 1.016× | 33.48–82.98 | 33.15–35.99 | 0 / 0 | 0 / 0 |
| MapSizes/2/valid/AllIssues | 40.49 | 42.35 | 0.956× | 38.77–66.46 | 39.81–43.49 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/Check | 24.32 | 24.76 | 0.982× | 23.99–29.17 | 23.94–26.56 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/AllIssues | 100.6 | 95.78 | 1.050× | 91.67–140.1 | 90.68–100.7 | 32 / 32 | 2 / 2 |
| MapSizes/3/valid/Check | 39.17 | 39.48 | 0.992× | 37.53–44.25 | 37.56–41.79 | 0 / 0 | 0 / 0 |
| MapSizes/3/valid/AllIssues | 51.12 | 51.1 | 1.000× | 49.4–51.51 | 48.8–54.18 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/Check | 23.93 | 23.51 | 1.018× | 23.14–29.26 | 23.06–25.22 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/AllIssues | 133.6 | 133.2 | 1.003× | 127.7–164.7 | 128.8–143 | 48 / 48 | 3 / 3 |
| MapSizes/8/valid/Check | 49.95 | 49.29 | 1.013× | 46.67–55.68 | 47.51–74.92 | 0 / 0 | 0 / 0 |
| MapSizes/8/valid/AllIssues | 167.9 | 170.4 | 0.985× | 163.4–179.9 | 167–199.3 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/Check | 13.81 | 13.73 | 1.006× | 13.47–14.09 | 13.37–42.81 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/AllIssues | 440.5 | 444 | 0.992× | 436.5–562.2 | 417.1–969.3 | 128 / 128 | 8 / 8 |
| MapSizes/9/valid/Check | 90.18 | 96.14 | 0.938× | 86.97–91.51 | 85.07–164.7 | 0 / 0 | 0 / 0 |
| MapSizes/9/valid/AllIssues | 385.5 | 399.2 | 0.966× | 374.1–469.8 | 372.5–519.9 | 144 / 144 | 1 / 1 |
| MapSizes/9/invalid/Check | 24.2 | 25.78 | 0.939× | 23.46–25.61 | 23.38–33.97 | 0 / 0 | 0 / 0 |
| MapSizes/9/invalid/AllIssues | 654.2 | 686.6 | 0.953× | 581.2–1165 | 579.7–853.7 | 288 / 288 | 10 / 10 |
| MapSizes/64/valid/Check | 526.7 | 511.4 | 1.030× | 506.9–621.8 | 494.1–1100 | 0 / 0 | 0 / 0 |
| MapSizes/64/valid/AllIssues | 3535 | 3415 | 1.035× | 3381–3752 | 3335–13224 | 1152 / 1152 | 1 / 1 |
| MapSizes/64/invalid/Check | 24.01 | 23.94 | 1.003× | 23.73–26.37 | 23.65–31.62 | 0 / 0 | 0 / 0 |
| MapSizes/64/invalid/AllIssues | 4966 | 5025 | 0.988× | 4767–7507 | 4996–5295 | 2176 / 2176 | 65 / 65 |
| MapSizes/1024/valid/Check | 8197 | 8112 | 1.010× | 7876–12155 | 8001–8693 | 0 / 0 | 0 / 0 |
| MapSizes/1024/valid/AllIssues | 91754 | 91761 | 1.000× | 87085–118207 | 87853–96295 | 18432 / 18432 | 1 / 1 |
| MapSizes/1024/invalid/Check | 24.15 | 24.45 | 0.988× | 23.77–29.56 | 23.9–25.51 | 0 / 0 | 0 / 0 |
| MapSizes/1024/invalid/AllIssues | 117216 | 119242 | 0.983× | 114080–123225 | 112631–195864 | 34816 / 34816 | 1025 / 1025 |

[Samples](bench-map-key-count-sizes-2026-10-12.txt), [medians](bench-map-key-count-sizes-2026-10-12.json), [environment](bench-map-key-count-sizes-2026-10-12.environment.json).

## Empty-Repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 6.64 | 7.32 | 0.907× | 6.56–7.71 | 6.919–7.366 | 0 / 0 | 0 / 0 |

[Samples](bench-map-key-count-empty-repeat-2026-10-12.txt), [medians](bench-map-key-count-empty-repeat-2026-10-12.json), [environment](bench-map-key-count-empty-repeat-2026-10-12.environment.json).

## Check-Repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/boundary/2/invalid_true/Check | 26.85 | 25.41 | 1.057× | 24.11–28.23 | 23.97–27.29 | 0 / 0 | 0 / 0 |

[Samples](bench-map-key-count-check-repeat-2026-10-12.txt), [medians](bench-map-key-count-check-repeat-2026-10-12.json), [environment](bench-map-key-count-check-repeat-2026-10-12.environment.json).
