# Small map ordering

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The accepted baseline is `2a3cc45`. The first one-key guard is `4d04ce8`. The final generator change is `800a083`.

The preceding full matrix puts invalid complete `TestKeys/AllIssues` first at 158.7 ns and invalid complete `TestThreeLevelNestedStructs/AllIssues` second at 155.5 ns. The saved key and nested map profiles show sorting among their costs. The imported targets contain maps with one or two keys. These workloads selected the change. Profiles do not prove a speed gain.

The generator now skips sorting for zero or one key. For two string or integer keys, it compares and swaps the pair directly. Larger maps keep `slices.Sort`. Boolean keys keep the existing false-first `slices.SortFunc`, with the zero-key and one-key calls skipped. Key collection, the eight-key buffer, value lookup, path formatting, and direct Check traversal keep their prior behavior. This adds four generator source lines and no runtime helper. Generated files were regenerated.

## Results

Five serial samples per binary, with alternating before/after order and GOMAXPROCS=1. Complete structs, selected map groups, and the incremental comparison use 500ms samples. The invalid target repeat uses 1s samples. Individual inputs, sizes, and key forms use 100ms samples. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

The first one-key guard moves invalid complete Keys from 158.3 to 155.3 ns and nested maps from 160.3 to 159.2 ns. Both ranges overlap. It shows a clear gain for the valid empty-struct map case. The final change also handles ordered two-key maps. All first-step rows remain below.

The first final-code measurement moves invalid Keys from 160.5 to 154.4 ns and nested maps from 160.8 to 155.1 ns. These ranges also overlap. The longer repeat moves Keys from 155.2 to 149.6 ns, or 1.037×, and nested maps from 158.1 to 153.3 ns, or 1.031×. The repeat ranges do not overlap. The incremental comparison against the one-key guard shows a clear gain for valid nested maps. Its invalid target ranges overlap.

Valid complete Keys and valid complete nested maps improve by 1.05× with nonoverlapping ranges in the final-code measurements. Ten individual imported AllIssues inputs improve by 1.06–1.29× with nonoverlapping ranges. Selected valid dive and gt groups also improve. The empty map, one-entry valid map, two-entry valid map, and empty-key controls have faster medians with nonoverlapping ranges.

No paired control has a slower median with nonoverlapping ranges. Reported allocation counts and bytes per operation are unchanged in every row. Three-entry fallback maps, the eight-key buffer boundary, heap-key buffers at nine entries, larger maps through 1,024 entries, long keys, escaped keys, Unicode, and invalid UTF-8 remain in the data.

## Correctness and coverage

All four modules pass generation, normal tests, race checks, and vet. The upstream importer and deterministic generation checks pass. Baseline, one-key guard, and final native binaries pass the upstream unit checks. Final mode, map, and time fuzz runs pass with 314,755, 350,651, and 324,055 executions. See the [check output](small-map-sort-checks-2026-10-12.txt).

All 1,685 imported case records match the accepted report exactly. There are still 22 acceptance differences and four issue-list differences. Runtime statement coverage stays 661 of 678 statements, or 97.49%. The generator and generated models are outside this runtime coverage percentage.

## Build evidence

The baseline overlays the accepted runtime path and all six generated sources. The incremental baseline overlays the one-key guard sources. Final comparisons use the same size benchmark harness, including two-entry and three-entry maps. Each environment file records binary hashes, full candidate Go source hashes, duration, and order. See the [overlay evidence](small-map-sort-overlay-evidence-2026-10-12.json).

The [full matrix](upstream-matrix.md) is refreshed from final source. It contains 7,680 raw samples and 1,536 five-sample medians. All 371 same-input groups retain their case IDs. Every full-matrix and paired candidate source hash matches. The slowest current complete case is invalid `TestThreeLevelNestedStructs/AllIssues` at 154.6 ns; invalid Keys is 151.9 ns. These full-run timings are a separate snapshot. Use the paired repeat above for the speedup claim. Paired evidence contains 196 groups, 392 medians, and 1,960 raw samples, including the first one-key guard. Each median has five samples.

