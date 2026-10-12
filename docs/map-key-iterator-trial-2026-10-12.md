# Rejected map key iterator

Baseline `ed1a0d5` and candidate `f48c89a` use the same cases and benchmarks. This trial replaces the rejected entry iterator with a key iterator. Generated diagnostics load map values after key checks. Large values keep their prior timing cost.

Invalid complete Keys improves from 152.6 to 143.7 ns, or 1.062×, with separate sample ranges. Invalid complete nested diagnostics moves from 159.5 to 154.8 ns, or 1.030×, with overlapping ranges. Valid complete nested diagnostics moves from 88.89 to 94.29 ns, or 6.07% slower. Its ranges do not overlap. Three valid three-entry copy controls also have slower medians with separate ranges, by 3.20% to 4.44%. This trial is rejected because of these control costs.

The two-entry valid 4 KB value control has overlapping before/after ranges for both Validate and AllIssues. This removes the large regression in the entry-iterator trial. The remaining nested control motivates a shared sorting function with a caller-provided key buffer. That trial will keep a direct generated loop.

All four modules pass generation, tests, race checks, and vet. Corrected importer and generated source checks pass. Root key fuzzing executes 301,097 inputs. Native mode fuzzing executes 317,964, map fuzzing 380,089, and time fuzzing 323,222. The [check log](map-key-iterator-checks-2026-10-12.txt) retains an initial importer path error and three empty fuzz selectors. The corrected commands follow them and complete before timing.

All 1,685 case records match PR #7 exactly. Coverage is 691 of 708 runtime statements, or 97.60%. All 30 new statements are covered. The 22 acceptance differences and four issue-list differences remain unchanged. Both binary unit checks pass.

Timing uses five alternating serial samples per binary with GOMAXPROCS=1. Struct cases use 500ms; copy controls use 100ms. There are 144 pairs, 288 medians, and 1,440 samples. Source hashes match both environments. The workstation is not CPU pinned. Ranges are sample ranges. Correctness and fuzz runs finish before timing. The before binary uses baseline generation for the shared fixture as recorded in the [overlay evidence](small-map-values-overlay-evidence-2026-10-12.json).

The current full matrix still describes the accepted PR #7 code. A replacement trial is in progress.

## Complete structs

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| TestInterfaceErrValidation/invalid/Check/Velo | 5.026 | 4.909 | 1.024× | 4.929–5.085 | 4.883–5.16 | 0 / 0 | 0 / 0 |
| TestInterfaceErrValidation/invalid/AllIssues/Velo | 137.5 | 133.9 | 1.027× | 129.4–139.3 | 131.2–137.3 | 96 / 96 | 6 / 6 |
| TestInterfaceErrValidation/valid/Check/Velo | 4.478 | 4.458 | 1.004× | 4.434–4.508 | 4.429–4.67 | 0 / 0 | 0 / 0 |
| TestInterfaceErrValidation/valid/AllIssues/Velo | 5.26 | 5.223 | 1.007× | 5.192–5.6 | 5.174–5.346 | 0 / 0 | 0 / 0 |
| TestKeys/invalid/Check/Velo | 21.72 | 21.53 | 1.009× | 21.62–22.2 | 21.46–21.99 | 0 / 0 | 0 / 0 |
| TestKeys/invalid/AllIssues/Velo | 152.6 | 143.7 | 1.062× | 151.4–156.7 | 143.7–147.3 | 26 / 26 | 1 / 1 |
| TestKeys/valid/Check/Velo | 81.36 | 80.52 | 1.010× | 80.9–82.98 | 79.61–88.8 | 0 / 0 | 0 / 0 |
| TestKeys/valid/AllIssues/Velo | 98.18 | 95.83 | 1.025× | 96.05–100.2 | 94.53–99.56 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/invalid/Check/Velo | 29.61 | 29.66 | 0.998× | 28.99–29.65 | 29.31–31.51 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 121.9 | 117.5 | 1.037× | 119.5–126.8 | 117–124.9 | 16 / 16 | 1 / 1 |
| TestMapNestedEmptyStructs/valid/Check/Velo | 57.76 | 58.37 | 0.990× | 55.7–59.15 | 57.19–60.59 | 0 / 0 | 0 / 0 |
| TestMapNestedEmptyStructs/valid/AllIssues/Velo | 77.77 | 75.21 | 1.034× | 77.29–79.26 | 74.03–78.62 | 0 / 0 | 0 / 0 |
| TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 35.65 | 35.91 | 0.993× | 34.53–36.33 | 34.59–36.03 | 0 / 0 | 0 / 0 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 103 | 98.53 | 1.045× | 100.9–104.4 | 97.54–100.7 | 16 / 16 | 1 / 1 |
| TestThreeLevelNestedStructs/invalid/Check/Velo | 52.49 | 52.74 | 0.995× | 51.64–59.08 | 52.51–53.43 | 0 / 0 | 0 / 0 |
| TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 159.5 | 154.8 | 1.030× | 152.8–162.1 | 153.4–163.2 | 32 / 32 | 1 / 1 |
| TestThreeLevelNestedStructs/valid/Check/Velo | 64.77 | 65.68 | 0.986× | 61.81–68.79 | 64.36–67.14 | 0 / 0 | 0 / 0 |
| TestThreeLevelNestedStructs/valid/AllIssues/Velo | 88.89 | 94.29 | 0.943× | 88.12–91.61 | 93.63–95.49 | 0 / 0 | 0 / 0 |

