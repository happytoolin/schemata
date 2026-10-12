# Bounded map entry caching trial

Candidate `8e326bb` uses entry iteration for known small values. Each supported field takes a conservative number of eight-byte units. The generator counts all fields, including ignored fields. A struct is eligible only when every field layout is known and the total is at most four units. Arrays, nested value structs, time structs, unknown layouts, and larger structs keep baseline generation. Pointers, maps, slices, and interfaces have fixed small headers. Runtime validation adds no reflection, unsafe access, or dependencies.

The 500ms target run improves invalid complete Keys from 152.2 to 140.6 ns, or 1.083×, with separate ranges. Invalid complete nested diagnostics moves from 155.7 to 142.4 ns with overlapping ranges. A one-second repeat confirms the nested gain from 154.3 to 139.4 ns, or 1.107×, with separate ranges. All allocation and byte counts are unchanged.

The initial valid nested-empty Check control is 3.23% slower with separate ranges. Its repeat has overlapping ranges. All 641 Check method bodies match the baseline after removing generated numeric variable suffixes. The source comparison does not prove equal assembly or identify a timing cause. See the [source evidence](bounded-map-values-check-source-2026-10-12.json).

The 4 KB value controls retain baseline costs. The valid two-entry control moves from 52.77 to 52.91 ns for Validate and from 55.08 to 55.07 ns for AllIssues. Both ranges overlap. Small valid three-entry values remain 4.37% slower for Validate and 4.54% slower for AllIssues, with separate ranges. The string map size control has a 6.28% slower valid three-entry AllIssues result. This motivates retaining three small values and sorting their entries with three comparisons. The next trial will also measure a value at the 32-byte eligibility boundary.

Three individual Check controls and one unchanged container AllIssues control have slower medians with separate ranges. Their differences are 0.027 to 0.57 ns. The source bodies are unchanged. The cause is unproved. Every row remains below.

All four modules pass generation, normal tests, race checks, and vet. Source checks pass. Fuzz counts are 260,742 for modes, 340,354 for maps, 310,281 for times, and 133,971 for entry order. All 1,685 case records match PR #7. There are still 22 acceptance differences and four issue-list differences. Coverage is 694 of 711 runtime statements, or 97.61%. All 33 new statements are covered. See the [check output](bounded-map-values-checks-2026-10-12.txt).

The run records 282 pairs, 564 medians, and 2,820 samples. Five alternating serial samples per binary use GOMAXPROCS=1. Struct targets use 500ms, repeats use one second, and other controls use 100ms. Correctness and fuzz runs finish before timing. The workstation is not CPU pinned. Ranges are sample ranges. All five timing source hashes match the candidate. The before fixture uses baseline generation as recorded in the [build evidence](small-map-values-overlay-evidence-2026-10-12.json). The full published matrix remains at PR #7 until the next trial passes its controls.

## Structs

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 4.955 | 4.947 | 1.002× | 4.857–5.107 | 4.89–5.538 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 135.6 | 136.6 | 0.993× | 130.7–139 | 132.7–142.3 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.473 | 4.456 | 1.004× | 4.404–4.575 | 4.402–4.495 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.241 | 5.228 | 1.002× | 5.204–5.303 | 5.174–5.28 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 21.52 | 21.73 | 0.990× | 21.44–21.75 | 21.52–21.87 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 152.2 | 140.6 | 1.083× | 150.4–153.5 | 137.6–142.1 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 82.07 | 81.99 | 1.001× | 79.81–84.63 | 79.35–82.33 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 95.85 | 90.6 | 1.058× | 95.56–96.53 | 88.59–91.29 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.25 | 29.21 | 1.001× | 28.52–29.39 | 29.17–29.99 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 119.2 | 108.7 | 1.097× | 118.6–121 | 106–109.4 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 56.35 | 58.17 | 0.969× | 55.85–57.47 | 57.92–58.59 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 75.97 | 69.25 | 1.097× | 75.74–76.56 | 65.05–79.71 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 34.75 | 35.37 | 0.982× | 34.43–35.11 | 34.84–36.79 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 101 | 88.04 | 1.147× | 99.07–103.5 | 87.07–90.79 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.8 | 52.5 | 1.006× | 51.76–53.21 | 51.44–53.79 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 155.7 | 142.4 | 1.093× | 152.1–157.2 | 140.1–163.3 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 64.28 | 64.46 | 0.997× | 62.22–65.71 | 62.89–74.69 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 87.4 | 75.95 | 1.151× | 86–88.75 | 75.32–78.3 | 0 / 0 | 0 / 0 |

[Raw samples](bench-bounded-map-values-structs-2026-10-12.txt), [medians](bench-bounded-map-values-structs-2026-10-12.json), [environment](bench-bounded-map-values-structs-2026-10-12.environment.json).

