# Rejected map path buffer trial

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `2a3cc45`. The candidate is `94b33b0`. Revert `162823f` restores every tracked Go file to the baseline.

The current full matrix puts invalid complete `TestKeys/AllIssues` first at 158.7 ns. Invalid complete `TestThreeLevelNestedStructs/AllIssues` is 155.5 ns. The saved [key profile](map-key-traversal-keys-profile-before-2026-10-12.txt) and [nested map profile](map-key-traversal-nested-profile-before-2026-10-12.txt) identify string concatenation as part of their cost. Profiles selected this trial; they do not prove a speed gain.

The candidate added `JoinPointerPath(parts ...string)`. It trimmed empty edge fragments, returned a single fragment directly, and copied results of up to 32 bytes into a stack buffer before conversion to a string. Longer paths used `strings.Join`. The generator combined adjacent fixed fragments and called this helper for map paths. Paired slice-index paths kept their existing helper. No rule, issue order, limit, dependency, unsafe access, reflection, or SIMD changed.

## Result

Five serial samples per binary, with alternating before/after order and GOMAXPROCS=1. Complete structs and standalone map groups use 500ms samples. Individual inputs, map sizes, key forms, and key lengths use 100ms samples. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

Invalid complete `TestKeys` moves from 160.1 to 156.9 ns, or 1.02×. Invalid complete `TestThreeLevelNestedStructs` moves from 162.1 to 155.9 ns, or 1.04×. Both ranges overlap. All 18 complete struct pairs have overlapping ranges. The target results do not establish a clear gain.

Plain keys of 25, 31, 32, 33, and 64 bytes are slower with nonoverlapping ranges. The largest change is 16.0% for the 33-byte key. These paths exceed the 32-byte output buffer once the field prefix is included. Some escaped long-key controls also slow down. All reported allocation counts and byte counts are unchanged. The buffer trial is rejected and reverted.

Three tiny standalone map controls have slower medians with nonoverlapping ranges. Their Check or fixed-path code is outside the new helper. The cause is unproved. One individual Check input, the slash-key AllIssues input, and one empty-key AllIssues boundary control have faster medians with nonoverlapping ranges. Every row remains below.

## Correctness and coverage

All four modules pass generation, normal tests, race checks, and vet. The upstream importer and deterministic generation checks pass. Both before and after native binaries pass the upstream unit checks. The fuzz runs pass: path join 1,433,994 executions; mode parity 257,213; maps 354,003; times 357,267. See the [check output](map-path-buffer-checks-2026-10-12.txt) and [fuzz output](map-path-buffer-fuzz-2026-10-12.txt).

All 1,685 candidate case records match the accepted report exactly. There are still 22 acceptance differences and four issue-list differences. The candidate covers 674 of 691 runtime statements, or 97.54%. Its 13 new statements are covered. The same 17 prior statements remain uncovered. These candidate profiles remain as trial evidence.

After the revert, runtime coverage returns to the accepted 661 of 678 statements, or 97.49%. Every source hash in the published full-matrix environment matches the restored files. The [current matrix](upstream-matrix.md) remains valid for the active code. No new full run is needed for an exact source restore. See the [overlay and restore evidence](map-path-buffer-overlay-evidence-2026-10-12.json).

## Build and timing evidence

The before binary overlays `path.go` and all six generated files from `2a3cc45`. The after binary uses candidate source. Both binaries share the new key-length benchmark harness from `94b33b0`. Root package test files are excluded from these native benchmark binaries. The old runtime and all generated files recorded in the published benchmark environment have matching hashes. Each paired environment file records the binary hashes, full candidate Go source hashes, duration, and order.

There are 248 paired groups, 496 medians, and 2,480 raw samples. Each median contains five samples. The harness covers nil and empty maps, empty keys, map sizes through 1,024 entries, Unicode and invalid UTF-8 keys, escaped keys, and output-size boundaries.