[Raw samples](bench-map-key-iterator-structs-2026-10-12.txt), [medians](bench-map-key-iterator-structs-2026-10-12.json), [environment](bench-map-key-iterator-structs-2026-10-12.environment.json).

## Value controls

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| small/0/invalid_false/Check | 3.924 | 3.982 | 0.985× | 3.816–6.546 | 3.891–4.239 | 0 / 0 | 0 / 0 |
| small/0/invalid_false/Validate | 6.268 | 2.445 | 2.564× | 6.256–6.394 | 2.29–2.465 | 0 / 0 | 0 / 0 |
| small/0/invalid_false/AllIssues | 6.523 | 3.121 | 2.090× | 6.509–6.557 | 3.073–5.76 | 0 / 0 | 0 / 0 |
| large/0/invalid_false/Check | 4.071 | 4.002 | 1.017× | 3.919–4.091 | 3.868–4.08 | 0 / 0 | 0 / 0 |
| large/0/invalid_false/Validate | 6.178 | 2.294 | 2.693× | 6.097–6.227 | 2.267–2.34 | 0 / 0 | 0 / 0 |
| large/0/invalid_false/AllIssues | 6.529 | 3.155 | 2.069× | 6.447–6.617 | 3.097–3.182 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_false/Check | 4.005 | 3.942 | 1.016× | 3.888–4.112 | 3.859–4.04 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_false/Validate | 6.163 | 2.282 | 2.701× | 6.104–6.416 | 2.258–2.297 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_false/AllIssues | 6.509 | 3.144 | 2.070× | 6.354–6.699 | 3.12–3.19 | 0 / 0 | 0 / 0 |
| small/0/invalid_true/Check | 4.013 | 4.023 | 0.998× | 3.844–4.128 | 3.993–4.066 | 0 / 0 | 0 / 0 |
| small/0/invalid_true/Validate | 6.24 | 2.37 | 2.633× | 6.107–6.489 | 2.266–2.504 | 0 / 0 | 0 / 0 |
| small/0/invalid_true/AllIssues | 6.544 | 3.151 | 2.077× | 6.413–6.684 | 3.093–3.165 | 0 / 0 | 0 / 0 |
| large/0/invalid_true/Check | 4.214 | 4.064 | 1.037× | 3.877–4.616 | 3.994–4.112 | 0 / 0 | 0 / 0 |
| large/0/invalid_true/Validate | 6.205 | 2.29 | 2.710× | 6.087–6.358 | 2.275–2.304 | 0 / 0 | 0 / 0 |
| large/0/invalid_true/AllIssues | 6.464 | 3.164 | 2.043× | 6.397–6.552 | 3.119–3.228 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_true/Check | 3.991 | 4.099 | 0.974× | 3.789–4.122 | 3.879–4.209 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_true/Validate | 6.09 | 2.303 | 2.644× | 6.082–6.172 | 2.296–2.339 | 0 / 0 | 0 / 0 |
| large_key_rule/0/invalid_true/AllIssues | 6.418 | 3.168 | 2.026× | 6.358–6.494 | 3.135–3.195 | 0 / 0 | 0 / 0 |
| small/1/invalid_false/Check | 27.54 | 27.74 | 0.993× | 27.12–28.46 | 27.28–28.66 | 0 / 0 | 0 / 0 |
| small/1/invalid_false/Validate | 35.08 | 35.06 | 1.001× | 34.54–36.32 | 34.56–35.13 | 0 / 0 | 0 / 0 |
| small/1/invalid_false/AllIssues | 35.91 | 35.66 | 1.007× | 34.97–36.56 | 35.28–36.44 | 0 / 0 | 0 / 0 |
| large/1/invalid_false/Check | 27.9 | 27.62 | 1.010× | 27.69–28.28 | 27.56–28.29 | 0 / 0 | 0 / 0 |
| large/1/invalid_false/Validate | 38.91 | 38.02 | 1.023× | 38.42–39.32 | 37.84–38.19 | 0 / 0 | 0 / 0 |
| large/1/invalid_false/AllIssues | 40.43 | 39.91 | 1.013× | 38.8–40.84 | 39.55–40.07 | 0 / 0 | 0 / 0 |
| large_key_rule/1/invalid_false/Check | 77.97 | 78.39 | 0.995× | 75.68–85.8 | 78.06–88.53 | 0 / 0 | 0 / 0 |
| large_key_rule/1/invalid_false/Validate | 82.6 | 76.32 | 1.082× | 81.36–82.87 | 73.09–80.3 | 48 / 48 | 2 / 2 |
| large_key_rule/1/invalid_false/AllIssues | 75.71 | 72.09 | 1.050× | 74.65–77.42 | 69.81–72.56 | 16 / 16 | 1 / 1 |
| small/1/invalid_true/Check | 25.78 | 24.65 | 1.046× | 24.43–26.56 | 24.26–25.66 | 0 / 0 | 0 / 0 |
| small/1/invalid_true/Validate | 89.62 | 83.06 | 1.079× | 85.25–91.87 | 81.41–85.73 | 56 / 56 | 2 / 2 |
| small/1/invalid_true/AllIssues | 70.79 | 67.58 | 1.047× | 68.94–71.83 | 67.06–70.77 | 24 / 24 | 1 / 1 |
| large/1/invalid_true/Check | 24.02 | 24.31 | 0.988× | 23.67–24.64 | 23.18–24.58 | 0 / 0 | 0 / 0 |
| large/1/invalid_true/Validate | 91.92 | 86.22 | 1.066× | 90.39–94.12 | 82.76–90.72 | 56 / 56 | 2 / 2 |
| large/1/invalid_true/AllIssues | 75.11 | 75.22 | 0.999× | 72.99–75.68 | 71.82–75.58 | 24 / 24 | 1 / 1 |
| large_key_rule/1/invalid_true/Check | 85.77 | 86.08 | 0.996× | 78.69–87.2 | 79.9–89.66 | 0 / 0 | 0 / 0 |
| large_key_rule/1/invalid_true/Validate | 82.9 | 76.59 | 1.082× | 80.51–83.73 | 74.59–79.22 | 48 / 48 | 2 / 2 |
| large_key_rule/1/invalid_true/AllIssues | 101.8 | 103.1 | 0.987× | 99.09–103.3 | 99.41–106.5 | 40 / 40 | 2 / 2 |
| small/2/invalid_false/Check | 33.36 | 33.01 | 1.011× | 32.38–33.99 | 32.16–33.46 | 0 / 0 | 0 / 0 |
| small/2/invalid_false/Validate | 49.39 | 50.28 | 0.982× | 49.03–50.67 | 48.72–51.04 | 0 / 0 | 0 / 0 |
| small/2/invalid_false/AllIssues | 49.4 | 49.94 | 0.989× | 48.72–50.93 | 48.86–50.3 | 0 / 0 | 0 / 0 |
| large/2/invalid_false/Check | 33.06 | 32.96 | 1.003× | 32.48–33.62 | 32.53–33.13 | 0 / 0 | 0 / 0 |
| large/2/invalid_false/Validate | 52.65 | 53.1 | 0.992× | 51.99–53.79 | 52.56–53.36 | 0 / 0 | 0 / 0 |
| large/2/invalid_false/AllIssues | 55.46 | 55.59 | 0.998× | 55–57.01 | 54.47–56.2 | 0 / 0 | 0 / 0 |
| large_key_rule/2/invalid_false/Check | 77.1 | 78.75 | 0.979× | 76.55–84.38 | 77.58–86 | 0 / 0 | 0 / 0 |
| large_key_rule/2/invalid_false/Validate | 94.64 | 91.25 | 1.037× | 86.83–95.52 | 90.52–93.21 | 48 / 48 | 2 / 2 |
| large_key_rule/2/invalid_false/AllIssues | 118.2 | 114.2 | 1.035× | 116.8–122 | 111.8–114.8 | 32 / 32 | 2 / 2 |
| small/2/invalid_true/Check | 23.83 | 23.86 | 0.999× | 23.75–24.75 | 23.65–23.96 | 0 / 0 | 0 / 0 |
| small/2/invalid_true/Validate | 97.71 | 97.49 | 1.002× | 95.85–99.98 | 95.51–98.86 | 56 / 56 | 2 / 2 |
| small/2/invalid_true/AllIssues | 113.4 | 112.3 | 1.010× | 112.5–115.6 | 109.9–115.4 | 48 / 48 | 2 / 2 |
| large/2/invalid_true/Check | 23.86 | 24.19 | 0.986× | 23.44–24.98 | 23.66–24.78 | 0 / 0 | 0 / 0 |
| large/2/invalid_true/Validate | 101.5 | 101.4 | 1.001× | 100.2–115.3 | 95.98–103.8 | 56 / 56 | 2 / 2 |
| large/2/invalid_true/AllIssues | 121.5 | 121.6 | 0.999× | 120–125.6 | 114.4–124.1 | 48 / 48 | 2 / 2 |
| large_key_rule/2/invalid_true/Check | 78.33 | 79.08 | 0.991× | 77.03–82.23 | 77.43–79.66 | 0 / 0 | 0 / 0 |
| large_key_rule/2/invalid_true/Validate | 92.47 | 93.32 | 0.991× | 90.11–94.42 | 89.92–96.92 | 48 / 48 | 2 / 2 |
| large_key_rule/2/invalid_true/AllIssues | 178.4 | 176.6 | 1.010× | 172.4–183.4 | 169.9–180.2 | 80 / 80 | 4 / 4 |
| small/3/invalid_false/Check | 37.05 | 37.45 | 0.989× | 36.93–38.42 | 36.89–37.66 | 0 / 0 | 0 / 0 |
| small/3/invalid_false/Validate | 66.57 | 68.7 | 0.969× | 65.69–67.76 | 67.96–70.28 | 0 / 0 | 0 / 0 |
| small/3/invalid_false/AllIssues | 66.82 | 69.79 | 0.957× | 65.72–68.11 | 68.12–70.38 | 0 / 0 | 0 / 0 |
| large/3/invalid_false/Check | 37.45 | 37.21 | 1.006× | 36.52–38.94 | 36.97–37.86 | 0 / 0 | 0 / 0 |
| large/3/invalid_false/Validate | 71.32 | 72.59 | 0.983× | 69.89–72 | 71.69–73.21 | 0 / 0 | 0 / 0 |
| large/3/invalid_false/AllIssues | 72.51 | 75.61 | 0.959× | 71.19–73.41 | 74.61–76.28 | 0 / 0 | 0 / 0 |
| large_key_rule/3/invalid_false/Check | 76.71 | 77.85 | 0.985× | 76.19–78.86 | 77.59–84.61 | 0 / 0 | 0 / 0 |
| large_key_rule/3/invalid_false/Validate | 108.1 | 113.6 | 0.952× | 105.1–109.9 | 108.5–117.2 | 48 / 48 | 2 / 2 |
| large_key_rule/3/invalid_false/AllIssues | 172.8 | 177.9 | 0.971× | 168.4–181.4 | 176.8–180.3 | 48 / 48 | 3 / 3 |
| small/3/invalid_true/Check | 23.18 | 23.46 | 0.988× | 23.07–25.03 | 22.76–23.54 | 0 / 0 | 0 / 0 |
| small/3/invalid_true/Validate | 111.8 | 117.6 | 0.951× | 109.7–121.2 | 109.9–120.9 | 56 / 56 | 2 / 2 |
| small/3/invalid_true/AllIssues | 162.3 | 170.1 | 0.954× | 161.7–170.5 | 160.9–173 | 72 / 72 | 3 / 3 |
| large/3/invalid_true/Check | 23.37 | 23.57 | 0.992× | 22.83–24.22 | 23.24–24.21 | 0 / 0 | 0 / 0 |
| large/3/invalid_true/Validate | 115 | 118.8 | 0.968× | 113.1–124.6 | 117.3–126.1 | 56 / 56 | 2 / 2 |
| large/3/invalid_true/AllIssues | 179 | 179.3 | 0.998× | 171.6–183.7 | 175.4–188.2 | 72 / 72 | 3 / 3 |
| large_key_rule/3/invalid_true/Check | 77.63 | 79.57 | 0.976× | 77.12–81.5 | 78.08–80.07 | 0 / 0 | 0 / 0 |
| large_key_rule/3/invalid_true/Validate | 109.3 | 109.7 | 0.996× | 104.6–112.5 | 108.1–118.9 | 48 / 48 | 2 / 2 |
| large_key_rule/3/invalid_true/AllIssues | 261 | 258.5 | 1.010× | 244–267.8 | 250.7–260.4 | 120 / 120 | 6 / 6 |
| small/8/invalid_false/Check | 46.43 | 46.08 | 1.008× | 46.07–47.53 | 45.61–46.38 | 0 / 0 | 0 / 0 |
| small/8/invalid_false/Validate | 158.7 | 161.2 | 0.984× | 156.1–161 | 158.5–165.7 | 0 / 0 | 0 / 0 |
| small/8/invalid_false/AllIssues | 156.5 | 162.9 | 0.961× | 154.6–160.3 | 159.6–167.3 | 0 / 0 | 0 / 0 |
| large/8/invalid_false/Check | 44.54 | 44.58 | 0.999× | 44.02–45.86 | 43.57–45.21 | 0 / 0 | 0 / 0 |
| large/8/invalid_false/Validate | 163.4 | 168.2 | 0.971× | 162.4–167.7 | 165.7–172.6 | 0 / 0 | 0 / 0 |
| large/8/invalid_false/AllIssues | 164.4 | 168.1 | 0.978× | 162.8–166.6 | 166.5–173.5 | 0 / 0 | 0 / 0 |
| large_key_rule/8/invalid_false/Check | 72.39 | 72.79 | 0.995× | 71.91–76.53 | 72.71–75.7 | 0 / 0 | 0 / 0 |
| large_key_rule/8/invalid_false/Validate | 203.3 | 210 | 0.968× | 200.5–210.8 | 202.1–217.1 | 48 / 48 | 2 / 2 |
| large_key_rule/8/invalid_false/AllIssues | 448.7 | 455.5 | 0.985× | 434.6–495.9 | 440.9–465.9 | 128 / 128 | 8 / 8 |
| small/8/invalid_true/Check | 13.72 | 13.59 | 1.010× | 13.52–13.8 | 13.51–13.73 | 0 / 0 | 0 / 0 |
| small/8/invalid_true/Validate | 207.3 | 212.4 | 0.976× | 201.8–214.9 | 209.6–217.4 | 56 / 56 | 2 / 2 |
| small/8/invalid_true/AllIssues | 441.2 | 444.3 | 0.993× | 426.4–449.5 | 435.1–445.4 | 192 / 192 | 8 / 8 |
| large/8/invalid_true/Check | 13.26 | 13.4 | 0.990× | 13.13–13.46 | 13.27–13.52 | 0 / 0 | 0 / 0 |
| large/8/invalid_true/Validate | 216.3 | 221 | 0.979× | 206–220 | 216.7–223 | 56 / 56 | 2 / 2 |
| large/8/invalid_true/AllIssues | 448.3 | 463.7 | 0.967× | 446.4–454.3 | 448.2–470.5 | 192 / 192 | 8 / 8 |
| large_key_rule/8/invalid_true/Check | 73.6 | 73.28 | 1.004× | 71.77–74.15 | 72.05–75.93 | 0 / 0 | 0 / 0 |
| large_key_rule/8/invalid_true/Validate | 203.8 | 205.5 | 0.992× | 202.2–206.1 | 197.4–211.6 | 48 / 48 | 2 / 2 |
| large_key_rule/8/invalid_true/AllIssues | 658.2 | 673.6 | 0.977× | 642.7–688 | 647–681.1 | 320 / 320 | 16 / 16 |
| small/9/invalid_false/Check | 84 | 84.24 | 0.997× | 81.83–85.13 | 82.98–85.84 | 0 / 0 | 0 / 0 |
| small/9/invalid_false/Validate | 371.6 | 368.4 | 1.009× | 352.3–376.1 | 365.5–373.4 | 144 / 144 | 1 / 1 |
| small/9/invalid_false/AllIssues | 365.2 | 377.9 | 0.966× | 358.9–377.1 | 359.9–384.5 | 144 / 144 | 1 / 1 |
| large/9/invalid_false/Check | 81.41 | 82.68 | 0.985× | 79.05–90.55 | 79.47–85.28 | 0 / 0 | 0 / 0 |
| large/9/invalid_false/Validate | 381.7 | 377.1 | 1.012× | 336.8–465 | 359.8–382.9 | 144 / 144 | 1 / 1 |
| large/9/invalid_false/AllIssues | 366.4 | 371.6 | 0.986× | 323.4–382.2 | 363.1–379.2 | 144 / 144 | 1 / 1 |
| large_key_rule/9/invalid_false/Check | 80.62 | 79.79 | 1.010× | 77.67–82.53 | 78.45–80.69 | 0 / 0 | 0 / 0 |
| large_key_rule/9/invalid_false/Validate | 325.6 | 332.2 | 0.980× | 310.6–335.9 | 317.2–333.6 | 192 / 192 | 3 / 3 |
| large_key_rule/9/invalid_false/AllIssues | 606.7 | 613.2 | 0.989× | 583.4–745.1 | 589.2–664.2 | 288 / 288 | 10 / 10 |
| small/9/invalid_true/Check | 22.87 | 22.85 | 1.001× | 22.7–23.21 | 22.5–23.84 | 0 / 0 | 0 / 0 |
| small/9/invalid_true/Validate | 356.8 | 348.9 | 1.023× | 342.7–363.2 | 345.6–356.3 | 200 / 200 | 3 / 3 |
| small/9/invalid_true/AllIssues | 601.3 | 605.1 | 0.994× | 596.2–618.2 | 596.4–610 | 360 / 360 | 10 / 10 |
| large/9/invalid_true/Check | 23.36 | 23.25 | 1.005× | 23.06–24.06 | 22.7–23.52 | 0 / 0 | 0 / 0 |
| large/9/invalid_true/Validate | 337.6 | 327.4 | 1.031× | 330.8–343.6 | 314.3–349.1 | 200 / 200 | 3 / 3 |
| large/9/invalid_true/AllIssues | 612.6 | 597.2 | 1.026× | 591.5–626.3 | 584.3–650.2 | 360 / 360 | 10 / 10 |
| large_key_rule/9/invalid_true/Check | 76.96 | 79.83 | 0.964× | 76.29–82.17 | 78.09–80.52 | 0 / 0 | 0 / 0 |
| large_key_rule/9/invalid_true/Validate | 324.3 | 331.3 | 0.979× | 284.7–326.9 | 319–355.8 | 192 / 192 | 3 / 3 |
| large_key_rule/9/invalid_true/AllIssues | 844.7 | 879.1 | 0.961× | 792.3–846.2 | 839.8–986.3 | 504 / 504 | 19 / 19 |
| small/64/invalid_false/Check | 483.8 | 472.1 | 1.025× | 461.2–498.4 | 452.8–482.4 | 0 / 0 | 0 / 0 |
| small/64/invalid_false/Validate | 3216 | 3307 | 0.972× | 3169–3288 | 3155–3567 | 1152 / 1152 | 1 / 1 |
| small/64/invalid_false/AllIssues | 3200 | 3277 | 0.977× | 3085–3274 | 3194–3359 | 1152 / 1152 | 1 / 1 |
| large/64/invalid_false/Check | 464.7 | 467 | 0.995× | 451.1–486.4 | 453.7–483.6 | 0 / 0 | 0 / 0 |
| large/64/invalid_false/Validate | 3357 | 3439 | 0.976× | 3331–3517 | 3342–3543 | 1152 / 1152 | 1 / 1 |
| large/64/invalid_false/AllIssues | 3337 | 3346 | 0.997× | 3279–3387 | 3312–3523 | 1152 / 1152 | 1 / 1 |
| large_key_rule/64/invalid_false/Check | 90.45 | 92.06 | 0.983× | 89.84–92.22 | 90.83–92.38 | 0 / 0 | 0 / 0 |
| large_key_rule/64/invalid_false/Validate | 2792 | 2825 | 0.988× | 2706–2879 | 2819–2881 | 1200 / 1200 | 3 / 3 |
| large_key_rule/64/invalid_false/AllIssues | 5028 | 5042 | 0.997× | 4910–5171 | 4996–5210 | 2176 / 2176 | 65 / 65 |
| small/64/invalid_true/Check | 22.92 | 23.52 | 0.974× | 22.43–24.28 | 22.68–26.27 | 0 / 0 | 0 / 0 |
| small/64/invalid_true/Validate | 2884 | 2808 | 1.027× | 2642–2907 | 2715–2925 | 1208 / 1208 | 3 / 3 |
| small/64/invalid_true/AllIssues | 4974 | 4989 | 0.997× | 4770–5149 | 4901–5074 | 2688 / 2688 | 65 / 65 |
| large/64/invalid_true/Check | 23.45 | 23.42 | 1.001× | 23.17–23.48 | 23.09–24.37 | 0 / 0 | 0 / 0 |
| large/64/invalid_true/Validate | 2819 | 2865 | 0.984× | 2681–2894 | 2773–2895 | 1208 / 1208 | 3 / 3 |
| large/64/invalid_true/AllIssues | 5040 | 5175 | 0.974× | 4973–5200 | 4940–5246 | 2688 / 2688 | 65 / 65 |
| large_key_rule/64/invalid_true/Check | 91.49 | 92.31 | 0.991× | 90.64–93.48 | 89.61–93.02 | 0 / 0 | 0 / 0 |
| large_key_rule/64/invalid_true/Validate | 2798 | 2836 | 0.987× | 2790–2927 | 2745–2937 | 1200 / 1200 | 3 / 3 |
| large_key_rule/64/invalid_true/AllIssues | 6799 | 6787 | 1.002× | 6679–6866 | 6591–6946 | 3712 / 3712 | 129 / 129 |

[Raw samples](bench-map-key-iterator-copies-2026-10-12.txt), [medians](bench-map-key-iterator-copies-2026-10-12.json), [environment](bench-map-key-iterator-copies-2026-10-12.environment.json).