### Initial one-key guard

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/Check | 4.936 | 4.809 | 1.03× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 135.800 | 138.400 | 0.98× | 96 / 96 | 6 / 6 | True |
| TestInterfaceErrValidation/valid/Check | 4.501 | 4.493 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.242 | 5.270 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.760 | 21.800 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 158.300 | 155.300 | 1.02× | 26 / 26 | 1 / 1 | True |
| TestKeys/valid/Check | 80.950 | 80.890 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 101.600 | 96.700 | 1.05× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/Check | 29.570 | 29.060 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/AllIssues | 123.600 | 120.500 | 1.03× | 16 / 16 | 1 / 1 | True |
| TestMapNestedEmptyStructs/valid/Check | 57.870 | 57.620 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/valid/AllIssues | 82.990 | 76.690 | 1.08× | 0 / 0 | 0 / 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.270 | 35.360 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 103.700 | 105.400 | 0.98× | 16 / 16 | 1 / 1 | True |
| TestThreeLevelNestedStructs/invalid/Check | 52.800 | 52.380 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 160.300 | 159.200 | 1.01× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 64.060 | 64.740 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 93.610 | 91.440 | 1.02× | 0 / 0 | 0 / 0 | True |

[Initial one-key guard raw samples](bench-small-map-sort-structs-2026-10-12.txt) · [medians](bench-small-map-sort-structs-2026-10-12.json) · [environment](bench-small-map-sort-structs-2026-10-12.environment.json)

### Final complete structs

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/Check | 4.862 | 4.875 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 133.400 | 132.600 | 1.01× | 96 / 96 | 6 / 6 | True |
| TestInterfaceErrValidation/valid/Check | 4.483 | 4.522 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.257 | 5.282 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.670 | 21.790 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 160.500 | 154.400 | 1.04× | 26 / 26 | 1 / 1 | True |
| TestKeys/valid/Check | 80.130 | 80.920 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 101.800 | 97.000 | 1.05× | 0 / 0 | 0 / 0 | False |
| TestMapNestedEmptyStructs/invalid/Check | 29.120 | 28.880 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/AllIssues | 124.900 | 120.500 | 1.04× | 16 / 16 | 1 / 1 | True |
| TestMapNestedEmptyStructs/valid/Check | 57.160 | 57.500 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/valid/AllIssues | 83.170 | 76.970 | 1.08× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.190 | 35.120 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 104.900 | 103.500 | 1.01× | 16 / 16 | 1 / 1 | True |
| TestThreeLevelNestedStructs/invalid/Check | 53.400 | 51.960 | 1.03× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 160.800 | 155.100 | 1.04× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 64.950 | 64.080 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 93.450 | 88.800 | 1.05× | 0 / 0 | 0 / 0 | False |

[Final complete structs raw samples](bench-small-map-sort-pair-structs-2026-10-12.txt) · [medians](bench-small-map-sort-pair-structs-2026-10-12.json) · [environment](bench-small-map-sort-pair-structs-2026-10-12.environment.json)

### Longer invalid target repeat

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 155.200 | 149.600 | 1.04× | 26 / 26 | 1 / 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 158.100 | 153.300 | 1.03× | 32 / 32 | 1 / 1 | False |

[Longer invalid target repeat raw samples](bench-small-map-sort-pair-repeat-2026-10-12.txt) · [medians](bench-small-map-sort-pair-repeat-2026-10-12.json) · [environment](bench-small-map-sort-pair-repeat-2026-10-12.environment.json)

### One-key guard versus final ordering

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 153.700 | 151.200 | 1.02× | 26 / 26 | 1 / 1 | True |
| TestKeys/valid/AllIssues | 96.700 | 96.380 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 157.300 | 152.400 | 1.03× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 91.510 | 88.650 | 1.03× | 0 / 0 | 0 / 0 | False |

[One-key guard versus final ordering raw samples](bench-small-map-sort-pair-incremental-2026-10-12.txt) · [medians](bench-small-map-sort-pair-incremental-2026-10-12.json) · [environment](bench-small-map-sort-pair-incremental-2026-10-12.environment.json)

