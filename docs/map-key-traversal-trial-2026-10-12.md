# Rejected map key iteration trial

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `2a3cc45`. The candidate is `14ded43`. Revert `f7f5fde` restores the baseline Go source.

The current full matrix puts invalid complete `TestKeys/AllIssues` first at 158.7 ns. Invalid complete `TestThreeLevelNestedStructs/AllIssues` is 155.5 ns. Profiles identify key iteration in both cases. Iterator next has cumulative costs of 24.66% and 19.13%. Iterator initialization has cumulative costs of 10.05% and 6.78%. The profile system calls account for 17.81% and 21.55%. These profiles selected the trial; they are not speedup evidence.

The candidate replaced `range maps.Keys(m)` with `range m` while collecting diagnostic keys. It kept the same eight-key stack buffer, large-map slice, sorting, key validation, and value lookup. It removed the generated `maps` imports. The change had two fewer Go source lines.

The Go guidance describes key iterators for direct processing when a slice is not needed. This generator must collect a scratch slice for sorted processing. The trial tested direct collection into that slice. It did not show a clear gain in the slowest cases, so the existing iterator code remains.

## Result

Five serial samples per binary, with alternating before/after order and GOMAXPROCS=1. Struct and map groups use 500ms samples. Individual inputs, sizes, and key paths use 100ms samples. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

Invalid complete `TestKeys` moves from 161.3 to 158.6 ns. Invalid complete `TestThreeLevelNestedStructs` moves from 158.2 to 162.0 ns. Both ranges overlap. All 18 complete struct pairs and all 24 standalone map pairs have overlapping ranges. The trial did not speed up the target workloads enough to retain it.

Two tiny Check inputs and the empty-map size controls have faster medians with nonoverlapping ranges. Two tiny AllIssues inputs have slower medians with nonoverlapping ranges. All rows remain below. Allocation counts are unchanged.

### Complete structs

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/Check | 4.964 | 4.912 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 132.600 | 134.000 | 0.99× | 96 / 96 | 6 / 6 | True |
| TestInterfaceErrValidation/valid/Check | 4.473 | 4.535 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.260 | 5.285 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.760 | 21.880 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 161.300 | 158.600 | 1.02× | 26 / 26 | 1 / 1 | True |
| TestKeys/valid/Check | 80.880 | 80.820 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 101.700 | 102.900 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/Check | 29.700 | 29.570 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/AllIssues | 124.200 | 125.200 | 0.99× | 16 / 16 | 1 / 1 | True |
| TestMapNestedEmptyStructs/valid/Check | 57.740 | 56.900 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/valid/AllIssues | 83.450 | 83.650 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.080 | 35.360 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 105.600 | 105.400 | 1.00× | 16 / 16 | 1 / 1 | True |
| TestThreeLevelNestedStructs/invalid/Check | 53.110 | 52.280 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 158.200 | 162.000 | 0.98× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 64.670 | 64.480 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 94.000 | 94.590 | 0.99× | 0 / 0 | 0 / 0 | True |

### Map groups

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 32.780 | 32.920 | 1.00× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 94.030 | 94.880 | 0.99× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.410 | 36.220 | 1.01× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 50.310 | 51.100 | 0.98× | 0 / 0 | 0 / 0 | True |
| gt/invalid/Check | 17.000 | 17.160 | 0.99× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 51.320 | 52.460 | 0.98× | 8 / 8 | 0 / 0 | True |
| gt/valid/Check | 13.060 | 13.090 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.900 | 15.910 | 1.00× | 0 / 0 | 0 / 0 | True |
| len/invalid/Check | 13.530 | 13.630 | 0.99× | 0 / 0 | 0 / 0 | True |
| len/invalid/AllIssues | 31.470 | 31.170 | 1.01× | 2 / 2 | 0 / 0 | True |
| len/valid/Check | 4.753 | 4.784 | 0.99× | 0 / 0 | 0 / 0 | True |
| len/valid/AllIssues | 5.858 | 5.859 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/invalid/Check | 4.785 | 4.749 | 1.01× | 0 / 0 | 0 / 0 | True |
| min/invalid/AllIssues | 6.640 | 6.708 | 0.99× | 0 / 0 | 0 / 0 | True |
| min/valid/Check | 4.784 | 4.836 | 0.99× | 0 / 0 | 0 / 0 | True |
| min/valid/AllIssues | 5.837 | 5.799 | 1.01× | 0 / 0 | 0 / 0 | True |
| required/invalid/Check | 22.670 | 23.060 | 0.98× | 0 / 0 | 0 / 0 | True |
| required/invalid/AllIssues | 62.470 | 62.070 | 1.01× | 10 / 10 | 0 / 0 | True |
| required/valid/Check | 4.686 | 4.651 | 1.01× | 0 / 0 | 0 / 0 | True |
| required/valid/AllIssues | 5.825 | 5.781 | 1.01× | 0 / 0 | 0 / 0 | True |
| unique/invalid/Check | 37.960 | 37.470 | 1.01× | 0 / 0 | 0 / 0 | True |
| unique/invalid/AllIssues | 40.420 | 39.830 | 1.01× | 0 / 0 | 0 / 0 | True |
| unique/valid/Check | 35.000 | 34.350 | 1.02× | 0 / 0 | 0 / 0 | True |
| unique/valid/AllIssues | 36.550 | 35.810 | 1.02× | 0 / 0 | 0 / 0 | True |