### Complete struct targets and controls

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/Check | 4.950 | 4.949 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 133.800 | 135.300 | 0.99× | 96 / 96 | 6 / 6 | True |
| TestInterfaceErrValidation/valid/Check | 4.466 | 4.445 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.272 | 5.239 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.920 | 21.490 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 160.100 | 156.900 | 1.02× | 26 / 26 | 1 / 1 | True |
| TestKeys/valid/Check | 80.870 | 80.500 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 101.500 | 101.100 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/Check | 29.750 | 29.400 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/invalid/AllIssues | 124.400 | 125.300 | 0.99× | 16 / 16 | 1 / 1 | True |
| TestMapNestedEmptyStructs/valid/Check | 57.800 | 57.000 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestMapNestedEmptyStructs/valid/AllIssues | 83.160 | 83.180 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.220 | 35.420 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 106.400 | 104.100 | 1.02× | 16 / 16 | 1 / 1 | True |
| TestThreeLevelNestedStructs/invalid/Check | 53.210 | 52.260 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 162.100 | 155.900 | 1.04× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 65.300 | 64.220 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 94.640 | 94.550 | 1.00× | 0 / 0 | 0 / 0 | True |

[structs raw samples](bench-map-path-buffer-structs-2026-10-12.txt) · [medians](bench-map-path-buffer-structs-2026-10-12.json) · [environment](bench-map-path-buffer-structs-2026-10-12.environment.json)