## Copies

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/small/0/invalid_false/Check | 3.972 | 3.976 | 0.999× | 3.769–3.994 | 3.87–4.079 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/Validate | 6.337 | 2.462 | 2.574× | 6.278–6.461 | 2.437–2.489 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/AllIssues | 6.572 | 3.142 | 2.092× | 6.532–6.638 | 3.137–3.209 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Check | 3.937 | 3.963 | 0.993× | 3.861–3.97 | 3.757–4.082 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Validate | 6.159 | 6.22 | 0.990× | 6.143–6.295 | 6.111–6.278 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/AllIssues | 6.531 | 6.612 | 0.988× | 6.479–6.57 | 6.531–6.727 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Check | 3.877 | 3.993 | 0.971× | 3.829–4.069 | 3.867–9.019 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Validate | 6.145 | 6.239 | 0.985× | 6.1–6.23 | 6.065–7.234 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/AllIssues | 6.48 | 6.47 | 1.002× | 6.382–6.556 | 6.388–6.548 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Check | 3.898 | 4.027 | 0.968× | 3.803–4.004 | 3.806–4.109 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Validate | 6.236 | 2.347 | 2.657× | 6.116–6.238 | 2.337–2.405 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/AllIssues | 6.513 | 3.183 | 2.046× | 6.44–6.745 | 3.15–3.318 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Check | 3.904 | 4.065 | 0.960× | 3.829–4.041 | 3.817–4.201 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Validate | 6.203 | 6.21 | 0.999× | 6.163–6.329 | 6.13–6.383 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/AllIssues | 6.482 | 6.489 | 0.999× | 6.405–6.53 | 6.392–6.597 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Check | 3.955 | 4.011 | 0.986× | 3.859–4.01 | 3.819–4.071 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Validate | 6.151 | 6.12 | 1.005× | 6.08–6.23 | 6.089–6.254 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 6.488 | 6.493 | 0.999× | 6.37–6.574 | 6.355–6.57 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Check | 27.48 | 27.78 | 0.989× | 26.97–28.05 | 27.05–29.51 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Validate | 34.65 | 29.96 | 1.157× | 34.13–35.1 | 29.24–31.71 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/AllIssues | 35.7 | 30.7 | 1.163× | 35.27–36.44 | 30.13–31.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Check | 27.6 | 27.47 | 1.005× | 26.82–28.54 | 27.16–28.62 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Validate | 38.56 | 38.27 | 1.008× | 38.37–39.38 | 38.02–38.39 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/AllIssues | 40.16 | 40.07 | 1.002× | 39.6–49.61 | 39.46–40.26 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Check | 80.52 | 79.24 | 1.016× | 78.61–85.71 | 76.81–86.28 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Validate | 85.36 | 79.62 | 1.072× | 80.2–88.96 | 78.84–83 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_false/AllIssues | 75.68 | 76.44 | 0.990× | 72.47–77.67 | 74.62–76.66 | 16 / 16 | 1 / 1 |
| MapValueCopies/small/1/invalid_true/Check | 24.56 | 24.57 | 1.000× | 24.16–25.22 | 24.03–25.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_true/Validate | 88.31 | 76.68 | 1.152× | 85.85–93.82 | 75.21–78.56 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/1/invalid_true/AllIssues | 71.87 | 62.66 | 1.147× | 69.4–73.63 | 61.35–64.06 | 24 / 24 | 1 / 1 |
| MapValueCopies/large/1/invalid_true/Check | 24.7 | 24.25 | 1.019× | 24.01–24.81 | 23.84–24.72 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_true/Validate | 92.66 | 93.31 | 0.993× | 90.2–103.6 | 89.05–94.05 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/1/invalid_true/AllIssues | 75.8 | 75.09 | 1.009× | 73.24–78.63 | 72.28–77.58 | 24 / 24 | 1 / 1 |
| MapValueCopies/large_key_rule/1/invalid_true/Check | 85.75 | 83.8 | 1.023× | 78.18–87.18 | 77.24–85.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_true/Validate | 82.67 | 82.85 | 0.998× | 80.63–89.91 | 80.95–84.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_true/AllIssues | 102.8 | 99.94 | 1.029× | 100.9–107.2 | 97.83–103.1 | 40 / 40 | 2 / 2 |
| MapValueCopies/small/2/invalid_false/Check | 32.56 | 32.97 | 0.988× | 32.4–34.33 | 31.37–33.34 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/Validate | 48.73 | 39.53 | 1.233× | 47.63–49.87 | 39.36–39.81 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/AllIssues | 48.6 | 41.22 | 1.179× | 47.89–49.4 | 40.76–41.41 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Check | 33.07 | 33.08 | 1.000× | 32.26–34.51 | 32.89–33.61 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Validate | 52.77 | 52.91 | 0.997× | 52.14–54.71 | 52.54–53.92 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/AllIssues | 55.08 | 55.07 | 1.000× | 54.13–56.29 | 54.85–56.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Check | 80.02 | 78.9 | 1.014× | 77.58–83.12 | 78.3–87.07 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Validate | 93.4 | 93.98 | 0.994× | 90.95–102.9 | 90.95–95.61 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_false/AllIssues | 119.1 | 120.7 | 0.987× | 118.4–122.7 | 119.7–123.5 | 32 / 32 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/Check | 24.5 | 24.15 | 1.014× | 23.63–24.83 | 23.88–24.89 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_true/Validate | 99.3 | 92.76 | 1.071× | 98.64–101.2 | 91.97–95.08 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/AllIssues | 114.1 | 103.4 | 1.103× | 112.8–115.8 | 101.1–104.6 | 48 / 48 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/Check | 23.84 | 23.61 | 1.010× | 23.67–24.43 | 23.16–24.28 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_true/Validate | 104.4 | 102.7 | 1.017× | 98.8–108.9 | 101.3–103.9 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/AllIssues | 124.4 | 122.8 | 1.013× | 118.9–127.8 | 115.7–123.2 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/Check | 78.38 | 77.96 | 1.005× | 76.51–79.72 | 75.24–78.73 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_true/Validate | 94.26 | 94.29 | 1.000× | 90.43–97.61 | 90.79–95.58 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/AllIssues | 180.6 | 177.3 | 1.019× | 179–188 | 174.4–179.5 | 80 / 80 | 4 / 4 |
| MapValueCopies/small/3/invalid_false/Check | 37.72 | 37.22 | 1.013× | 36.91–39.06 | 36.87–37.91 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/Validate | 66.55 | 69.46 | 0.958× | 65.59–68.45 | 68.77–73.28 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/AllIssues | 67.03 | 70.07 | 0.957× | 65.68–67.95 | 69.78–71.01 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Check | 37.41 | 37.02 | 1.011× | 37.18–37.58 | 36.75–37.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Validate | 71.09 | 70.74 | 1.005× | 70.22–72.42 | 70.18–71.57 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/AllIssues | 72.85 | 72.38 | 1.006× | 72.02–75.93 | 71.23–72.84 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Check | 78.12 | 78.13 | 1.000× | 76.3–78.28 | 76.95–78.65 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Validate | 107.3 | 108.6 | 0.988× | 103–119.4 | 105.6–109.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_false/AllIssues | 169.5 | 173.7 | 0.976× | 167–178.9 | 170.6–176 | 48 / 48 | 3 / 3 |
| MapValueCopies/small/3/invalid_true/Check | 23.17 | 23.24 | 0.997× | 22.81–23.56 | 23.12–23.99 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_true/Validate | 110.4 | 115.2 | 0.958× | 109.5–113.6 | 110.5–117.4 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/3/invalid_true/AllIssues | 163.4 | 169 | 0.967× | 160.6–166.4 | 160.2–171 | 72 / 72 | 3 / 3 |
| MapValueCopies/large/3/invalid_true/Check | 23.32 | 23.5 | 0.992× | 22.92–23.6 | 23.07–23.63 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_true/Validate | 118.3 | 116.6 | 1.015× | 114.7–122.5 | 116.2–121 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/3/invalid_true/AllIssues | 174.6 | 176.7 | 0.988× | 170.9–178.2 | 176.5–179.1 | 72 / 72 | 3 / 3 |
| MapValueCopies/large_key_rule/3/invalid_true/Check | 77.77 | 78.17 | 0.995× | 76.7–84.41 | 76.25–80.16 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_true/Validate | 107.8 | 106.3 | 1.014× | 106.4–112.2 | 104.3–110.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_true/AllIssues | 254.5 | 251.8 | 1.011× | 248.6–263.1 | 248.5–262.2 | 120 / 120 | 6 / 6 |
| MapValueCopies/small/8/invalid_false/Check | 46.43 | 46.08 | 1.008× | 45.85–46.73 | 44.83–46.54 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/Validate | 159.9 | 163.5 | 0.978× | 156.8–167.8 | 160.9–167.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/AllIssues | 158.9 | 166.4 | 0.955× | 155.6–163.7 | 163.6–168.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Check | 44.33 | 44.13 | 1.005× | 43.38–44.64 | 43.8–44.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Validate | 162.8 | 164.5 | 0.990× | 161.8–170.6 | 161.3–167.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/AllIssues | 164.4 | 165.9 | 0.991× | 162.8–174 | 162.9–171.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Check | 74.16 | 72.49 | 1.023× | 72.89–76.91 | 71.95–75.13 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Validate | 206.2 | 205.3 | 1.004× | 201.6–213.3 | 199.6–213.1 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_false/AllIssues | 444.8 | 447.5 | 0.994× | 439.2–462.5 | 442.1–461.6 | 128 / 128 | 8 / 8 |
| MapValueCopies/small/8/invalid_true/Check | 13.51 | 13.67 | 0.988× | 13.38–13.95 | 13.45–13.81 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_true/Validate | 209.1 | 211.7 | 0.988× | 200.9–211.9 | 209.9–217.9 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/8/invalid_true/AllIssues | 438.6 | 453.2 | 0.968× | 432.8–444.2 | 437.9–498.7 | 192 / 192 | 8 / 8 |
| MapValueCopies/large/8/invalid_true/Check | 13.36 | 13.33 | 1.002× | 13.29–14.01 | 13.28–13.56 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_true/Validate | 222.9 | 217.9 | 1.023× | 216.2–227.7 | 215–222.5 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/8/invalid_true/AllIssues | 463.1 | 454.3 | 1.019× | 448.3–474.2 | 449.5–465.3 | 192 / 192 | 8 / 8 |
| MapValueCopies/large_key_rule/8/invalid_true/Check | 71.92 | 72.55 | 0.991× | 70.68–78.28 | 71.7–74.14 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_true/Validate | 206.2 | 208.1 | 0.991× | 199.2–208.2 | 205.9–210.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_true/AllIssues | 666.5 | 667.2 | 0.999× | 656.3–690 | 651.9–683.1 | 320 / 320 | 16 / 16 |
| MapValueCopies/small/9/invalid_false/Check | 83.23 | 82.57 | 1.008× | 81.21–83.95 | 81.21–83.49 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_false/Validate | 364.2 | 368.5 | 0.988× | 355.6–380.5 | 361.7–372 | 144 / 144 | 1 / 1 |
| MapValueCopies/small/9/invalid_false/AllIssues | 365.5 | 375 | 0.975× | 353.8–374.9 | 367.1–382.4 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/Check | 80.23 | 81.36 | 0.986× | 78.87–84.06 | 78.13–84.17 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_false/Validate | 366.6 | 371.1 | 0.988× | 345–382.2 | 354.3–387 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/AllIssues | 367 | 372.1 | 0.986× | 346–375.5 | 363.4–396.2 | 144 / 144 | 1 / 1 |
| MapValueCopies/large_key_rule/9/invalid_false/Check | 79.59 | 77.96 | 1.021× | 75.99–81.21 | 77–81.21 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_false/Validate | 335.4 | 319.1 | 1.051× | 325.8–345.5 | 307.6–327.4 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_false/AllIssues | 611.7 | 589.3 | 1.038× | 592–631.4 | 580.9–616.7 | 288 / 288 | 10 / 10 |
| MapValueCopies/small/9/invalid_true/Check | 22.73 | 22.6 | 1.006× | 22.54–23.41 | 21.84–23.02 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_true/Validate | 349.7 | 353.8 | 0.988× | 341.9–354.5 | 320.7–374.9 | 200 / 200 | 3 / 3 |
| MapValueCopies/small/9/invalid_true/AllIssues | 611.1 | 615.3 | 0.993× | 606.2–623.7 | 591.9–637.6 | 360 / 360 | 10 / 10 |
| MapValueCopies/large/9/invalid_true/Check | 23.05 | 23.42 | 0.984× | 22.73–23.48 | 23.23–23.65 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_true/Validate | 334.8 | 341.3 | 0.981× | 326.3–350.9 | 333.9–356 | 200 / 200 | 3 / 3 |
| MapValueCopies/large/9/invalid_true/AllIssues | 602.2 | 603 | 0.999× | 593.8–636.7 | 575.5–629.3 | 360 / 360 | 10 / 10 |
| MapValueCopies/large_key_rule/9/invalid_true/Check | 78.4 | 77.06 | 1.017× | 77.39–79.74 | 76.2–79.63 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_true/Validate | 331.9 | 330.4 | 1.005× | 320.5–345.9 | 299.4–341.3 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_true/AllIssues | 852.5 | 848.1 | 1.005× | 827.5–872.9 | 821.2–1492 | 504 / 504 | 19 / 19 |
| MapValueCopies/small/64/invalid_false/Check | 468 | 467.3 | 1.001× | 453.9–478.5 | 461–575.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_false/Validate | 3205 | 3364 | 0.953× | 3150–3342 | 3299–3422 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/small/64/invalid_false/AllIssues | 3211 | 3363 | 0.955× | 3154–3367 | 3331–3470 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/Check | 471.7 | 477.7 | 0.987× | 453.1–488.3 | 455.8–530.9 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_false/Validate | 3388 | 3336 | 1.016× | 3330–3621 | 3204–3599 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/AllIssues | 3371 | 3361 | 1.003× | 3358–3416 | 3275–3498 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large_key_rule/64/invalid_false/Check | 91.48 | 91.95 | 0.995× | 91.12–95.16 | 91.33–93.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_false/Validate | 2839 | 2857 | 0.994× | 2713–2895 | 2752–3079 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_false/AllIssues | 5063 | 5247 | 0.965× | 4853–5177 | 4929–5403 | 2176 / 2176 | 65 / 65 |
| MapValueCopies/small/64/invalid_true/Check | 23.38 | 23.71 | 0.986× | 22.88–23.7 | 22.27–26.96 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_true/Validate | 2834 | 2886 | 0.982× | 2790–2894 | 2765–2943 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/small/64/invalid_true/AllIssues | 4998 | 4966 | 1.006× | 4819–5091 | 4949–5218 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large/64/invalid_true/Check | 23.73 | 23.32 | 1.018× | 22.78–24.1 | 22.66–23.91 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_true/Validate | 2892 | 2869 | 1.008× | 2758–2926 | 2697–3080 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/large/64/invalid_true/AllIssues | 5249 | 5116 | 1.026× | 4941–5301 | 4991–6141 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large_key_rule/64/invalid_true/Check | 92.72 | 90.14 | 1.029× | 90.43–95.23 | 89.51–93.16 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_true/Validate | 2830 | 2834 | 0.999× | 2785–2884 | 2789–2958 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_true/AllIssues | 6817 | 6829 | 0.998× | 6666–6843 | 6740–8464 | 3712 / 3712 | 129 / 129 |

