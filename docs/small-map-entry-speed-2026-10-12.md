# Small map entry traversal speed

Baseline `ed1a0d5` and final code `b44d10d` use the same models and benchmark code. Generated diagnostics now retain values while visiting maps with one, two, or three entries. Two entries use one key comparison. Three entries use a three-comparison sorting network. Larger maps keep sorted key collection and value lookup within the iterator. Key checks, value checks, issue order, and limits remain unchanged. Check keeps direct generated traversal.

The generator selects the entry iterator only for known small layouts. It uses a conservative bound of four eight-byte units for struct fields. It counts ignored fields. Arrays, nested value structs, time structs, unknown layouts, and larger structs retain their prior generated path. Scalar values, pointers, maps, slices, and interfaces have known small headers. No runtime reflection, unsafe access, SIMD, or dependencies are added.

The focused two-second repeat confirms invalid complete Keys at 153.5 to 139.0 ns, or 1.104×, and invalid complete nested diagnostics at 158.4 to 142.9 ns, or 1.108×. Both ranges are separate. The initial and one-second repeats have some large outliers. All samples remain in this report. The final focused run resolves the target uncertainty.

The three-entry valid small-value control improves from 66.67 to 51.11 ns for AllIssues, or 1.304×. The 32-byte boundary control improves from 66.85 to 52.83 ns, or 1.265×. No allocation or byte count changes occur in any measured pair. All size, key-form, individual-key, and standalone-map controls have no slower median with separate ranges.

One initial 4 KB key-rule control has a 2.52% slower AllIssues median with separate ranges. Its focused repeat moves from 183.7 to 184.3 ns with overlapping ranges. All Check bodies and large-value diagnostic bodies match baseline source after removing generated numeric local-variable suffixes. This source proof does not establish equal assembly or explain a timing cause. See the [source evidence](three-map-values-source-evidence-2026-10-12.json).

All four modules pass generation, normal tests, race checks, and vet. The importer and generated source checks pass. Both native binaries pass the upstream and map-value unit checks. Fuzz counts are 331,794 for modes, 388,110 for maps, 315,608 for times, and 41,810 for entry ordering. All 1,685 case records match PR #7 exactly. The 22 acceptance differences and four issue-list differences remain unchanged. Coverage is 708 of 725 runtime statements, or 97.66%. All 47 new statements are covered. See the [check output](three-map-values-checks-2026-10-12.txt).

Existing generated files have 1,834 fewer lines. Including the runtime helpers, generator layout checks, tests, and new fixture code, tracked Go code has 555 fewer lines than the baseline. The runtime helpers infer imported value types, so generated files need no new model imports.

The paired evidence contains 337 pairs, 674 medians, and 3,370 samples. Five alternating serial samples per binary use GOMAXPROCS=1. Target runs use 500ms and one-second samples. The focused run uses two-second samples. Other controls use 100ms. Correctness, generation, and fuzz checks finish before timing. The workstation is not CPU pinned. Ranges are sample ranges, not latency percentiles. Every timing environment matches the final code hashes.

The before binary overlays baseline generation. The added small, 32-byte, and 4 KB fixture models are generated with a sealed baseline generator. Both binaries share the same fixture source and benchmark code. New runtime helpers are unused by before generated code. See the [build evidence](three-map-values-overlay-evidence-2026-10-12.json).

The full [coverage and speed matrix](upstream-matrix.md) uses this final code. Its 7,680 samples produce 1,536 five-sample medians. All 371 benchmark input groups match the previous matrix exactly. Source hashes, the pinned upstream module, runtime coverage profiles, and case reports pass the matrix builder gates. Acceptance and issue differences remain 22 and four. The two slowest invalid complete diagnostics are nested maps at 140.8 ns and Keys at 138.9 ns. See the [raw full samples](bench-upstream-three-map-values-2026-10-12.txt), [medians](bench-upstream-three-map-values-2026-10-12.json), and [environment](bench-upstream-three-map-values-2026-10-12.environment.json).

## Structs

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 5.247 | 4.918 | 1.067× | 4.835–8.416 | 4.828–5.406 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 148.6 | 138.8 | 1.071× | 132.3–199.4 | 133.4–144.1 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.526 | 4.521 | 1.001× | 4.398–5.901 | 4.45–4.771 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.305 | 5.444 | 0.974× | 5.201–6.329 | 5.197–5.502 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 21.84 | 22.22 | 0.983× | 21.73–27.88 | 21.65–24.96 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 155.5 | 140.2 | 1.109× | 147.9–184.6 | 137.9–141.6 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 81.33 | 80.63 | 1.009× | 80.53–114.5 | 79.4–94.78 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 101.1 | 91.8 | 1.101× | 98.17–118.2 | 89.62–98.37 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.41 | 29.27 | 1.005× | 28.78–34.31 | 28.87–37.31 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 123.9 | 111.9 | 1.107× | 121.3–158.6 | 107.9–120.4 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 60.47 | 58.9 | 1.027× | 57.02–63.75 | 56.35–60.64 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 80.58 | 71.63 | 1.125× | 76.76–82.63 | 65.63–74.33 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 35.39 | 35.52 | 0.996× | 35.36–36.94 | 34.92–36.19 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 103.4 | 90.23 | 1.146× | 102.4–104 | 87.74–116.5 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.95 | 55.18 | 0.960× | 52.29–57.85 | 53.22–64.32 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 157.3 | 145.8 | 1.079× | 155.5–165.9 | 140.2–169.9 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 73.18 | 64.49 | 1.135× | 65.67–87.15 | 64.48–67.06 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 101.6 | 75.15 | 1.352× | 88.46–126.2 | 74.53–81.95 | 0 / 0 | 0 / 0 |

[Raw samples](bench-three-map-values-structs-2026-10-12.txt), [medians](bench-three-map-values-structs-2026-10-12.json), [environment](bench-three-map-values-structs-2026-10-12.environment.json).