### All imported TestKeys inputs

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestKeys:11831:run-1/Check | 1.806 | 1.811 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-1/AllIssues | 20.910 | 21.030 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/Check | 1.800 | 1.855 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/AllIssues | 8.366 | 9.105 | 0.92× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-3/Check | 1.839 | 1.801 | 1.02× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-3/AllIssues | 2.398 | 2.435 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/Check | 1.824 | 1.812 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/AllIssues | 7.831 | 7.768 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/Check | 1.889 | 1.811 | 1.04× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/AllIssues | 2.409 | 2.479 | 0.97× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-6/Check | 1.800 | 1.795 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/AllIssues | 7.587 | 7.672 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-7/Check | 1.847 | 1.776 | 1.04× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-7/AllIssues | 2.441 | 2.437 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/Check | 75.630 | 75.750 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/AllIssues | 94.100 | 93.140 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/Check | 26.360 | 26.360 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/AllIssues | 36.790 | 36.800 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/Check | 1.792 | 1.823 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/AllIssues | 1.855 | 1.873 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/Check | 25.820 | 26.240 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/AllIssues | 32.470 | 31.860 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/Check | 1.818 | 1.835 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/AllIssues | 1.844 | 1.871 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/Check | 25.710 | 26.460 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/AllIssues | 29.400 | 30.060 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-7/Check | 1.814 | 1.840 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-7/AllIssues | 1.856 | 1.879 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/Check | 23.910 | 24.100 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/AllIssues | 193.500 | 192.900 | 1.00× | 40 / 40 | 2 / 2 | True |
| TestKeys:11856:run-2/Check | 23.910 | 23.950 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-2/AllIssues | 91.300 | 90.690 | 1.01× | 24 / 24 | 1 / 1 | True |
| TestKeys:11856:run-3/Check | 1.792 | 1.816 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-3/AllIssues | 1.862 | 1.864 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/Check | 23.810 | 23.680 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/AllIssues | 72.930 | 70.690 | 1.03× | 16 / 16 | 1 / 1 | True |
| TestKeys:11856:run-5/Check | 1.837 | 1.797 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-5/AllIssues | 1.849 | 1.851 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/Check | 25.750 | 25.820 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/AllIssues | 29.190 | 29.300 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/Check | 1.791 | 1.779 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/AllIssues | 1.857 | 1.837 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/Check | 23.880 | 24.250 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/AllIssues | 200.200 | 197.400 | 1.01× | 40 / 40 | 2 / 2 | True |
| TestKeys:11913:run-2/Check | 23.910 | 23.670 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-2/AllIssues | 89.730 | 89.350 | 1.00× | 24 / 24 | 1 / 1 | True |
| TestKeys:11913:run-3/Check | 1.809 | 1.814 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-3/AllIssues | 1.867 | 1.855 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/Check | 24.330 | 24.060 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/AllIssues | 72.800 | 72.050 | 1.01× | 16 / 16 | 1 / 1 | True |
| TestKeys:11913:run-5/Check | 1.828 | 1.812 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-5/AllIssues | 1.894 | 1.860 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/Check | 26.060 | 26.480 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/AllIssues | 29.530 | 29.430 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/Check | 1.807 | 1.815 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/AllIssues | 1.873 | 1.844 | 1.02× | 0 / 0 | 0 / 0 | True |