### Selected standalone map groups

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 33.250 | 32.690 | 1.02× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 93.810 | 90.890 | 1.03× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.240 | 35.790 | 1.01× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 50.870 | 48.540 | 1.05× | 0 / 0 | 0 / 0 | False |
| gt/invalid/Check | 17.160 | 16.910 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 51.770 | 49.740 | 1.04× | 8 / 8 | 0 / 0 | True |
| gt/valid/Check | 13.020 | 12.910 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.970 | 15.500 | 1.03× | 0 / 0 | 0 / 0 | False |
| gte/invalid/Check | 4.715 | 4.662 | 1.01× | 0 / 0 | 0 / 0 | True |
| gte/invalid/AllIssues | 6.540 | 6.468 | 1.01× | 0 / 0 | 0 / 0 | True |
| gte/valid/Check | 4.683 | 4.686 | 1.00× | 0 / 0 | 0 / 0 | True |
| gte/valid/AllIssues | 5.639 | 5.607 | 1.01× | 0 / 0 | 0 / 0 | True |
| len/invalid/Check | 13.680 | 13.490 | 1.01× | 0 / 0 | 0 / 0 | True |
| len/invalid/AllIssues | 30.960 | 31.410 | 0.99× | 2 / 2 | 0 / 0 | True |
| len/valid/Check | 4.770 | 4.646 | 1.03× | 0 / 0 | 0 / 0 | True |
| len/valid/AllIssues | 5.845 | 5.842 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/invalid/Check | 4.774 | 4.759 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/invalid/AllIssues | 6.646 | 6.614 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/valid/Check | 4.824 | 4.801 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/valid/AllIssues | 5.843 | 5.825 | 1.00× | 0 / 0 | 0 / 0 | True |
| required/invalid/Check | 22.780 | 23.320 | 0.98× | 0 / 0 | 0 / 0 | True |
| required/invalid/AllIssues | 61.920 | 61.000 | 1.02× | 10 / 10 | 0 / 0 | True |
| required/valid/Check | 4.637 | 4.662 | 0.99× | 0 / 0 | 0 / 0 | True |
| required/valid/AllIssues | 5.794 | 5.805 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_if/invalid/Check | 4.691 | 4.726 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_if/invalid/AllIssues | 6.691 | 6.745 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_if/valid/Check | 4.690 | 4.676 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_if/valid/AllIssues | 6.702 | 6.693 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_unless/invalid/Check | 4.574 | 4.606 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_unless/invalid/AllIssues | 6.577 | 6.531 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_unless/valid/Check | 4.690 | 4.735 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_unless/valid/AllIssues | 5.787 | 5.778 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_with/invalid/Check | 4.579 | 4.629 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_with/invalid/AllIssues | 6.467 | 6.510 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_with/valid/Check | 4.640 | 4.672 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_with/valid/AllIssues | 5.775 | 5.842 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_with_all/invalid/Check | 4.578 | 4.608 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_with_all/invalid/AllIssues | 6.417 | 6.553 | 0.98× | 0 / 0 | 0 / 0 | True |
| required_with_all/valid/Check | 4.678 | 4.731 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_with_all/valid/AllIssues | 5.850 | 5.892 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_without/valid/Check | 4.658 | 4.676 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_without/valid/AllIssues | 5.758 | 5.828 | 0.99× | 0 / 0 | 0 / 0 | True |
| required_without_all/valid/Check | 4.642 | 4.665 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_without_all/valid/AllIssues | 5.803 | 5.835 | 0.99× | 0 / 0 | 0 / 0 | True |
| unique/invalid/Check | 38.010 | 37.660 | 1.01× | 0 / 0 | 0 / 0 | True |
| unique/invalid/AllIssues | 39.810 | 39.770 | 1.00× | 0 / 0 | 0 / 0 | True |
| unique/valid/Check | 34.500 | 34.240 | 1.01× | 0 / 0 | 0 / 0 | True |
| unique/valid/AllIssues | 36.010 | 35.940 | 1.00× | 0 / 0 | 0 / 0 | True |

[Selected standalone map groups raw samples](bench-small-map-sort-pair-maps-2026-10-12.txt) · [medians](bench-small-map-sort-pair-maps-2026-10-12.json) · [environment](bench-small-map-sort-pair-maps-2026-10-12.environment.json)