## Copies

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/small/0/invalid_false/Check | 4.003 | 3.991 | 1.003× | 3.854–7.496 | 3.826–4.138 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/Validate | 6.344 | 2.331 | 2.722× | 6.205–7.011 | 2.307–2.358 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_false/AllIssues | 6.591 | 3.182 | 2.071× | 6.491–14.41 | 3.163–3.332 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Check | 4.04 | 3.99 | 1.013× | 3.779–9.565 | 3.836–4.099 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/Validate | 6.195 | 2.354 | 2.632× | 6.108–7.143 | 2.316–2.451 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_false/AllIssues | 6.691 | 3.199 | 2.092× | 6.511–8.687 | 3.147–3.248 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Check | 3.903 | 3.992 | 0.978× | 3.853–5.954 | 3.88–4.051 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/Validate | 6.418 | 6.204 | 1.034× | 6.049–9.585 | 6.166–7.476 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_false/AllIssues | 6.627 | 6.498 | 1.020× | 6.497–13.98 | 6.452–9.391 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Check | 4.041 | 4.102 | 0.985× | 3.88–4.922 | 3.844–4.611 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/Validate | 6.294 | 6.266 | 1.004× | 6.111–8.778 | 6.154–10.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_false/AllIssues | 6.577 | 6.459 | 1.018× | 6.34–10.18 | 6.379–7.918 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Check | 4.068 | 4.126 | 0.986× | 3.787–5.156 | 3.841–5.017 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/Validate | 6.182 | 2.314 | 2.672× | 6.078–7.434 | 2.264–8.23 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/0/invalid_true/AllIssues | 7.106 | 3.271 | 2.172× | 6.557–8.698 | 3.153–5.14 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Check | 4.111 | 4.085 | 1.006× | 3.927–5.765 | 3.945–4.314 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/Validate | 6.9 | 2.399 | 2.876× | 6.28–7.737 | 2.342–2.442 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/0/invalid_true/AllIssues | 7.064 | 3.19 | 2.214× | 6.57–8.357 | 3.124–3.379 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Check | 3.944 | 4.047 | 0.975× | 3.853–5.636 | 3.855–4.207 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/Validate | 6.405 | 6.188 | 1.035× | 6.141–7.818 | 6.096–6.461 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/0/invalid_true/AllIssues | 6.553 | 6.63 | 0.988× | 6.369–7.192 | 6.425–6.927 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Check | 4.017 | 4.019 | 1.000× | 3.771–5.38 | 3.874–4.555 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/Validate | 6.453 | 6.272 | 1.029× | 6.259–9.842 | 6.169–7.882 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/0/invalid_true/AllIssues | 8.114 | 6.505 | 1.247× | 6.421–9.796 | 6.455–9.058 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Check | 28.41 | 28.31 | 1.004× | 28.19–32.75 | 27.99–44.58 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/Validate | 35.25 | 29.97 | 1.176× | 34.56–40.09 | 29.46–40.74 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_false/AllIssues | 40.78 | 30.89 | 1.320× | 36.28–72.27 | 30.71–48.05 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Check | 29.37 | 28.22 | 1.041× | 27.31–66.47 | 27.36–36.44 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/Validate | 35.38 | 30.13 | 1.174× | 34.94–47.96 | 29.37–37 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_false/AllIssues | 35.91 | 30.93 | 1.161× | 35.5–107.2 | 29.85–40.33 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Check | 28.53 | 27.72 | 1.029× | 27.54–73.32 | 26.81–29.97 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/Validate | 38.69 | 38.76 | 0.998× | 37.71–71.49 | 37.49–45.23 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_false/AllIssues | 41.15 | 40.31 | 1.021× | 39.41–64.03 | 39.81–42.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Check | 79.89 | 84.88 | 0.941× | 77.16–106.7 | 76.79–104 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_false/Validate | 82.31 | 82.94 | 0.992× | 77.54–101.4 | 79.69–102.9 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_false/AllIssues | 74.89 | 76.89 | 0.974× | 73.88–104.3 | 75.01–85.27 | 16 / 16 | 1 / 1 |
| MapValueCopies/small/1/invalid_true/Check | 24.93 | 24.95 | 0.999× | 24.49–33.47 | 23.84–26.36 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/1/invalid_true/Validate | 88.05 | 83.56 | 1.054× | 85.53–182.1 | 75.71–88.9 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/1/invalid_true/AllIssues | 71.57 | 66.69 | 1.073× | 70.02–87.05 | 61.55–107.9 | 24 / 24 | 1 / 1 |
| MapValueCopies/boundary/1/invalid_true/Check | 24.53 | 25.75 | 0.953× | 24.02–32.09 | 24.13–29.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/1/invalid_true/Validate | 91 | 88.48 | 1.028× | 86.65–112 | 76.38–95.61 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/1/invalid_true/AllIssues | 72.28 | 82.41 | 0.877× | 67.97–75.81 | 61.78–147.3 | 24 / 24 | 1 / 1 |
| MapValueCopies/large/1/invalid_true/Check | 24.49 | 27.17 | 0.901× | 23.87–25.06 | 24.37–50.08 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/1/invalid_true/Validate | 92.38 | 102.3 | 0.903× | 88.65–100.2 | 91.66–111.3 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/1/invalid_true/AllIssues | 75.3 | 81.34 | 0.926× | 73.58–83.17 | 76.14–90.24 | 24 / 24 | 1 / 1 |
| MapValueCopies/large_key_rule/1/invalid_true/Check | 84.92 | 87.31 | 0.973× | 79.13–86.19 | 78.21–89.21 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/1/invalid_true/Validate | 84.96 | 84.16 | 1.010× | 80.71–98.96 | 79.79–95.72 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/1/invalid_true/AllIssues | 101.9 | 102.9 | 0.990× | 99.58–120.8 | 97.24–135.6 | 40 / 40 | 2 / 2 |
| MapValueCopies/small/2/invalid_false/Check | 33.68 | 34.78 | 0.968× | 32.79–34.12 | 32.75–38.35 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/Validate | 48.98 | 39.79 | 1.231× | 47.91–50.45 | 38.72–41.46 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_false/AllIssues | 50.18 | 41.36 | 1.213× | 49.12–52.94 | 40.85–50.27 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Check | 31.86 | 32.95 | 0.967× | 31.32–34.04 | 32.19–48.31 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/Validate | 49.82 | 42.95 | 1.160× | 48.22–54.91 | 40.26–47.62 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_false/AllIssues | 48.96 | 46.14 | 1.061× | 48.66–52.68 | 41.52–60.81 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Check | 32.68 | 36.56 | 0.894× | 31.92–34.4 | 32.98–39.38 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/Validate | 52.79 | 55.74 | 0.947× | 52.34–55.65 | 52.77–68.57 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_false/AllIssues | 54.99 | 56.32 | 0.976× | 53.92–58.8 | 54.6–68.31 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Check | 79.21 | 85.55 | 0.926× | 77.06–90.03 | 77.35–94.8 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_false/Validate | 94.12 | 97.95 | 0.961× | 90.89–96.41 | 92.56–118.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_false/AllIssues | 121 | 129.1 | 0.937× | 115.6–126.2 | 118.3–165.2 | 32 / 32 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/Check | 24.51 | 25.04 | 0.979× | 23.77–34.59 | 23.9–26.97 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/2/invalid_true/Validate | 96.97 | 94.19 | 1.030× | 93.98–130.4 | 89.28–96.16 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/2/invalid_true/AllIssues | 114.7 | 104.4 | 1.099× | 112.1–119 | 101.2–105.5 | 48 / 48 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/Check | 23.86 | 24.35 | 0.980× | 23.73–24.52 | 23.83–25.53 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/2/invalid_true/Validate | 97.91 | 94.21 | 1.039× | 94.7–99.53 | 91.91–101.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/2/invalid_true/AllIssues | 114.3 | 108.4 | 1.054× | 111.5–115.3 | 102.1–120.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/Check | 24.26 | 24.38 | 0.995× | 24.03–25.61 | 24.15–24.83 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/2/invalid_true/Validate | 101.8 | 108 | 0.943× | 98.84–106 | 103.8–116.4 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/2/invalid_true/AllIssues | 121.6 | 126.1 | 0.964× | 116.7–126 | 124.1–139.2 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/Check | 77.46 | 79.07 | 0.980× | 76.36–78.79 | 78.18–86.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/2/invalid_true/Validate | 93.09 | 96.52 | 0.964× | 90.64–94.56 | 92.43–119.6 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/2/invalid_true/AllIssues | 178.8 | 183.3 | 0.975× | 176.9–180.6 | 182.4–194.1 | 80 / 80 | 4 / 4 |
| MapValueCopies/small/3/invalid_false/Check | 37.79 | 39.01 | 0.969× | 37.4–38.85 | 37.31–104.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/Validate | 67 | 49.3 | 1.359× | 65.3–67.91 | 47.76–58.06 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_false/AllIssues | 66.67 | 51.11 | 1.304× | 65.94–67.44 | 50.61–56.1 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Check | 37.08 | 37.57 | 0.987× | 36.62–37.79 | 36.8–43.44 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/Validate | 66.87 | 51.94 | 1.287× | 65.74–68.57 | 51.41–58.04 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_false/AllIssues | 66.85 | 52.83 | 1.265× | 65.68–67.55 | 52.51–58.15 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Check | 37.12 | 37.79 | 0.982× | 35.76–37.77 | 37.11–47.71 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/Validate | 71.34 | 76.65 | 0.931× | 70.16–75.36 | 70.35–101.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_false/AllIssues | 72.54 | 75.9 | 0.956× | 71.12–76.03 | 72.6–98.58 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Check | 77.79 | 82.81 | 0.939× | 76.01–81.09 | 76.46–94.59 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_false/Validate | 106.4 | 116.8 | 0.911× | 103.8–113.2 | 106.8–125.8 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_false/AllIssues | 174.6 | 180.2 | 0.969× | 168.4–178.1 | 172.1–191.1 | 48 / 48 | 3 / 3 |
| MapValueCopies/small/3/invalid_true/Check | 23.44 | 24.5 | 0.957× | 23.07–24.78 | 23.78–26.89 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/3/invalid_true/Validate | 111.7 | 118 | 0.947× | 111.1–125.4 | 101.4–135.5 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/3/invalid_true/AllIssues | 165.3 | 146.8 | 1.126× | 162.4–190.1 | 143.2–160.3 | 72 / 72 | 3 / 3 |
| MapValueCopies/boundary/3/invalid_true/Check | 23.47 | 23.69 | 0.991× | 22.56–24.13 | 23.04–24.86 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/3/invalid_true/Validate | 111.1 | 107.3 | 1.035× | 108.2–118 | 102.4–113 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/3/invalid_true/AllIssues | 165.5 | 149.1 | 1.110× | 161.5–182.8 | 145.8–208.4 | 72 / 72 | 3 / 3 |
| MapValueCopies/large/3/invalid_true/Check | 23.41 | 23.64 | 0.990× | 22.78–27.66 | 22.49–41.08 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/3/invalid_true/Validate | 116.5 | 120 | 0.971× | 113–132.2 | 113.6–150.2 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/3/invalid_true/AllIssues | 179.5 | 179.1 | 1.002× | 174.6–202 | 176.8–198.2 | 72 / 72 | 3 / 3 |
| MapValueCopies/large_key_rule/3/invalid_true/Check | 77.35 | 79.75 | 0.970× | 76.46–87.88 | 77.89–80.02 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/3/invalid_true/Validate | 110 | 109.7 | 1.003× | 103.3–119.3 | 107.2–130.1 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/3/invalid_true/AllIssues | 259.3 | 259.9 | 0.998× | 253.3–298.1 | 251.3–307.3 | 120 / 120 | 6 / 6 |
| MapValueCopies/small/8/invalid_false/Check | 46.42 | 46.9 | 0.990× | 45.13–49.35 | 46.46–51.47 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/Validate | 159.1 | 164.9 | 0.965× | 156.3–167.7 | 158.8–244.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_false/AllIssues | 157.3 | 163.1 | 0.964× | 155.7–163.9 | 161.5–171.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Check | 45.2 | 44.47 | 1.016× | 44.52–45.78 | 44.31–46.84 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/Validate | 157.5 | 162 | 0.972× | 156.7–161 | 161–202.2 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_false/AllIssues | 159.3 | 162.9 | 0.978× | 156.3–164.1 | 161.9–182.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Check | 44.65 | 44.75 | 0.998× | 44.13–51.35 | 44.28–46.92 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/Validate | 169.5 | 174.6 | 0.971× | 163.5–182.9 | 163.7–205.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_false/AllIssues | 170.3 | 168.3 | 1.012× | 166.2–191.9 | 163.3–215.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Check | 75.2 | 76.04 | 0.989× | 74.43–83.72 | 72.71–81.78 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_false/Validate | 217 | 211.7 | 1.025× | 204.4–224.1 | 202.2–215.7 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_false/AllIssues | 459.7 | 453.6 | 1.013× | 452.8–592.4 | 442.8–562.3 | 128 / 128 | 8 / 8 |
| MapValueCopies/small/8/invalid_true/Check | 13.6 | 13.71 | 0.992× | 13.48–13.79 | 13.35–18.21 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/8/invalid_true/Validate | 211.8 | 215.2 | 0.984× | 205.7–222.7 | 211.6–337 | 56 / 56 | 2 / 2 |
| MapValueCopies/small/8/invalid_true/AllIssues | 442.6 | 451.4 | 0.981× | 435.1–467.9 | 430.7–586.1 | 192 / 192 | 8 / 8 |
| MapValueCopies/boundary/8/invalid_true/Check | 13.56 | 13.69 | 0.991× | 13.34–13.99 | 13.43–14.53 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/8/invalid_true/Validate | 207.5 | 221.4 | 0.937× | 203–233.1 | 207.3–234.1 | 56 / 56 | 2 / 2 |
| MapValueCopies/boundary/8/invalid_true/AllIssues | 465.6 | 466.4 | 0.998× | 442.8–495.7 | 441.7–479.3 | 192 / 192 | 8 / 8 |
| MapValueCopies/large/8/invalid_true/Check | 13.91 | 13.82 | 1.007× | 13.74–15.85 | 13.3–17.73 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/8/invalid_true/Validate | 226.2 | 225.1 | 1.005× | 217.1–253.3 | 216.7–292.8 | 56 / 56 | 2 / 2 |
| MapValueCopies/large/8/invalid_true/AllIssues | 508.2 | 468.3 | 1.085× | 440.7–1069 | 455–527.5 | 192 / 192 | 8 / 8 |
| MapValueCopies/large_key_rule/8/invalid_true/Check | 75.5 | 73.66 | 1.025× | 72.05–111 | 71.22–75.7 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/8/invalid_true/Validate | 229.6 | 221.4 | 1.037× | 201.1–240.8 | 207.4–237 | 48 / 48 | 2 / 2 |
| MapValueCopies/large_key_rule/8/invalid_true/AllIssues | 723.5 | 674.9 | 1.072× | 668.3–791.6 | 652–767 | 320 / 320 | 16 / 16 |
| MapValueCopies/small/9/invalid_false/Check | 85.72 | 81.68 | 1.049× | 80.09–100.3 | 78.9–86.83 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_false/Validate | 368.3 | 369.7 | 0.996× | 348.6–467 | 353.1–406.1 | 144 / 144 | 1 / 1 |
| MapValueCopies/small/9/invalid_false/AllIssues | 367.4 | 363.2 | 1.012× | 351.4–407.8 | 348.5–396.6 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/Check | 88.15 | 84.28 | 1.046× | 81.87–102.6 | 81.02–88.78 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_false/Validate | 383.6 | 379.5 | 1.011× | 367.2–399.4 | 363.8–408.9 | 144 / 144 | 1 / 1 |
| MapValueCopies/boundary/9/invalid_false/AllIssues | 383.6 | 372.5 | 1.030× | 376–391.6 | 362–416.1 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/Check | 80.88 | 83.69 | 0.966× | 79.39–85.25 | 80.05–85.62 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_false/Validate | 365.7 | 369.2 | 0.991× | 364.2–470 | 357.3–379.3 | 144 / 144 | 1 / 1 |
| MapValueCopies/large/9/invalid_false/AllIssues | 371.9 | 377.2 | 0.986× | 364.7–439.5 | 371.5–384.8 | 144 / 144 | 1 / 1 |
| MapValueCopies/large_key_rule/9/invalid_false/Check | 81.39 | 78.7 | 1.034× | 80.33–97.68 | 78.64–79.45 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_false/Validate | 350.8 | 333.8 | 1.051× | 315.6–373.1 | 319.7–351.4 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_false/AllIssues | 607.9 | 605.4 | 1.004× | 590.6–681.8 | 593.3–642.6 | 288 / 288 | 10 / 10 |
| MapValueCopies/small/9/invalid_true/Check | 23.26 | 23.58 | 0.986× | 22.96–25.1 | 22.73–24.14 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/9/invalid_true/Validate | 364.5 | 365.9 | 0.996× | 350.6–592.5 | 356.1–387 | 200 / 200 | 3 / 3 |
| MapValueCopies/small/9/invalid_true/AllIssues | 623.1 | 629.7 | 0.990× | 601.3–814.1 | 601.4–692.7 | 360 / 360 | 10 / 10 |
| MapValueCopies/boundary/9/invalid_true/Check | 23.68 | 23.23 | 1.019× | 22.64–36.79 | 22.62–25.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/9/invalid_true/Validate | 370.5 | 354 | 1.047× | 346.6–475 | 347.9–395 | 200 / 200 | 3 / 3 |
| MapValueCopies/boundary/9/invalid_true/AllIssues | 626.3 | 615.6 | 1.017× | 609.7–795.7 | 606–659.1 | 360 / 360 | 10 / 10 |
| MapValueCopies/large/9/invalid_true/Check | 24.22 | 23.31 | 1.039× | 22.71–27.39 | 22.64–23.76 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/9/invalid_true/Validate | 364.8 | 356.4 | 1.024× | 332.8–429 | 324.5–393.9 | 200 / 200 | 3 / 3 |
| MapValueCopies/large/9/invalid_true/AllIssues | 626.1 | 651.2 | 0.961× | 604.6–746.7 | 598.8–683 | 360 / 360 | 10 / 10 |
| MapValueCopies/large_key_rule/9/invalid_true/Check | 80.1 | 79.39 | 1.009× | 78.18–88.22 | 78.08–86.25 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/9/invalid_true/Validate | 330.4 | 339.6 | 0.973× | 320.7–899.3 | 313–345.6 | 192 / 192 | 3 / 3 |
| MapValueCopies/large_key_rule/9/invalid_true/AllIssues | 894.3 | 856.5 | 1.044× | 834.5–2222 | 846.5–898.1 | 504 / 504 | 19 / 19 |
| MapValueCopies/small/64/invalid_false/Check | 501.7 | 483.7 | 1.037× | 483.1–658.8 | 472.6–501.3 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_false/Validate | 3365 | 3387 | 0.994× | 3252–5550 | 3293–3439 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/small/64/invalid_false/AllIssues | 3428 | 3398 | 1.009× | 3173–5568 | 3211–3516 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/Check | 486.9 | 478.6 | 1.017× | 462.1–818.6 | 441.9–488 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_false/Validate | 3902 | 3338 | 1.169× | 3124–4914 | 3219–3435 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/boundary/64/invalid_false/AllIssues | 3235 | 3386 | 0.955× | 3140–4554 | 3301–3461 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/Check | 520 | 489.6 | 1.062× | 467.8–786.4 | 475.1–528.4 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_false/Validate | 3577 | 3428 | 1.043× | 3249–5466 | 3355–4366 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large/64/invalid_false/AllIssues | 3354 | 3495 | 0.960× | 3289–24100 | 3217–3649 | 1152 / 1152 | 1 / 1 |
| MapValueCopies/large_key_rule/64/invalid_false/Check | 93.87 | 92.72 | 1.012× | 92.23–539.3 | 88.95–97.08 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_false/Validate | 2824 | 2894 | 0.976× | 2778–6340 | 2851–3952 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_false/AllIssues | 5066 | 5277 | 0.960× | 4936–9210 | 4973–6501 | 2176 / 2176 | 65 / 65 |
| MapValueCopies/small/64/invalid_true/Check | 23.87 | 23.42 | 1.019× | 23.06–33.42 | 22.52–26.49 | 0 / 0 | 0 / 0 |
| MapValueCopies/small/64/invalid_true/Validate | 2846 | 2949 | 0.965× | 2706–3173 | 2882–3589 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/small/64/invalid_true/AllIssues | 5055 | 5226 | 0.967× | 4800–5886 | 4880–8126 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/boundary/64/invalid_true/Check | 24.08 | 23.61 | 1.020× | 23.28–42.92 | 22.74–27.06 | 0 / 0 | 0 / 0 |
| MapValueCopies/boundary/64/invalid_true/Validate | 2919 | 2941 | 0.993× | 2897–4186 | 2679–3571 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/boundary/64/invalid_true/AllIssues | 5425 | 5061 | 1.072× | 4787–7408 | 4972–8759 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large/64/invalid_true/Check | 26.1 | 23.37 | 1.117× | 22.94–31.41 | 22.56–26.84 | 0 / 0 | 0 / 0 |
| MapValueCopies/large/64/invalid_true/Validate | 2946 | 2872 | 1.026× | 2838–5915 | 2779–3392 | 1208 / 1208 | 3 / 3 |
| MapValueCopies/large/64/invalid_true/AllIssues | 5355 | 5426 | 0.987× | 5083–6387 | 5171–5953 | 2688 / 2688 | 65 / 65 |
| MapValueCopies/large_key_rule/64/invalid_true/Check | 94.75 | 91.02 | 1.041× | 91.31–99.3 | 89.51–100.6 | 0 / 0 | 0 / 0 |
| MapValueCopies/large_key_rule/64/invalid_true/Validate | 3017 | 2792 | 1.081× | 2707–3158 | 2763–3018 | 1200 / 1200 | 3 / 3 |
| MapValueCopies/large_key_rule/64/invalid_true/AllIssues | 7045 | 6842 | 1.030× | 6587–16410 | 6708–7225 | 3712 / 3712 | 129 / 129 |