### Map sizes

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0/valid/Check | 3.965 | 3.898 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0/valid/AllIssues | 8.540 | 7.834 | 1.09× | 0 / 0 | 0 / 0 | False |
| 0/invalid/Check | 3.990 | 3.851 | 1.04× | 0 / 0 | 0 / 0 | True |
| 0/invalid/AllIssues | 8.550 | 7.817 | 1.09× | 0 / 0 | 0 / 0 | False |
| 1/valid/Check | 27.870 | 27.870 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1/valid/AllIssues | 38.120 | 38.130 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1/invalid/Check | 24.050 | 24.130 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1/invalid/AllIssues | 68.690 | 68.050 | 1.01× | 16 / 16 | 1 / 1 | True |
| 8/valid/Check | 49.680 | 48.420 | 1.03× | 0 / 0 | 0 / 0 | True |
| 8/valid/AllIssues | 160.300 | 161.800 | 0.99× | 0 / 0 | 0 / 0 | True |
| 8/invalid/Check | 13.570 | 13.530 | 1.00× | 0 / 0 | 0 / 0 | True |
| 8/invalid/AllIssues | 419.900 | 422.400 | 0.99× | 128 / 128 | 8 / 8 | True |
| 9/valid/Check | 89.140 | 87.150 | 1.02× | 0 / 0 | 0 / 0 | True |
| 9/valid/AllIssues | 371.200 | 378.000 | 0.98× | 144 / 144 | 1 / 1 | True |
| 9/invalid/Check | 23.600 | 23.770 | 0.99× | 0 / 0 | 0 / 0 | True |
| 9/invalid/AllIssues | 589.000 | 585.500 | 1.01× | 288 / 288 | 10 / 10 | True |
| 64/valid/Check | 513.900 | 495.000 | 1.04× | 0 / 0 | 0 / 0 | True |
| 64/valid/AllIssues | 3402.000 | 3364.000 | 1.01× | 1152 / 1152 | 1 / 1 | True |
| 64/invalid/Check | 24.060 | 23.440 | 1.03× | 0 / 0 | 0 / 0 | True |
| 64/invalid/AllIssues | 4910.000 | 4911.000 | 1.00× | 2176 / 2176 | 65 / 65 | True |
| 1024/valid/Check | 8058.000 | 8009.000 | 1.01× | 0 / 0 | 0 / 0 | True |
| 1024/valid/AllIssues | 89121.000 | 89711.000 | 0.99× | 18432 / 18432 | 1 / 1 | True |
| 1024/invalid/Check | 24.320 | 24.110 | 1.01× | 0 / 0 | 0 / 0 | True |
| 1024/invalid/AllIssues | 116040.000 | 114385.000 | 1.01× | 34816 / 34816 | 1025 / 1025 | True |

### Key paths

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| empty/Check | 23.370 | 23.450 | 1.00× | 0 / 0 | 0 / 0 | True |
| empty/AllIssues | 42.980 | 43.040 | 1.00× | 0 / 0 | 0 / 0 | True |
| plain/Check | 25.060 | 25.430 | 0.99× | 0 / 0 | 0 / 0 | True |
| plain/AllIssues | 68.560 | 69.190 | 0.99× | 16 / 16 | 1 / 1 | True |
| slash/Check | 24.130 | 24.100 | 1.00× | 0 / 0 | 0 / 0 | True |
| slash/AllIssues | 100.400 | 99.620 | 1.01× | 24 / 24 | 2 / 2 | True |
| tilde/Check | 24.180 | 23.990 | 1.01× | 0 / 0 | 0 / 0 | True |
| tilde/AllIssues | 101.000 | 99.370 | 1.02× | 24 / 24 | 2 / 2 | True |
| both/Check | 24.900 | 24.860 | 1.00× | 0 / 0 | 0 / 0 | True |
| both/AllIssues | 97.900 | 95.590 | 1.02× | 40 / 40 | 2 / 2 | True |
| unicode/Check | 27.580 | 28.130 | 0.98× | 0 / 0 | 0 / 0 | True |
| unicode/AllIssues | 103.100 | 102.400 | 1.01× | 24 / 24 | 2 / 2 | True |
| invalid_utf8/Check | 25.080 | 25.090 | 1.00× | 0 / 0 | 0 / 0 | True |
| invalid_utf8/AllIssues | 104.300 | 102.700 | 1.02× | 24 / 24 | 2 / 2 | True |
| long/Check | 209.700 | 210.100 | 1.00× | 0 / 0 | 0 / 0 | True |
| long/AllIssues | 397.500 | 398.100 | 1.00× | 704 / 704 | 1 / 1 | True |
| long_escaped/Check | 143.700 | 143.000 | 1.00× | 0 / 0 | 0 / 0 | True |
| long_escaped/AllIssues | 1232.000 | 1252.000 | 0.98× | 1984 / 1984 | 3 / 3 | True |

## Checks and retained evidence

The candidate passed normal tests, race tests, and vet in all four modules. Generation and importer checks passed. Fuzzing ran 213,213 mode inputs, 353,552 map inputs, and 330,952 time inputs, with no mismatch. All 1,685 case records match the prior report. The known 22 acceptance and four issue-list differences remain. Runtime coverage remains 661 of 678 statements, or 97.49%.

Correctness and fuzzing finished before timing started. All five timing source-hash sets match committed candidate `14ded43`. Both binaries share the benchmark source. The baseline overlays the prior generated validators. Raw logs, summaries, and hashes are `bench-map-key-traversal-{structs,maps,cases,sizes,keys}-2026-10-12.{txt,json,environment.json}`. These contain 1,400 samples and 280 medians for 140 paired input groups.

The profiles are [map key errors](map-key-traversal-keys-profile-before-2026-10-12.txt) and [nested maps](map-key-traversal-nested-profile-before-2026-10-12.txt). The [overlay record](map-key-traversal-overlay-2026-10-12.json) seals the baseline generated source.

After the revert, every tracked Go file matches `2a3cc45` exactly. Every Go source hash in the published full matrix also matches. The [coverage and speed matrix](upstream-matrix.md) remains current. A new full timing run is unnecessary for this rejected change.