[Raw samples](bench-bounded-map-values-copies-2026-10-12.txt), [medians](bench-bounded-map-values-copies-2026-10-12.json), [environment](bench-bounded-map-values-copies-2026-10-12.environment.json).

## Repeat

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.15 | 29.77 | 0.979× | 29.13–29.56 | 29.2–30.09 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 118.8 | 108.1 | 1.099× | 117.7–122.2 | 106.7–108.4 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 56.61 | 58.03 | 0.976× | 56.19–57.88 | 57–58.33 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 76.68 | 67.9 | 1.129× | 76.23–80.26 | 67.52–68.56 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.29 | 52.62 | 0.994× | 51.79–54.22 | 51.57–53.38 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 154.3 | 139.4 | 1.107× | 151.7–158.3 | 139–145.5 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 63.76 | 64.04 | 0.996× | 62.74–66.32 | 62.59–64.92 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 88.64 | 75.68 | 1.171× | 87.81–97.29 | 74.1–77.19 | 0 / 0 | 0 / 0 |

[Raw samples](bench-bounded-map-values-repeat-2026-10-12.txt), [medians](bench-bounded-map-values-repeat-2026-10-12.json), [environment](bench-bounded-map-values-repeat-2026-10-12.environment.json).

## Controls

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| MapKeyCases/TestKeys:11831:run-1/Check | 1.789 | 1.827 | 0.979× | 1.777–1.809 | 1.804–1.863 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-1/AllIssues | 16.74 | 10.93 | 1.532× | 16.43–16.94 | 10.8–11.19 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/Check | 1.802 | 1.835 | 0.982× | 1.8–1.826 | 1.817–2.215 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/AllIssues | 6.855 | 4.996 | 1.372× | 6.81–7.115 | 4.922–6.048 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/Check | 1.797 | 1.804 | 0.996× | 1.785–1.843 | 1.794–1.882 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/AllIssues | 2.391 | 2.477 | 0.965× | 2.265–2.407 | 2.372–2.603 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/Check | 1.772 | 1.821 | 0.973× | 1.769–1.786 | 1.787–1.878 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/AllIssues | 6.676 | 4.978 | 1.341× | 6.63–7.009 | 4.937–5.072 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/Check | 1.811 | 1.813 | 0.999× | 1.764–1.828 | 1.801–1.907 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/AllIssues | 2.417 | 2.465 | 0.981× | 2.368–2.472 | 2.409–2.554 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/Check | 1.802 | 1.827 | 0.986× | 1.779–1.85 | 1.826–1.95 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/AllIssues | 6.47 | 6.396 | 1.012× | 6.306–6.921 | 6.359–7.003 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/Check | 1.795 | 1.807 | 0.993× | 1.784–1.838 | 1.791–1.964 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/AllIssues | 2.372 | 2.437 | 0.973× | 2.264–2.438 | 2.426–2.662 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/Check | 75.86 | 76.96 | 0.986× | 74.92–77.26 | 76.02–78.44 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/AllIssues | 88.86 | 84.07 | 1.057× | 87.66–89.54 | 83.11–88.35 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/Check | 25.81 | 26.5 | 0.974× | 25.64–26.5 | 25.99–28.78 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/AllIssues | 34.75 | 29.41 | 1.182× | 34.22–36.36 | 29.37–36.48 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/Check | 1.797 | 1.83 | 0.982× | 1.783–1.86 | 1.795–2.039 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/AllIssues | 1.848 | 1.877 | 0.985× | 1.837–1.874 | 1.863–2.114 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/Check | 26.23 | 26.43 | 0.992× | 25.12–26.78 | 25.87–34.94 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/AllIssues | 30.39 | 29.34 | 1.036× | 30.04–32.88 | 29.21–29.69 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/Check | 1.777 | 1.819 | 0.977× | 1.755–1.838 | 1.804–1.845 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/AllIssues | 1.863 | 1.87 | 0.996× | 1.834–1.928 | 1.862–1.873 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/Check | 25.97 | 26.25 | 0.989× | 25.89–26.52 | 25.87–26.62 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/AllIssues | 28.19 | 28.43 | 0.992× | 27.7–29.12 | 28.28–28.66 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/Check | 1.801 | 1.808 | 0.996× | 1.772–1.849 | 1.791–1.834 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/AllIssues | 1.859 | 1.881 | 0.988× | 1.854–1.911 | 1.869–1.895 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/Check | 24.05 | 24.54 | 0.980× | 23.43–24.23 | 23.38–24.88 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/AllIssues | 185.4 | 180.2 | 1.029× | 173.3–187 | 176.1–192.8 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11856:run-2/Check | 23.52 | 23.93 | 0.983× | 23.21–23.63 | 23.82–24.36 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-2/AllIssues | 87.42 | 77.01 | 1.135× | 86.04–88.72 | 76.3–77.15 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-3/Check | 1.796 | 1.807 | 0.994× | 1.776–1.807 | 1.798–1.808 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-3/AllIssues | 1.853 | 1.86 | 0.996× | 1.837–1.859 | 1.855–1.872 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/Check | 23.67 | 23.44 | 1.010× | 23.09–24.39 | 23.41–24.49 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/AllIssues | 69.21 | 70.39 | 0.983× | 68.5–71.52 | 68.82–70.55 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-5/Check | 1.786 | 1.798 | 0.993× | 1.778–1.805 | 1.796–1.816 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-5/AllIssues | 1.85 | 1.877 | 0.986× | 1.84–1.856 | 1.87–1.887 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/Check | 25.8 | 26.37 | 0.978× | 25.57–26.01 | 26.05–26.6 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/AllIssues | 27.77 | 28.29 | 0.982× | 27.41–28.41 | 27.98–28.5 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/Check | 1.777 | 1.8 | 0.987× | 1.756–1.803 | 1.793–1.808 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/AllIssues | 1.859 | 1.865 | 0.997× | 1.843–1.928 | 1.839–1.876 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/Check | 23.62 | 24.18 | 0.977× | 22.98–24.24 | 24.08–24.35 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/AllIssues | 189.4 | 185.2 | 1.023× | 187.4–192.9 | 183.2–188.3 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11913:run-2/Check | 23.64 | 23.93 | 0.988× | 23.28–24.02 | 23.37–23.99 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-2/AllIssues | 88.27 | 76.94 | 1.147× | 85.58–88.29 | 76.43–80.35 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-3/Check | 1.783 | 1.803 | 0.989× | 1.777–1.79 | 1.776–1.833 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-3/AllIssues | 1.849 | 1.874 | 0.987× | 1.839–1.864 | 1.847–1.898 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/Check | 23.36 | 23.5 | 0.994× | 23.24–23.68 | 23.37–24.62 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/AllIssues | 68.83 | 69.17 | 0.995× | 68.31–70.08 | 68.11–69.55 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-5/Check | 1.795 | 1.811 | 0.991× | 1.774–1.848 | 1.782–1.821 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-5/AllIssues | 1.841 | 1.872 | 0.983× | 1.835–1.876 | 1.842–1.882 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/Check | 25.85 | 26.02 | 0.993× | 25.74–26.76 | 25.55–26.19 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/AllIssues | 28.24 | 28.4 | 0.994× | 27.36–28.72 | 28.23–29.45 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/Check | 1.806 | 1.811 | 0.997× | 1.759–1.807 | 1.77–1.818 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/AllIssues | 1.863 | 1.862 | 1.001× | 1.831–1.912 | 1.821–1.888 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/Check | 4.07 | 3.891 | 1.046× | 3.879–4.297 | 3.841–4.163 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/AllIssues | 7.02 | 3.24 | 2.167× | 6.866–7.819 | 3.208–3.272 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/Check | 3.924 | 4.032 | 0.973× | 3.831–4.083 | 3.843–4.962 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/AllIssues | 6.962 | 3.237 | 2.151× | 6.911–7.068 | 3.226–3.321 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/Check | 27.82 | 28.29 | 0.983× | 27.46–28.41 | 27.71–28.48 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/AllIssues | 36.35 | 31.36 | 1.159× | 35.97–36.77 | 31.08–31.77 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/Check | 25.1 | 24.02 | 1.045× | 24.17–25.26 | 23.75–24.61 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/AllIssues | 68.26 | 59.84 | 1.141× | 66.1–69.34 | 58.19–60.74 | 16 / 16 | 1 / 1 |
| MapSizes/2/valid/Check | 32.88 | 33.66 | 0.977× | 32.7–36.69 | 32.89–33.96 | 0 / 0 | 0 / 0 |
| MapSizes/2/valid/AllIssues | 50.93 | 42.8 | 1.190× | 50.15–52.16 | 42.03–44.7 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/Check | 24.24 | 24.47 | 0.991× | 23.73–25.42 | 24.02–25.32 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/AllIssues | 108.7 | 97.34 | 1.117× | 105.3–112.8 | 95.74–100.1 | 32 / 32 | 2 / 2 |
| MapSizes/3/valid/Check | 37.82 | 39.06 | 0.968× | 36.75–38.7 | 38.59–39.29 | 0 / 0 | 0 / 0 |
| MapSizes/3/valid/AllIssues | 68.42 | 72.72 | 0.941× | 67.28–69.28 | 70.6–76.52 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/Check | 23.46 | 23.34 | 1.005× | 22.91–24.4 | 22.88–26.08 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/AllIssues | 157.8 | 160.4 | 0.984× | 155.4–165.1 | 155.2–164.4 | 48 / 48 | 3 / 3 |
| MapSizes/8/valid/Check | 49.35 | 48.11 | 1.026× | 45.84–51.47 | 46.48–48.79 | 0 / 0 | 0 / 0 |
| MapSizes/8/valid/AllIssues | 162.1 | 167.6 | 0.967× | 159.2–167.6 | 166.9–168.9 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/Check | 13.46 | 13.54 | 0.994× | 13.34–13.73 | 13.43–13.97 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/AllIssues | 423.1 | 423.1 | 1.000× | 414.1–432.6 | 413.5–443.6 | 128 / 128 | 8 / 8 |
| MapSizes/9/valid/Check | 88.17 | 87.3 | 1.010× | 85.07–89.15 | 83.64–87.94 | 0 / 0 | 0 / 0 |
| MapSizes/9/valid/AllIssues | 381 | 370.7 | 1.028× | 355.2–392 | 360.9–401.4 | 144 / 144 | 1 / 1 |
| MapSizes/9/invalid/Check | 23.4 | 23.56 | 0.993× | 22.45–23.9 | 22.79–24.43 | 0 / 0 | 0 / 0 |
| MapSizes/9/invalid/AllIssues | 579.2 | 596.9 | 0.970× | 570–606.2 | 574.1–626.6 | 288 / 288 | 10 / 10 |
| MapSizes/64/valid/Check | 507.7 | 513.3 | 0.989× | 495.5–520 | 472–521.6 | 0 / 0 | 0 / 0 |
| MapSizes/64/valid/AllIssues | 3321 | 3383 | 0.982× | 3256–3655 | 3357–3574 | 1152 / 1152 | 1 / 1 |
| MapSizes/64/invalid/Check | 23.85 | 23.44 | 1.017× | 22.88–24.69 | 23.14–23.74 | 0 / 0 | 0 / 0 |
| MapSizes/64/invalid/AllIssues | 4864 | 4962 | 0.980× | 4834–4998 | 4776–5014 | 2176 / 2176 | 65 / 65 |
| MapSizes/1024/valid/Check | 8000 | 7933 | 1.008× | 7836–8371 | 7863–8046 | 0 / 0 | 0 / 0 |
| MapSizes/1024/valid/AllIssues | 88872 | 90521 | 0.982× | 87927–90136 | 89386–90843 | 18432 / 18432 | 1 / 1 |
| MapSizes/1024/invalid/Check | 23.75 | 24.09 | 0.986× | 23.6–24.5 | 23.8–24.42 | 0 / 0 | 0 / 0 |
| MapSizes/1024/invalid/AllIssues | 113254 | 115245 | 0.983× | 111948–115583 | 113284–119792 | 34816 / 34816 | 1025 / 1025 |
| MapPathKeys/empty/Check | 23.63 | 23.35 | 1.012× | 23.13–24.3 | 23.2–23.88 | 0 / 0 | 0 / 0 |
| MapPathKeys/empty/AllIssues | 41.16 | 36.21 | 1.137× | 40.28–41.77 | 36.04–63.77 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/Check | 25.12 | 24.93 | 1.008× | 23.97–25.34 | 24.49–25.13 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/AllIssues | 69.58 | 62.4 | 1.115× | 69.06–71.53 | 60.01–69.42 | 16 / 16 | 1 / 1 |
| MapPathKeys/slash/Check | 24.13 | 24.18 | 0.998× | 23.65–24.51 | 23.76–24.47 | 0 / 0 | 0 / 0 |
| MapPathKeys/slash/AllIssues | 96.85 | 91.44 | 1.059× | 96.34–98.55 | 89.6–95.76 | 24 / 24 | 2 / 2 |
| MapPathKeys/tilde/Check | 23.91 | 23.98 | 0.997× | 23.27–24.51 | 23.23–24.79 | 0 / 0 | 0 / 0 |
| MapPathKeys/tilde/AllIssues | 98.48 | 93.58 | 1.052× | 96.3–99.55 | 91.83–96.74 | 24 / 24 | 2 / 2 |
| MapPathKeys/both/Check | 25.26 | 25.16 | 1.004× | 24.3–25.44 | 24.42–25.87 | 0 / 0 | 0 / 0 |
| MapPathKeys/both/AllIssues | 94.04 | 91.68 | 1.026× | 92.23–95.29 | 86.82–92.84 | 40 / 40 | 2 / 2 |
| MapPathKeys/unicode/Check | 27.4 | 27.89 | 0.982× | 26.69–28.57 | 27.37–28.48 | 0 / 0 | 0 / 0 |
| MapPathKeys/unicode/AllIssues | 100.6 | 97.24 | 1.035× | 98.1–103.7 | 96.58–99.46 | 24 / 24 | 2 / 2 |
| MapPathKeys/invalid_utf8/Check | 25.55 | 25.8 | 0.990× | 24.29–26.35 | 24.78–26.84 | 0 / 0 | 0 / 0 |
| MapPathKeys/invalid_utf8/AllIssues | 103.6 | 93.46 | 1.108× | 97.31–105.9 | 93.24–103.1 | 24 / 24 | 2 / 2 |
| MapPathKeys/long/Check | 213.2 | 216.8 | 0.983× | 209.3–250.1 | 212.4–219.8 | 0 / 0 | 0 / 0 |
| MapPathKeys/long/AllIssues | 410.7 | 403.2 | 1.019× | 392.4–478 | 387.5–427.2 | 704 / 704 | 1 / 1 |
| MapPathKeys/long_escaped/Check | 144 | 144.4 | 0.997× | 141.1–152.2 | 142.7–147.4 | 0 / 0 | 0 / 0 |
| MapPathKeys/long_escaped/AllIssues | 1300 | 1288 | 1.009× | 1237–1381 | 1262–1349 | 1984 / 1984 | 3 / 3 |