[Raw samples](bench-three-map-values-copies-2026-10-12.txt), [medians](bench-three-map-values-copies-2026-10-12.json), [environment](bench-three-map-values-copies-2026-10-12.environment.json).

## Repeat

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamStructs/TestInterfaceErrValidation/invalid/Check/Velo | 4.901 | 4.856 | 1.009× | 4.825–5.01 | 4.816–5.185 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/invalid/AllIssues/Velo | 135.5 | 136.2 | 0.995× | 131.8–177.3 | 129.7–154.3 | 96 / 96 | 6 / 6 |
| UpstreamStructs/TestInterfaceErrValidation/valid/Check/Velo | 4.507 | 4.488 | 1.004× | 4.443–4.984 | 4.426–4.942 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestInterfaceErrValidation/valid/AllIssues/Velo | 5.32 | 5.325 | 0.999× | 5.204–5.342 | 5.211–5.502 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/Check/Velo | 22.11 | 22.23 | 0.995× | 21.85–23.68 | 22.02–28.08 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 156.1 | 140.5 | 1.111× | 153.7–157.6 | 138.1–177.2 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestKeys/valid/Check/Velo | 82.98 | 82.82 | 1.002× | 80.05–84.8 | 80.96–96.66 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestKeys/valid/AllIssues/Velo | 97.39 | 92.61 | 1.052× | 96.31–107.8 | 90.56–164.8 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/Check/Velo | 29.83 | 29.28 | 1.019× | 28.93–38.57 | 28.93–44.19 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/invalid/AllIssues/Velo | 121.5 | 107.1 | 1.134× | 121.4–125.7 | 105.6–289.3 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/Check/Velo | 58.52 | 68.64 | 0.853× | 56.36–64.49 | 56.44–97.31 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapNestedEmptyStructs/valid/AllIssues/Velo | 77.92 | 67.33 | 1.157× | 77.07–83.38 | 66.33–90.17 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/Check/Velo | 35.18 | 35.42 | 0.993× | 34.74–42.28 | 34.69–45.47 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestMapStructWithKeyAndValueValidation/invalid/AllIssues/Velo | 104.2 | 90.35 | 1.153× | 102–110.6 | 85.36–121.8 | 16 / 16 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/Check/Velo | 52.75 | 52.89 | 0.997× | 52.14–54.77 | 52.05–59.72 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 156.4 | 140.8 | 1.111× | 155–158.4 | 137–204.6 | 32 / 32 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/Check/Velo | 66.04 | 65.38 | 1.010× | 65.49–74.11 | 63.9–66.8 | 0 / 0 | 0 / 0 |
| UpstreamStructs/TestThreeLevelNestedStructs/valid/AllIssues/Velo | 88.39 | 76.11 | 1.161× | 86.68–91.57 | 74.55–76.88 | 0 / 0 | 0 / 0 |