### All standalone map groups

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 33.120 | 32.960 | 1.00× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 93.630 | 93.250 | 1.00× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.250 | 36.390 | 1.00× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 50.140 | 50.540 | 0.99× | 0 / 0 | 0 / 0 | True |
| excluded_with/invalid/Check | 4.596 | 4.604 | 1.00× | 0 / 0 | 0 / 0 | True |
| excluded_with/invalid/AllIssues | 6.528 | 6.473 | 1.01× | 0 / 0 | 0 / 0 | True |
| excluded_with/valid/Check | 4.642 | 4.692 | 0.99× | 0 / 0 | 0 / 0 | True |
| excluded_with/valid/AllIssues | 5.892 | 5.829 | 1.01× | 0 / 0 | 0 / 0 | True |
| excluded_with_all/invalid/Check | 4.557 | 4.561 | 1.00× | 0 / 0 | 0 / 0 | True |
| excluded_with_all/invalid/AllIssues | 6.468 | 6.524 | 0.99× | 0 / 0 | 0 / 0 | True |
| excluded_with_all/valid/Check | 4.688 | 4.722 | 0.99× | 0 / 0 | 0 / 0 | True |
| excluded_with_all/valid/AllIssues | 5.846 | 5.863 | 1.00× | 0 / 0 | 0 / 0 | True |
| excluded_without/invalid/Check | 4.599 | 4.576 | 1.01× | 0 / 0 | 0 / 0 | True |
| excluded_without/invalid/AllIssues | 6.474 | 6.491 | 1.00× | 0 / 0 | 0 / 0 | True |
| excluded_without/valid/Check | 4.702 | 4.666 | 1.01× | 0 / 0 | 0 / 0 | True |
| excluded_without/valid/AllIssues | 5.793 | 5.838 | 0.99× | 0 / 0 | 0 / 0 | True |
| excluded_without_all/invalid/Check | 4.505 | 4.682 | 0.96× | 0 / 0 | 0 / 0 | False |
| excluded_without_all/invalid/AllIssues | 6.584 | 6.611 | 1.00× | 0 / 0 | 0 / 0 | True |
| excluded_without_all/valid/Check | 4.659 | 4.679 | 1.00× | 0 / 0 | 0 / 0 | True |
| excluded_without_all/valid/AllIssues | 5.766 | 5.776 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/invalid/Check | 17.020 | 17.050 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 51.200 | 51.140 | 1.00× | 8 / 8 | 0 / 0 | True |
| gt/valid/Check | 12.920 | 12.880 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.830 | 15.830 | 1.00× | 0 / 0 | 0 / 0 | True |
| gte/invalid/Check | 4.547 | 4.594 | 0.99× | 0 / 0 | 0 / 0 | True |
| gte/invalid/AllIssues | 6.482 | 6.492 | 1.00× | 0 / 0 | 0 / 0 | True |
| gte/valid/Check | 4.575 | 4.581 | 1.00× | 0 / 0 | 0 / 0 | True |
| gte/valid/AllIssues | 5.534 | 5.553 | 1.00× | 0 / 0 | 0 / 0 | True |
| len/invalid/Check | 13.350 | 13.560 | 0.98× | 0 / 0 | 0 / 0 | True |
| len/invalid/AllIssues | 31.490 | 31.670 | 0.99× | 2 / 2 | 0 / 0 | True |
| len/valid/Check | 4.731 | 4.671 | 1.01× | 0 / 0 | 0 / 0 | True |
| len/valid/AllIssues | 5.791 | 5.821 | 0.99× | 0 / 0 | 0 / 0 | False |
| lt/invalid/Check | 4.666 | 4.647 | 1.00× | 0 / 0 | 0 / 0 | True |
| lt/invalid/AllIssues | 6.486 | 6.537 | 0.99× | 0 / 0 | 0 / 0 | True |
| lte/invalid/Check | 4.701 | 4.666 | 1.01× | 0 / 0 | 0 / 0 | True |
| lte/invalid/AllIssues | 6.485 | 6.397 | 1.01× | 0 / 0 | 0 / 0 | True |
| min/invalid/Check | 4.734 | 4.737 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/invalid/AllIssues | 6.626 | 6.600 | 1.00× | 0 / 0 | 0 / 0 | True |
| min/valid/Check | 4.829 | 4.775 | 1.01× | 0 / 0 | 0 / 0 | True |
| min/valid/AllIssues | 5.800 | 5.826 | 1.00× | 0 / 0 | 0 / 0 | True |
| omitempty/invalid/Check | 4.783 | 4.801 | 1.00× | 0 / 0 | 0 / 0 | True |
| omitempty/invalid/AllIssues | 6.735 | 6.778 | 0.99× | 0 / 0 | 0 / 0 | True |
| omitempty/valid/Check | 4.737 | 4.705 | 1.01× | 0 / 0 | 0 / 0 | True |
| omitempty/valid/AllIssues | 5.791 | 5.799 | 1.00× | 0 / 0 | 0 / 0 | True |
| omitzero/invalid/Check | 4.580 | 4.733 | 0.97× | 0 / 0 | 0 / 0 | False |
| omitzero/invalid/AllIssues | 6.423 | 6.453 | 1.00× | 0 / 0 | 0 / 0 | True |
| omitzero/valid/Check | 4.796 | 4.750 | 1.01× | 0 / 0 | 0 / 0 | True |
| omitzero/valid/AllIssues | 5.805 | 5.771 | 1.01× | 0 / 0 | 0 / 0 | True |
| required/invalid/Check | 22.590 | 22.600 | 1.00× | 0 / 0 | 0 / 0 | True |
| required/invalid/AllIssues | 61.230 | 61.490 | 1.00× | 10 / 10 | 0 / 0 | True |
| required/valid/Check | 4.635 | 4.654 | 1.00× | 0 / 0 | 0 / 0 | True |
| required/valid/AllIssues | 5.776 | 5.761 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_if/invalid/Check | 4.716 | 4.680 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_if/invalid/AllIssues | 6.755 | 6.788 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_if/valid/Check | 4.704 | 4.669 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_if/valid/AllIssues | 6.691 | 6.614 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_unless/invalid/Check | 4.584 | 4.541 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_unless/invalid/AllIssues | 6.575 | 6.578 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_unless/valid/Check | 4.729 | 4.729 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_unless/valid/AllIssues | 5.825 | 5.810 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_with/invalid/Check | 4.653 | 4.591 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_with/invalid/AllIssues | 6.556 | 6.490 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_with/valid/Check | 4.679 | 4.689 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_with/valid/AllIssues | 5.848 | 5.864 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_with_all/invalid/Check | 4.670 | 4.614 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_with_all/invalid/AllIssues | 6.502 | 6.441 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_with_all/valid/Check | 4.722 | 4.706 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_with_all/valid/AllIssues | 5.889 | 5.885 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_without/valid/Check | 4.680 | 4.687 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_without/valid/AllIssues | 5.819 | 5.818 | 1.00× | 0 / 0 | 0 / 0 | True |
| required_without_all/valid/Check | 4.672 | 4.645 | 1.01× | 0 / 0 | 0 / 0 | True |
| required_without_all/valid/AllIssues | 5.844 | 5.812 | 1.01× | 0 / 0 | 0 / 0 | True |
| skip_unless/invalid/Check | 4.567 | 4.531 | 1.01× | 0 / 0 | 0 / 0 | True |
| skip_unless/invalid/AllIssues | 6.592 | 6.564 | 1.00× | 0 / 0 | 0 / 0 | True |
| skip_unless/valid/Check | 4.773 | 4.704 | 1.01× | 0 / 0 | 0 / 0 | True |
| skip_unless/valid/AllIssues | 5.840 | 5.819 | 1.00× | 0 / 0 | 0 / 0 | True |
| unique/invalid/Check | 38.380 | 37.780 | 1.02× | 0 / 0 | 0 / 0 | True |
| unique/invalid/AllIssues | 39.880 | 39.970 | 1.00× | 0 / 0 | 0 / 0 | True |
| unique/valid/Check | 35.090 | 34.700 | 1.01× | 0 / 0 | 0 / 0 | True |
| unique/valid/AllIssues | 36.260 | 36.170 | 1.00× | 0 / 0 | 0 / 0 | True |