[Raw samples](bench-bounded-map-values-controls-2026-10-12.txt), [medians](bench-bounded-map-values-controls-2026-10-12.json), [environment](bench-bounded-map-values-controls-2026-10-12.environment.json).

## Maps

| Input | Before ns | Candidate ns | Before / candidate | Before range | Candidate range | Bytes before / candidate | Allocations before / candidate |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamMaps/dive/invalid/Check/Velo | 32.86 | 33.13 | 0.992× | 32.58–34.57 | 32.7–33.7 | 0 / 0 | 0 / 0 |
| UpstreamMaps/dive/invalid/AllIssues/Velo | 89.51 | 81.04 | 1.105× | 88.15–92.09 | 80.28–81.42 | 16 / 16 | 0 / 0 |
| UpstreamMaps/dive/valid/Check/Velo | 35.7 | 35.78 | 0.998× | 35.44–37.04 | 35.51–36.53 | 0 / 0 | 0 / 0 |
| UpstreamMaps/dive/valid/AllIssues/Velo | 48.42 | 41.78 | 1.159× | 47.48–50.07 | 41.33–42.01 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/invalid/Check/Velo | 17.09 | 17.05 | 1.002× | 16.91–17.82 | 16.61–17.16 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/invalid/AllIssues/Velo | 51.29 | 48.66 | 1.054× | 49.57–52.21 | 48.22–48.89 | 8 / 8 | 0 / 0 |
| UpstreamMaps/gt/valid/Check/Velo | 13.03 | 12.94 | 1.007× | 12.86–13.19 | 12.77–13.31 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/valid/AllIssues/Velo | 15.63 | 15.1 | 1.035× | 15.47–16.46 | 14.94–16.82 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/invalid/Check/Velo | 13.61 | 13.49 | 1.009× | 13.4–13.78 | 13.45–13.84 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/invalid/AllIssues/Velo | 34 | 34.17 | 0.995× | 30.65–34.66 | 31.18–34.27 | 2 / 2 | 0 / 0 |
| UpstreamMaps/len/valid/Check/Velo | 4.682 | 4.718 | 0.992× | 4.643–4.758 | 4.669–5.618 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/valid/AllIssues/Velo | 5.905 | 5.918 | 0.998× | 5.808–5.944 | 5.745–5.985 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/invalid/Check/Velo | 4.813 | 4.739 | 1.016× | 4.731–4.868 | 4.66–4.786 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/invalid/AllIssues/Velo | 6.708 | 6.64 | 1.010× | 6.65–6.732 | 6.449–6.719 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/valid/Check/Velo | 4.821 | 4.748 | 1.015× | 4.716–4.878 | 4.722–4.833 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/valid/AllIssues/Velo | 5.897 | 5.835 | 1.011× | 5.854–5.945 | 5.793–5.879 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/invalid/Check/Velo | 23.27 | 22.68 | 1.026× | 22.97–23.53 | 22.59–23.25 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/invalid/AllIssues/Velo | 59.56 | 53.95 | 1.104× | 59.01–61.37 | 53.33–55.09 | 10 / 10 | 0 / 0 |
| UpstreamMaps/required/valid/Check/Velo | 4.704 | 4.601 | 1.022× | 4.633–4.767 | 4.592–4.689 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/valid/AllIssues/Velo | 5.825 | 5.825 | 1.000× | 5.77–5.909 | 5.793–5.903 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/invalid/Check/Velo | 37.89 | 39.34 | 0.963× | 37.65–38.27 | 36.96–66.7 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/invalid/AllIssues/Velo | 40.18 | 39.8 | 1.010× | 39.75–40.67 | 39.34–46.63 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/valid/Check/Velo | 34.72 | 34.38 | 1.010× | 34.06–34.87 | 34.06–35.19 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/valid/AllIssues/Velo | 35.8 | 36.07 | 0.993× | 35.7–36.58 | 35.64–36.92 | 0 / 0 | 0 / 0 |

[Raw samples](bench-bounded-map-values-maps-2026-10-12.txt), [medians](bench-bounded-map-values-maps-2026-10-12.json), [environment](bench-bounded-map-values-maps-2026-10-12.environment.json).