[Raw samples](bench-three-map-values-repeat-2026-10-12.txt), [medians](bench-three-map-values-repeat-2026-10-12.json), [environment](bench-three-map-values-repeat-2026-10-12.environment.json).

## Controls

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapKeyCases/TestKeys:11831:run-1/Check | 1.844 | 1.814 | 1.017× | 1.828–1.862 | 1.811–1.834 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-1/AllIssues | 16.74 | 10.47 | 1.599× | 16.68–17.09 | 10.4–10.56 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/Check | 1.877 | 1.817 | 1.033× | 1.833–2.369 | 1.796–1.851 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-2/AllIssues | 7.032 | 4.963 | 1.417× | 6.983–22.65 | 4.924–5.023 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/Check | 1.841 | 1.808 | 1.018× | 1.812–2.389 | 1.788–1.818 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-3/AllIssues | 2.473 | 2.421 | 1.021× | 2.437–2.557 | 2.384–2.428 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/Check | 1.88 | 1.815 | 1.036× | 1.843–1.934 | 1.807–1.903 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-4/AllIssues | 6.825 | 4.944 | 1.380× | 6.782–6.956 | 4.9–4.988 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/Check | 1.841 | 1.8 | 1.023× | 1.817–1.865 | 1.786–1.811 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-5/AllIssues | 2.464 | 2.414 | 1.021× | 2.443–2.631 | 2.383–2.502 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/Check | 1.848 | 1.831 | 1.009× | 1.816–1.916 | 1.806–1.906 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-6/AllIssues | 6.554 | 6.42 | 1.021× | 6.412–6.627 | 6.341–6.547 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/Check | 1.843 | 1.792 | 1.028× | 1.783–1.879 | 1.777–1.901 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11831:run-7/AllIssues | 2.496 | 2.423 | 1.030× | 2.424–2.832 | 2.354–2.543 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/Check | 77.17 | 75.77 | 1.018× | 75.05–84.91 | 73.79–76.01 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-1/AllIssues | 92.03 | 82.68 | 1.113× | 87.42–104.1 | 80.33–84.68 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/Check | 26.82 | 26.36 | 1.017× | 26.44–29.19 | 25.86–26.53 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-2/AllIssues | 35.01 | 29.71 | 1.178× | 34.71–40.23 | 29.05–32.43 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/Check | 1.86 | 1.842 | 1.010× | 1.833–1.987 | 1.814–1.847 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-3/AllIssues | 1.918 | 1.869 | 1.026× | 1.856–1.966 | 1.861–1.886 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/Check | 26.13 | 26.28 | 0.994× | 25.91–27.81 | 25.96–26.46 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-4/AllIssues | 30.64 | 28.89 | 1.061× | 29.96–31.98 | 28.63–29.51 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/Check | 1.846 | 1.823 | 1.013× | 1.803–1.874 | 1.803–1.834 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-5/AllIssues | 1.881 | 1.893 | 0.994× | 1.842–1.943 | 1.843–1.944 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/Check | 26.34 | 26.27 | 1.003× | 25.87–27.89 | 26.11–26.79 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-6/AllIssues | 28.78 | 28.43 | 1.012× | 27.3–31.25 | 27.92–28.83 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/Check | 1.836 | 1.849 | 0.993× | 1.819–1.908 | 1.801–1.881 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11850:run-7/AllIssues | 1.865 | 1.878 | 0.993× | 1.828–1.9 | 1.861–1.906 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/Check | 24.3 | 24.27 | 1.001× | 23.91–24.6 | 24.01–28.15 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-1/AllIssues | 185.4 | 177.2 | 1.046× | 182.9–191.9 | 171.1–186.2 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11856:run-2/Check | 24.22 | 24.01 | 1.009× | 23.37–24.46 | 23.8–24.74 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-2/AllIssues | 88.93 | 77.22 | 1.152× | 88.56–91.49 | 75.45–90.33 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-3/Check | 1.831 | 1.857 | 0.986× | 1.811–1.858 | 1.841–1.912 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-3/AllIssues | 1.894 | 1.872 | 1.012× | 1.856–2.465 | 1.846–1.963 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/Check | 24.09 | 23.99 | 1.004× | 23.43–46.07 | 23.09–29.42 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-4/AllIssues | 72.8 | 70.05 | 1.039× | 70.38–150.8 | 68.74–71.6 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11856:run-5/Check | 1.867 | 1.878 | 0.994× | 1.818–4.169 | 1.838–1.884 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-5/AllIssues | 1.896 | 1.885 | 1.006× | 1.827–3.531 | 1.847–2.007 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/Check | 26.23 | 26.14 | 1.003× | 25.34–29.9 | 25.32–26.71 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-6/AllIssues | 29.09 | 28.5 | 1.021× | 27.72–32.31 | 27.3–35.01 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/Check | 1.895 | 1.839 | 1.030× | 1.815–1.959 | 1.818–1.905 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11856:run-7/AllIssues | 1.864 | 1.875 | 0.994× | 1.851–2.184 | 1.853–1.917 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/Check | 24.33 | 23.71 | 1.026× | 23.49–30.18 | 23.28–24.96 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-1/AllIssues | 198.1 | 181.6 | 1.091× | 195.4–245.7 | 179.8–193.5 | 40 / 40 | 2 / 2 |
| MapKeyCases/TestKeys:11913:run-2/Check | 24.53 | 24.37 | 1.007× | 24.08–29.98 | 23.5–24.99 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-2/AllIssues | 89.31 | 78.18 | 1.142× | 88.96–125.6 | 75.1–79.53 | 24 / 24 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-3/Check | 1.852 | 1.829 | 1.013× | 1.834–3.109 | 1.816–1.857 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-3/AllIssues | 1.891 | 1.855 | 1.019× | 1.847–2.011 | 1.839–1.98 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/Check | 24.59 | 24.3 | 1.012× | 24.2–25.31 | 23.52–25.52 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-4/AllIssues | 71.52 | 70.5 | 1.014× | 70.42–76.57 | 68.62–72.06 | 16 / 16 | 1 / 1 |
| MapKeyCases/TestKeys:11913:run-5/Check | 1.841 | 1.822 | 1.010× | 1.811–1.864 | 1.812–1.842 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-5/AllIssues | 1.891 | 1.865 | 1.014× | 1.87–1.901 | 1.832–1.883 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/Check | 27.2 | 26.42 | 1.030× | 26.85–27.36 | 26.04–26.96 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-6/AllIssues | 28.89 | 28.8 | 1.003× | 27.87–29.13 | 28.17–29.85 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/Check | 1.86 | 1.82 | 1.022× | 1.784–1.917 | 1.8–2.016 | 0 / 0 | 0 / 0 |
| MapKeyCases/TestKeys:11913:run-7/AllIssues | 1.932 | 1.872 | 1.032× | 1.829–1.939 | 1.857–1.893 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/Check | 3.953 | 4.048 | 0.977× | 3.854–4.211 | 4.005–4.154 | 0 / 0 | 0 / 0 |
| MapSizes/0/valid/AllIssues | 7.095 | 3.463 | 2.049× | 7.027–7.386 | 3.45–3.562 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/Check | 3.947 | 4.135 | 0.955× | 3.82–4.246 | 3.826–4.318 | 0 / 0 | 0 / 0 |
| MapSizes/0/invalid/AllIssues | 7.013 | 3.459 | 2.027× | 6.944–7.334 | 3.438–3.605 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/Check | 28.56 | 28.45 | 1.004× | 27.57–28.94 | 27.57–29.04 | 0 / 0 | 0 / 0 |
| MapSizes/1/valid/AllIssues | 36.87 | 32.01 | 1.152× | 35.97–37.63 | 31.21–33.99 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/Check | 25.07 | 24.22 | 1.035× | 24.11–25.32 | 23.79–25.63 | 0 / 0 | 0 / 0 |
| MapSizes/1/invalid/AllIssues | 68.99 | 60.46 | 1.141× | 67.51–72.05 | 58.66–61.17 | 16 / 16 | 1 / 1 |
| MapSizes/2/valid/Check | 33.23 | 33.85 | 0.982× | 33.01–33.9 | 32.57–34.47 | 0 / 0 | 0 / 0 |
| MapSizes/2/valid/AllIssues | 51.35 | 41.67 | 1.232× | 50.49–51.97 | 41.31–43.45 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/Check | 24.72 | 24.73 | 1.000× | 23.51–25.26 | 23.63–25.27 | 0 / 0 | 0 / 0 |
| MapSizes/2/invalid/AllIssues | 108.3 | 96.7 | 1.120× | 107.4–110.8 | 94.82–101.9 | 32 / 32 | 2 / 2 |
| MapSizes/3/valid/Check | 37.74 | 38.1 | 0.991× | 37.17–38.58 | 36.82–39.35 | 0 / 0 | 0 / 0 |
| MapSizes/3/valid/AllIssues | 68.83 | 52.67 | 1.307× | 68.32–70.01 | 52.54–53.39 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/Check | 23.67 | 23.32 | 1.015× | 23.05–24.54 | 23.15–24.08 | 0 / 0 | 0 / 0 |
| MapSizes/3/invalid/AllIssues | 157.6 | 134.1 | 1.175× | 155–162.6 | 131.8–138.6 | 48 / 48 | 3 / 3 |
| MapSizes/8/valid/Check | 48.97 | 49.28 | 0.994× | 47.78–49.9 | 47.03–49.62 | 0 / 0 | 0 / 0 |
| MapSizes/8/valid/AllIssues | 164.2 | 174.4 | 0.942× | 162.2–169 | 168.1–177.2 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/Check | 13.59 | 13.5 | 1.007× | 13.45–14.55 | 13.4–14.1 | 0 / 0 | 0 / 0 |
| MapSizes/8/invalid/AllIssues | 433.2 | 432.3 | 1.002× | 418.4–445.1 | 420.1–451.8 | 128 / 128 | 8 / 8 |
| MapSizes/9/valid/Check | 89.71 | 89.05 | 1.007× | 87.08–92.93 | 81.85–92.36 | 0 / 0 | 0 / 0 |
| MapSizes/9/valid/AllIssues | 381.9 | 387.7 | 0.985× | 367.2–410.7 | 358.8–401.6 | 144 / 144 | 1 / 1 |
| MapSizes/9/invalid/Check | 24.07 | 23.27 | 1.034× | 23.61–24.58 | 22.85–23.54 | 0 / 0 | 0 / 0 |
| MapSizes/9/invalid/AllIssues | 597.2 | 598.7 | 0.997× | 576–615.8 | 585.1–615.3 | 288 / 288 | 10 / 10 |
| MapSizes/64/valid/Check | 501.6 | 501.6 | 1.000× | 493–517.3 | 470.9–507.5 | 0 / 0 | 0 / 0 |
| MapSizes/64/valid/AllIssues | 3419 | 3340 | 1.024× | 3297–3720 | 3277–3472 | 1152 / 1152 | 1 / 1 |
| MapSizes/64/invalid/Check | 23.53 | 23.13 | 1.017× | 23–24.43 | 22.58–23.83 | 0 / 0 | 0 / 0 |
| MapSizes/64/invalid/AllIssues | 5006 | 4964 | 1.008× | 4875–5254 | 4848–5195 | 2176 / 2176 | 65 / 65 |
| MapSizes/1024/valid/Check | 8050 | 8052 | 1.000× | 7931–8691 | 7950–8626 | 0 / 0 | 0 / 0 |
| MapSizes/1024/valid/AllIssues | 89756 | 91526 | 0.981× | 88134–90977 | 90579–93191 | 18432 / 18432 | 1 / 1 |
| MapSizes/1024/invalid/Check | 23.96 | 23.92 | 1.002× | 23.72–24.41 | 23.73–24.2 | 0 / 0 | 0 / 0 |
| MapSizes/1024/invalid/AllIssues | 114794 | 116104 | 0.989× | 113260–120892 | 114087–119174 | 34816 / 34816 | 1025 / 1025 |
| MapPathKeys/empty/Check | 23.93 | 23.79 | 1.006× | 23.65–24.11 | 23.41–25 | 0 / 0 | 0 / 0 |
| MapPathKeys/empty/AllIssues | 41.86 | 36.16 | 1.158× | 41.08–42.13 | 36.01–37.77 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/Check | 24.7 | 24.53 | 1.007× | 23.69–25.22 | 24.09–25.98 | 0 / 0 | 0 / 0 |
| MapPathKeys/plain/AllIssues | 72.6 | 60.66 | 1.197× | 68.38–74.39 | 60.07–65.27 | 16 / 16 | 1 / 1 |
| MapPathKeys/slash/Check | 24.62 | 24.83 | 0.992× | 23.76–25.69 | 24.35–28.79 | 0 / 0 | 0 / 0 |
| MapPathKeys/slash/AllIssues | 99.98 | 90.42 | 1.106× | 96.36–100.9 | 89.22–112.4 | 24 / 24 | 2 / 2 |
| MapPathKeys/tilde/Check | 24.12 | 23.63 | 1.021× | 23.36–24.26 | 23.18–24.8 | 0 / 0 | 0 / 0 |
| MapPathKeys/tilde/AllIssues | 99.34 | 91.68 | 1.084× | 97.82–138.7 | 90.62–97.09 | 24 / 24 | 2 / 2 |
| MapPathKeys/both/Check | 25.41 | 25.42 | 1.000× | 25.25–29.76 | 25.1–27.6 | 0 / 0 | 0 / 0 |
| MapPathKeys/both/AllIssues | 97.19 | 91.57 | 1.061× | 96.08–100.1 | 90.96–97.86 | 40 / 40 | 2 / 2 |
| MapPathKeys/unicode/Check | 28.18 | 27.86 | 1.011× | 27.16–29.66 | 26.4–28.93 | 0 / 0 | 0 / 0 |
| MapPathKeys/unicode/AllIssues | 103 | 96.03 | 1.073× | 100.8–104.9 | 95.37–102.2 | 24 / 24 | 2 / 2 |
| MapPathKeys/invalid_utf8/Check | 25.69 | 25.61 | 1.003× | 25.33–26.65 | 25.08–28.52 | 0 / 0 | 0 / 0 |
| MapPathKeys/invalid_utf8/AllIssues | 103.7 | 95.7 | 1.084× | 102.9–104.2 | 94.1–102.7 | 24 / 24 | 2 / 2 |
| MapPathKeys/long/Check | 212 | 214.3 | 0.989× | 210.8–217.2 | 211.4–223 | 0 / 0 | 0 / 0 |
| MapPathKeys/long/AllIssues | 403.6 | 396.8 | 1.017× | 400.7–441.8 | 390.9–415.4 | 704 / 704 | 1 / 1 |
| MapPathKeys/long_escaped/Check | 145.2 | 144.8 | 1.003× | 142.2–165.5 | 143–148.4 | 0 / 0 | 0 / 0 |
| MapPathKeys/long_escaped/AllIssues | 1348 | 1355 | 0.995× | 1271–1494 | 1299–1360 | 1984 / 1984 | 3 / 3 |