[maps raw samples](bench-map-path-buffer-maps-2026-10-12.txt) · [medians](bench-map-path-buffer-maps-2026-10-12.json) · [environment](bench-map-path-buffer-maps-2026-10-12.environment.json)

### All imported TestKeys inputs

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestKeys:11831:run-1/Check | 1.818 | 1.803 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-1/AllIssues | 21.480 | 21.070 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/Check | 1.831 | 1.814 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/AllIssues | 8.493 | 8.484 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-3/Check | 1.802 | 1.805 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-3/AllIssues | 2.424 | 2.417 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/Check | 1.810 | 1.810 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/AllIssues | 7.916 | 7.802 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/Check | 1.797 | 1.804 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/AllIssues | 2.439 | 2.422 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/Check | 1.834 | 1.816 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/AllIssues | 7.779 | 7.678 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-7/Check | 1.810 | 1.807 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-7/AllIssues | 2.404 | 2.417 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/Check | 75.540 | 75.430 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/AllIssues | 93.610 | 93.700 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/Check | 26.300 | 25.970 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/AllIssues | 37.060 | 36.820 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/Check | 1.842 | 1.818 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/AllIssues | 1.858 | 1.868 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/Check | 26.080 | 26.130 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/AllIssues | 32.020 | 31.880 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/Check | 1.816 | 1.819 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/AllIssues | 1.863 | 1.866 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/Check | 26.370 | 25.890 | 1.02× | 0 / 0 | 0 / 0 | False |
| TestKeys:11850:run-6/AllIssues | 29.640 | 29.430 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-7/Check | 1.815 | 1.832 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-7/AllIssues | 1.865 | 1.866 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/Check | 23.950 | 24.050 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/AllIssues | 193.300 | 190.400 | 1.02× | 40 / 40 | 2 / 2 | True |
| TestKeys:11856:run-2/Check | 23.760 | 23.540 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-2/AllIssues | 91.500 | 89.210 | 1.03× | 24 / 24 | 1 / 1 | True |
| TestKeys:11856:run-3/Check | 1.814 | 1.826 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-3/AllIssues | 1.869 | 1.871 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/Check | 23.870 | 24.020 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/AllIssues | 73.260 | 70.730 | 1.04× | 16 / 16 | 1 / 1 | True |
| TestKeys:11856:run-5/Check | 1.819 | 1.816 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-5/AllIssues | 1.874 | 1.870 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/Check | 25.930 | 25.630 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/AllIssues | 29.120 | 29.420 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/Check | 1.815 | 1.813 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/AllIssues | 1.868 | 1.876 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/Check | 24.350 | 23.790 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/AllIssues | 198.200 | 196.400 | 1.01× | 40 / 40 | 2 / 2 | True |
| TestKeys:11913:run-2/Check | 24.160 | 23.580 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-2/AllIssues | 91.330 | 87.920 | 1.04× | 24 / 24 | 1 / 1 | True |
| TestKeys:11913:run-3/Check | 1.832 | 1.797 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-3/AllIssues | 1.877 | 1.839 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/Check | 24.150 | 23.790 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/AllIssues | 71.490 | 73.080 | 0.98× | 16 / 16 | 1 / 1 | True |
| TestKeys:11913:run-5/Check | 1.819 | 1.835 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-5/AllIssues | 1.864 | 1.862 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/Check | 26.160 | 25.870 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/AllIssues | 29.820 | 29.360 | 1.02× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/Check | 1.815 | 1.826 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/AllIssues | 1.849 | 1.851 | 1.00× | 0 / 0 | 0 / 0 | True |