### All imported TestKeys inputs

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestKeys:11831:run-1/Check | 1.821 | 1.802 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-1/AllIssues | 21.430 | 16.640 | 1.29× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-2/Check | 1.842 | 1.824 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/AllIssues | 8.464 | 6.851 | 1.24× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-3/Check | 1.818 | 1.792 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-3/AllIssues | 2.427 | 2.429 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/Check | 1.823 | 1.809 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/AllIssues | 7.859 | 6.616 | 1.19× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-5/Check | 1.818 | 1.800 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/AllIssues | 2.465 | 2.447 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/Check | 1.825 | 1.802 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/AllIssues | 7.745 | 6.888 | 1.12× | 0 / 0 | 0 / 0 | False |
| TestKeys:11831:run-7/Check | 1.802 | 1.799 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-7/AllIssues | 2.427 | 2.434 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/Check | 76.320 | 75.020 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/AllIssues | 95.020 | 89.460 | 1.06× | 0 / 0 | 0 / 0 | False |
| TestKeys:11850:run-2/Check | 26.430 | 26.320 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/AllIssues | 37.390 | 34.680 | 1.08× | 0 / 0 | 0 / 0 | False |
| TestKeys:11850:run-3/Check | 1.832 | 1.826 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/AllIssues | 1.869 | 1.840 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/Check | 26.090 | 26.000 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/AllIssues | 32.120 | 30.450 | 1.05× | 0 / 0 | 0 / 0 | False |
| TestKeys:11850:run-5/Check | 1.815 | 1.830 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/AllIssues | 1.865 | 1.870 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/Check | 26.400 | 26.160 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/AllIssues | 29.900 | 28.350 | 1.05× | 0 / 0 | 0 / 0 | False |
| TestKeys:11850:run-7/Check | 1.841 | 1.802 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-7/AllIssues | 1.877 | 1.849 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/Check | 23.940 | 24.330 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/AllIssues | 197.800 | 183.300 | 1.08× | 40 / 40 | 2 / 2 | False |
| TestKeys:11856:run-2/Check | 24.140 | 23.940 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-2/AllIssues | 91.550 | 88.710 | 1.03× | 24 / 24 | 1 / 1 | True |
| TestKeys:11856:run-3/Check | 1.821 | 1.806 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-3/AllIssues | 1.862 | 1.860 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/Check | 23.910 | 23.470 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/AllIssues | 73.850 | 69.570 | 1.06× | 16 / 16 | 1 / 1 | False |
| TestKeys:11856:run-5/Check | 1.816 | 1.798 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-5/AllIssues | 1.853 | 1.870 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/Check | 25.870 | 25.980 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/AllIssues | 29.630 | 28.550 | 1.04× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/Check | 1.832 | 1.797 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/AllIssues | 1.865 | 1.857 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/Check | 24.200 | 23.820 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/AllIssues | 204.200 | 191.800 | 1.06× | 40 / 40 | 2 / 2 | True |
| TestKeys:11913:run-2/Check | 24.130 | 24.110 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-2/AllIssues | 90.460 | 89.050 | 1.02× | 24 / 24 | 1 / 1 | True |
| TestKeys:11913:run-3/Check | 1.819 | 1.812 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-3/AllIssues | 1.883 | 1.848 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/Check | 23.870 | 23.930 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/AllIssues | 73.020 | 70.100 | 1.04× | 16 / 16 | 1 / 1 | True |
| TestKeys:11913:run-5/Check | 1.830 | 1.839 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-5/AllIssues | 1.861 | 1.859 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/Check | 26.040 | 25.850 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/AllIssues | 29.540 | 28.510 | 1.04× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/Check | 1.820 | 1.804 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/AllIssues | 1.866 | 1.842 | 1.01× | 0 / 0 | 0 / 0 | True |

[All imported TestKeys inputs raw samples](bench-small-map-sort-pair-cases-2026-10-12.txt) · [medians](bench-small-map-sort-pair-cases-2026-10-12.json) · [environment](bench-small-map-sort-pair-cases-2026-10-12.environment.json)