[Raw samples](bench-three-map-values-controls-2026-10-12.txt), [medians](bench-three-map-values-controls-2026-10-12.json), [environment](bench-three-map-values-controls-2026-10-12.environment.json).

## Maps

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| UpstreamMaps/dive/invalid/Check/Velo | 33.59 | 33.38 | 1.006× | 32.62–34.12 | 32.7–33.91 | 0 / 0 | 0 / 0 |
| UpstreamMaps/dive/invalid/AllIssues/Velo | 89.7 | 83.76 | 1.071× | 86.83–92.24 | 80.96–87.96 | 16 / 16 | 0 / 0 |
| UpstreamMaps/dive/valid/Check/Velo | 36.61 | 36.89 | 0.992× | 36.19–37.68 | 35.34–93.2 | 0 / 0 | 0 / 0 |
| UpstreamMaps/dive/valid/AllIssues/Velo | 49.08 | 42.62 | 1.152× | 48.14–50.04 | 41.36–102.3 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/invalid/Check/Velo | 17.53 | 17.22 | 1.018× | 17.04–18.46 | 16.79–18.54 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/invalid/AllIssues/Velo | 50.41 | 46.11 | 1.093× | 50.21–53.15 | 45.58–50.53 | 8 / 8 | 0 / 0 |
| UpstreamMaps/gt/valid/Check/Velo | 13.13 | 13.19 | 0.995× | 13.02–13.38 | 12.93–14.71 | 0 / 0 | 0 / 0 |
| UpstreamMaps/gt/valid/AllIssues/Velo | 15.6 | 15.77 | 0.989× | 15.55–15.77 | 15.15–16.38 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/invalid/Check/Velo | 13.76 | 13.81 | 0.996× | 13.48–14.01 | 13.38–14.38 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/invalid/AllIssues/Velo | 32 | 30.19 | 1.060× | 31.56–33.88 | 29.49–30.91 | 2 / 2 | 0 / 0 |
| UpstreamMaps/len/valid/Check/Velo | 4.733 | 4.806 | 0.985× | 4.713–5.01 | 4.692–5.437 | 0 / 0 | 0 / 0 |
| UpstreamMaps/len/valid/AllIssues/Velo | 5.937 | 5.966 | 0.995× | 5.845–6.469 | 5.887–6.042 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/invalid/Check/Velo | 4.917 | 4.844 | 1.015× | 4.838–5.018 | 4.726–4.882 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/invalid/AllIssues/Velo | 6.89 | 6.794 | 1.014× | 6.773–7.398 | 6.473–6.962 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/valid/Check/Velo | 4.874 | 4.881 | 0.999× | 4.811–5.066 | 4.831–4.995 | 0 / 0 | 0 / 0 |
| UpstreamMaps/min/valid/AllIssues/Velo | 5.948 | 5.911 | 1.006× | 5.864–6.148 | 5.879–6.137 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/invalid/Check/Velo | 23.7 | 23.14 | 1.024× | 23.21–24.35 | 22.22–24.44 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/invalid/AllIssues/Velo | 61.8 | 55.94 | 1.105× | 60.09–64.05 | 52.74–61.99 | 10 / 10 | 0 / 0 |
| UpstreamMaps/required/valid/Check/Velo | 4.75 | 4.708 | 1.009× | 4.65–4.852 | 4.629–4.831 | 0 / 0 | 0 / 0 |
| UpstreamMaps/required/valid/AllIssues/Velo | 5.859 | 5.82 | 1.007× | 5.821–6.057 | 5.784–6.208 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/invalid/Check/Velo | 38.16 | 38 | 1.004× | 38.08–40.04 | 37.47–38.69 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/invalid/AllIssues/Velo | 40.43 | 40.24 | 1.005× | 39.57–42.58 | 39.79–41.2 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/valid/Check/Velo | 34.92 | 34.68 | 1.007× | 34.61–37.76 | 34.62–36.6 | 0 / 0 | 0 / 0 |
| UpstreamMaps/unique/valid/AllIssues/Velo | 36.47 | 36.97 | 0.986× | 36.46–36.7 | 35.49–38.78 | 0 / 0 | 0 / 0 |

[Raw samples](bench-three-map-values-maps-2026-10-12.txt), [medians](bench-three-map-values-maps-2026-10-12.json), [environment](bench-three-map-values-maps-2026-10-12.environment.json).

## Focus

| Input | Before ns | After ns | Before / after | Before range | After range | Bytes before / after | Allocations before / after |
|---|---:|---:|---:|---|---|---:|---:|
| MapValueCopies/large_key_rule/2/invalid_true/AllIssues | 183.7 | 184.3 | 0.997× | 180.4–193.6 | 177.9–187.9 | 80 / 80 | 4 / 4 |
| UpstreamStructs/TestKeys/invalid/AllIssues/Velo | 153.5 | 139 | 1.104× | 150.5–164.2 | 137.7–142.5 | 26 / 26 | 1 / 1 |
| UpstreamStructs/TestThreeLevelNestedStructs/invalid/AllIssues/Velo | 158.4 | 142.9 | 1.108× | 154.6–162 | 139.2–147.8 | 32 / 32 | 1 / 1 |

[Raw samples](bench-three-map-values-focus-2026-10-12.txt), [medians](bench-three-map-values-focus-2026-10-12.json), [environment](bench-three-map-values-focus-2026-10-12.environment.json).