[cases raw samples](bench-map-path-buffer-cases-2026-10-12.txt) · [medians](bench-map-path-buffer-cases-2026-10-12.json) · [environment](bench-map-path-buffer-cases-2026-10-12.environment.json)

### Map sizes

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0/valid/Check | 4.055 | 4.020 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0/valid/AllIssues | 8.422 | 8.290 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0/invalid/Check | 4.020 | 3.923 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0/invalid/AllIssues | 8.452 | 8.348 | 1.01× | 0 / 0 | 0 / 0 | True |
| 1/valid/Check | 27.670 | 28.030 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1/valid/AllIssues | 37.510 | 37.420 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1/invalid/Check | 23.990 | 24.020 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1/invalid/AllIssues | 68.400 | 66.280 | 1.03× | 16 / 16 | 1 / 1 | True |
| 8/valid/Check | 48.390 | 47.280 | 1.02× | 0 / 0 | 0 / 0 | True |
| 8/valid/AllIssues | 162.000 | 163.400 | 0.99× | 0 / 0 | 0 / 0 | True |
| 8/invalid/Check | 13.710 | 13.350 | 1.03× | 0 / 0 | 0 / 0 | True |
| 8/invalid/AllIssues | 420.500 | 412.000 | 1.02× | 128 / 128 | 8 / 8 | True |
| 9/valid/Check | 86.600 | 87.470 | 0.99× | 0 / 0 | 0 / 0 | True |
| 9/valid/AllIssues | 360.500 | 371.100 | 0.97× | 144 / 144 | 1 / 1 | True |
| 9/invalid/Check | 23.190 | 23.300 | 1.00× | 0 / 0 | 0 / 0 | True |
| 9/invalid/AllIssues | 570.600 | 568.900 | 1.00× | 288 / 288 | 10 / 10 | True |
| 64/valid/Check | 510.000 | 485.200 | 1.05× | 0 / 0 | 0 / 0 | True |
| 64/valid/AllIssues | 3339.000 | 3345.000 | 1.00× | 1152 / 1152 | 1 / 1 | True |
| 64/invalid/Check | 23.460 | 23.470 | 1.00× | 0 / 0 | 0 / 0 | True |
| 64/invalid/AllIssues | 4836.000 | 4938.000 | 0.98× | 2176 / 2176 | 65 / 65 | True |
| 1024/valid/Check | 7953.000 | 8027.000 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1024/valid/AllIssues | 88290.000 | 89433.000 | 0.99× | 18432 / 18432 | 1 / 1 | True |
| 1024/invalid/Check | 23.810 | 24.080 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1024/invalid/AllIssues | 112069.000 | 114677.000 | 0.98× | 34816 / 34816 | 1025 / 1025 | True |

[sizes raw samples](bench-map-path-buffer-sizes-2026-10-12.txt) · [medians](bench-map-path-buffer-sizes-2026-10-12.json) · [environment](bench-map-path-buffer-sizes-2026-10-12.environment.json)