### Map size boundaries

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0/valid/Check | 3.986 | 4.013 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0/valid/AllIssues | 8.416 | 6.986 | 1.20× | 0 / 0 | 0 / 0 | False |
| 0/invalid/Check | 4.031 | 3.935 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0/invalid/AllIssues | 8.400 | 6.910 | 1.22× | 0 / 0 | 0 / 0 | False |
| 1/valid/Check | 27.590 | 27.860 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1/valid/AllIssues | 37.600 | 36.140 | 1.04× | 0 / 0 | 0 / 0 | False |
| 1/invalid/Check | 24.610 | 24.160 | 1.02× | 0 / 0 | 0 / 0 | True |
| 1/invalid/AllIssues | 68.760 | 65.970 | 1.04× | 16 / 16 | 1 / 1 | True |
| 2/valid/Check | 33.360 | 32.910 | 1.01× | 0 / 0 | 0 / 0 | True |
| 2/valid/AllIssues | 53.200 | 51.430 | 1.03× | 0 / 0 | 0 / 0 | False |
| 2/invalid/Check | 24.100 | 24.060 | 1.00× | 0 / 0 | 0 / 0 | True |
| 2/invalid/AllIssues | 111.800 | 108.300 | 1.03× | 32 / 32 | 2 / 2 | True |
| 3/valid/Check | 37.780 | 37.910 | 1.00× | 0 / 0 | 0 / 0 | True |
| 3/valid/AllIssues | 67.650 | 68.110 | 0.99× | 0 / 0 | 0 / 0 | True |
| 3/invalid/Check | 23.460 | 23.350 | 1.00× | 0 / 0 | 0 / 0 | True |
| 3/invalid/AllIssues | 154.100 | 156.000 | 0.99× | 48 / 48 | 3 / 3 | True |
| 8/valid/Check | 47.360 | 49.290 | 0.96× | 0 / 0 | 0 / 0 | True |
| 8/valid/AllIssues | 160.100 | 163.400 | 0.98× | 0 / 0 | 0 / 0 | True |
| 8/invalid/Check | 13.440 | 13.530 | 0.99× | 0 / 0 | 0 / 0 | True |
| 8/invalid/AllIssues | 413.700 | 422.700 | 0.98× | 128 / 128 | 8 / 8 | True |
| 9/valid/Check | 86.580 | 88.630 | 0.98× | 0 / 0 | 0 / 0 | True |
| 9/valid/AllIssues | 364.000 | 368.100 | 0.99× | 144 / 144 | 1 / 1 | True |
| 9/invalid/Check | 23.400 | 23.770 | 0.98× | 0 / 0 | 0 / 0 | True |
| 9/invalid/AllIssues | 593.100 | 581.700 | 1.02× | 288 / 288 | 10 / 10 | True |
| 64/valid/Check | 496.000 | 510.100 | 0.97× | 0 / 0 | 0 / 0 | True |
| 64/valid/AllIssues | 3328.000 | 3335.000 | 1.00× | 1152 / 1152 | 1 / 1 | True |
| 64/invalid/Check | 23.310 | 23.800 | 0.98× | 0 / 0 | 0 / 0 | True |
| 64/invalid/AllIssues | 4896.000 | 4889.000 | 1.00× | 2176 / 2176 | 65 / 65 | True |
| 1024/valid/Check | 7944.000 | 8124.000 | 0.98× | 0 / 0 | 0 / 0 | True |
| 1024/valid/AllIssues | 88759.000 | 90028.000 | 0.99× | 18432 / 18432 | 1 / 1 | True |
| 1024/invalid/Check | 24.040 | 24.090 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1024/invalid/AllIssues | 113542.000 | 113048.000 | 1.00× | 34816 / 34816 | 1025 / 1025 | True |

[Map size boundaries raw samples](bench-small-map-sort-pair-sizes-2026-10-12.txt) · [medians](bench-small-map-sort-pair-sizes-2026-10-12.json) · [environment](bench-small-map-sort-pair-sizes-2026-10-12.environment.json)

### Key forms

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| empty/Check | 23.530 | 23.730 | 0.99× | 0 / 0 | 0 / 0 | True |
| empty/AllIssues | 43.370 | 41.840 | 1.04× | 0 / 0 | 0 / 0 | False |
| plain/Check | 25.020 | 25.420 | 0.98× | 0 / 0 | 0 / 0 | True |
| plain/AllIssues | 69.410 | 67.920 | 1.02× | 16 / 16 | 1 / 1 | True |
| slash/Check | 23.860 | 24.470 | 0.98× | 0 / 0 | 0 / 0 | True |
| slash/AllIssues | 98.490 | 98.550 | 1.00× | 24 / 24 | 2 / 2 | True |
| tilde/Check | 24.010 | 24.060 | 1.00× | 0 / 0 | 0 / 0 | True |
| tilde/AllIssues | 100.800 | 98.050 | 1.03× | 24 / 24 | 2 / 2 | True |
| both/Check | 25.100 | 25.710 | 0.98× | 0 / 0 | 0 / 0 | True |
| both/AllIssues | 96.540 | 95.030 | 1.02× | 40 / 40 | 2 / 2 | True |
| unicode/Check | 28.230 | 28.380 | 0.99× | 0 / 0 | 0 / 0 | True |
| unicode/AllIssues | 103.700 | 102.100 | 1.02× | 24 / 24 | 2 / 2 | True |
| invalid_utf8/Check | 24.950 | 25.530 | 0.98× | 0 / 0 | 0 / 0 | True |
| invalid_utf8/AllIssues | 101.600 | 101.200 | 1.00× | 24 / 24 | 2 / 2 | True |
| long/Check | 209.300 | 211.000 | 0.99× | 0 / 0 | 0 / 0 | True |
| long/AllIssues | 399.300 | 393.400 | 1.01× | 704 / 704 | 1 / 1 | True |
| long_escaped/Check | 143.700 | 145.400 | 0.99× | 0 / 0 | 0 / 0 | True |
| long_escaped/AllIssues | 1235.000 | 1276.000 | 0.97× | 1984 / 1984 | 3 / 3 | True |

[Key forms raw samples](bench-small-map-sort-pair-keys-2026-10-12.txt) · [medians](bench-small-map-sort-pair-keys-2026-10-12.json) · [environment](bench-small-map-sort-pair-keys-2026-10-12.environment.json)