### Key forms

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| empty/Check | 23.860 | 24.110 | 0.99× | 0 / 0 | 0 / 0 | True |
| empty/AllIssues | 43.530 | 42.560 | 1.02× | 0 / 0 | 0 / 0 | True |
| plain/Check | 25.640 | 25.320 | 1.01× | 0 / 0 | 0 / 0 | True |
| plain/AllIssues | 69.340 | 68.770 | 1.01× | 16 / 16 | 1 / 1 | True |
| slash/Check | 24.360 | 24.450 | 1.00× | 0 / 0 | 0 / 0 | True |
| slash/AllIssues | 101.500 | 99.290 | 1.02× | 24 / 24 | 2 / 2 | False |
| tilde/Check | 24.360 | 24.500 | 0.99× | 0 / 0 | 0 / 0 | True |
| tilde/AllIssues | 100.500 | 100.200 | 1.00× | 24 / 24 | 2 / 2 | True |
| both/Check | 25.220 | 25.500 | 0.99× | 0 / 0 | 0 / 0 | True |
| both/AllIssues | 96.570 | 96.580 | 1.00× | 40 / 40 | 2 / 2 | True |
| unicode/Check | 27.930 | 28.080 | 0.99× | 0 / 0 | 0 / 0 | True |
| unicode/AllIssues | 105.900 | 103.400 | 1.02× | 24 / 24 | 2 / 2 | True |
| invalid_utf8/Check | 25.300 | 25.240 | 1.00× | 0 / 0 | 0 / 0 | True |
| invalid_utf8/AllIssues | 104.900 | 104.000 | 1.01× | 24 / 24 | 2 / 2 | True |
| long/Check | 213.800 | 214.000 | 1.00× | 0 / 0 | 0 / 0 | True |
| long/AllIssues | 409.500 | 421.700 | 0.97× | 704 / 704 | 1 / 1 | True |
| long_escaped/Check | 145.600 | 145.200 | 1.00× | 0 / 0 | 0 / 0 | True |
| long_escaped/AllIssues | 1290.000 | 1287.000 | 1.00× | 1984 / 1984 | 3 / 3 | True |

[keys raw samples](bench-map-path-buffer-keys-2026-10-12.txt) · [medians](bench-map-path-buffer-keys-2026-10-12.json) · [environment](bench-map-path-buffer-keys-2026-10-12.environment.json)

### Key length and buffer boundaries

| Input / mode | Before ns/op | Candidate ns/op | Before / candidate | Bytes before / candidate | Allocations before / candidate | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0/escaped_false/Check | 23.640 | 23.560 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0/escaped_false/AllIssues | 43.320 | 42.020 | 1.03× | 0 / 0 | 0 / 0 | False |
| 0/escaped_true/Check | 23.280 | 23.280 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0/escaped_true/AllIssues | 42.960 | 41.770 | 1.03× | 0 / 0 | 0 / 0 | True |
| 1/escaped_false/Check | 23.570 | 23.730 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1/escaped_false/AllIssues | 68.660 | 67.580 | 1.02× | 16 / 16 | 1 / 1 | True |
| 1/escaped_true/Check | 23.850 | 23.470 | 1.02× | 0 / 0 | 0 / 0 | True |
| 1/escaped_true/AllIssues | 96.020 | 93.810 | 1.02× | 24 / 24 | 2 / 2 | True |
| 15/escaped_false/Check | 27.740 | 27.050 | 1.03× | 0 / 0 | 0 / 0 | True |
| 15/escaped_false/AllIssues | 74.150 | 73.170 | 1.01× | 24 / 24 | 1 / 1 | True |
| 15/escaped_true/Check | 27.840 | 27.770 | 1.00× | 0 / 0 | 0 / 0 | True |
| 15/escaped_true/AllIssues | 250.700 | 260.700 | 0.96× | 80 / 80 | 2 / 2 | True |
| 16/escaped_false/Check | 28.210 | 28.130 | 1.00× | 0 / 0 | 0 / 0 | True |
| 16/escaped_false/AllIssues | 75.890 | 72.530 | 1.05× | 24 / 24 | 1 / 1 | True |
| 16/escaped_true/Check | 28.530 | 28.520 | 1.00× | 0 / 0 | 0 / 0 | True |
| 16/escaped_true/AllIssues | 263.100 | 268.100 | 0.98× | 80 / 80 | 2 / 2 | True |
| 17/escaped_false/Check | 28.530 | 28.780 | 0.99× | 0 / 0 | 0 / 0 | True |
| 17/escaped_false/AllIssues | 76.910 | 76.600 | 1.00× | 32 / 32 | 1 / 1 | True |
| 17/escaped_true/Check | 28.710 | 28.670 | 1.00× | 0 / 0 | 0 / 0 | True |
| 17/escaped_true/AllIssues | 264.700 | 276.800 | 0.96× | 96 / 96 | 2 / 2 | True |
| 23/escaped_false/Check | 30.610 | 30.410 | 1.01× | 0 / 0 | 0 / 0 | True |
| 23/escaped_false/AllIssues | 79.650 | 78.130 | 1.02× | 32 / 32 | 1 / 1 | True |
| 23/escaped_true/Check | 30.740 | 30.660 | 1.00× | 0 / 0 | 0 / 0 | True |
| 23/escaped_true/AllIssues | 320.100 | 332.800 | 0.96× | 112 / 112 | 2 / 2 | False |
| 24/escaped_false/Check | 30.660 | 30.430 | 1.01× | 0 / 0 | 0 / 0 | True |
| 24/escaped_false/AllIssues | 81.400 | 78.400 | 1.04× | 32 / 32 | 1 / 1 | True |
| 24/escaped_true/Check | 30.940 | 31.460 | 0.98× | 0 / 0 | 0 / 0 | True |
| 24/escaped_true/AllIssues | 323.700 | 339.500 | 0.95× | 112 / 112 | 2 / 2 | False |
| 25/escaped_false/Check | 31.270 | 31.510 | 0.99× | 0 / 0 | 0 / 0 | True |
| 25/escaped_false/AllIssues | 82.770 | 95.270 | 0.87× | 48 / 48 | 1 / 1 | False |
| 25/escaped_true/Check | 31.500 | 32.010 | 0.98× | 0 / 0 | 0 / 0 | True |
| 25/escaped_true/AllIssues | 344.900 | 362.400 | 0.95× | 128 / 128 | 2 / 2 | True |
| 31/escaped_false/Check | 33.060 | 33.050 | 1.00× | 0 / 0 | 0 / 0 | True |
| 31/escaped_false/AllIssues | 84.250 | 96.880 | 0.87× | 48 / 48 | 1 / 1 | False |
| 31/escaped_true/Check | 33.930 | 34.020 | 1.00× | 0 / 0 | 0 / 0 | True |
| 31/escaped_true/AllIssues | 406.500 | 429.800 | 0.95× | 144 / 144 | 2 / 2 | False |
| 32/escaped_false/Check | 33.260 | 34.190 | 0.97× | 0 / 0 | 0 / 0 | True |
| 32/escaped_false/AllIssues | 84.580 | 98.120 | 0.86× | 48 / 48 | 1 / 1 | False |
| 32/escaped_true/Check | 33.330 | 34.410 | 0.97× | 0 / 0 | 0 / 0 | True |
| 32/escaped_true/AllIssues | 410.700 | 428.500 | 0.96× | 144 / 144 | 2 / 2 | True |
| 33/escaped_false/Check | 33.750 | 33.850 | 1.00× | 0 / 0 | 0 / 0 | True |
| 33/escaped_false/AllIssues | 85.510 | 99.230 | 0.86× | 48 / 48 | 1 / 1 | False |
| 33/escaped_true/Check | 33.940 | 34.050 | 1.00× | 0 / 0 | 0 / 0 | True |
| 33/escaped_true/AllIssues | 415.400 | 445.600 | 0.93× | 160 / 160 | 2 / 2 | False |
| 64/escaped_false/Check | 46.050 | 46.620 | 0.99× | 0 / 0 | 0 / 0 | True |
| 64/escaped_false/AllIssues | 104.500 | 117.600 | 0.89× | 80 / 80 | 1 / 1 | False |
| 64/escaped_true/Check | 45.970 | 46.370 | 0.99× | 0 / 0 | 0 / 0 | True |
| 64/escaped_true/AllIssues | 720.900 | 739.900 | 0.97× | 272 / 272 | 2 / 2 | True |
| 1024/escaped_false/Check | 314.000 | 313.300 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1024/escaped_false/AllIssues | 575.200 | 590.600 | 0.97× | 1152 / 1152 | 1 / 1 | True |
| 1024/escaped_true/Check | 309.100 | 310.900 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1024/escaped_true/AllIssues | 9942.000 | 10040.000 | 0.99× | 4352 / 4352 | 2 / 2 | True |

[lengths raw samples](bench-map-path-buffer-lengths-2026-10-12.txt) · [medians](bench-map-path-buffer-lengths-2026-10-12.json) · [environment](bench-map-path-buffer-lengths-2026-10-12.environment.json)

## Next trial

Test skipping sort calls when a diagnostic map has fewer than two keys. Keep direct Check traversal, sorted order for larger maps, and the same key and value checks. Measure the same slowest complete inputs first.
