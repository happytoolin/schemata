# Short index path buffer

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `8766a8d`. The runtime change is `b57c945`.

The preceding full matrix put `TestInterfaceErrValidation/invalid/AllIssues` first at 172.3 ns per call. This input reports six nested slice failures. A four-second profile put 32.03% of samples in string concatenation and its callees. `PointerIndexPair` had a cumulative cost of 37.65%. `kevent` and `madvise` together took 45.23%. The profile has substantial system noise. It selected the next work; it is not speedup evidence.

The 28 generated paired-index call sites use literal fragments. Their single-digit outputs are 9, 10, 14, or 15 bytes long. `PointerIndexPair` now copies paths of up to 16 bytes into a stack buffer, then converts the filled bytes to a string. The output retains its allocation. Longer fragments keep the prior three-part concatenation. Other integer indices keep the prior `strconv.Itoa` path. The fit check subtracts fragment lengths before it copies, so a long fragment cannot truncate the result.

Only `path.go` changes runtime behavior. The generator and generated files are unchanged. The runtime change adds seven source lines and uses the standard library. It adds no unsafe access, reflection, SIMD, or dependencies.

All 1,685 upstream case records match the preceding report exactly. There are still 22 acceptance differences and four issue-list differences. Runtime statement coverage is 661 of 678 statements, or 97.49%. The six new statements are covered. The same 17 prior statements remain uncovered.

## Measurements

Five serial samples per binary, with alternating before/after order and GOMAXPROCS=1. Struct, rule, and map groups use 500ms samples. Index sizes and direct helpers use 100ms samples. The control repeat uses 500ms samples. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

Invalid complete `TestInterfaceErrValidation` improves from 174.0 to 133.2 ns, or 1.31×. Invalid complete `TestArrayDiveValidation` improves from 104.3 to 83.58 ns, or 1.25×. Invalid standalone `gt` improves from 81.94 to 65.86 ns, or 1.24×. These sample ranges do not overlap. Allocations and bytes per call are unchanged.

The direct child path improves from 22.29 to 15.49 ns, or 1.44×. Short Unicode and invalid UTF-8 fragments also improve. The 17-byte path controls, long fragments, multi-digit indices, and negative indices have overlapping ranges in the direct helper measurements. Allocation counts are unchanged in all measured rows.

Three long-slice `Check` controls have slower medians with nonoverlapping ranges in the first run. A repeat with 500ms samples still has slower medians with nonoverlapping ranges for `99_99/invalid/Check` and both `1024_1024` Check inputs. `0_99/valid/Check` has overlapping ranges in the repeat. Both the `Rule024.Check` method and the benchmark caller have identical normalized instructions, source lines, and internal branch offsets. Neither Check path calls the changed helper. Their absolute instruction addresses differ. These checks do not establish a cause for the measured differences. All initial and repeat samples remain in the evidence.

### Complete structs

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestArrayDiveValidation/invalid/Check | 5.160 | 5.178 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestArrayDiveValidation/invalid/AllIssues | 104.300 | 83.580 | 1.25× | 53 / 53 | 3 / 3 | False |
| TestInterfaceErrValidation/invalid/Check | 4.921 | 4.920 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 174.000 | 133.200 | 1.31× | 96 / 96 | 6 / 6 | False |
| TestInterfaceErrValidation/valid/Check | 4.481 | 4.549 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.269 | 5.261 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.660 | 21.540 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 159.900 | 160.900 | 0.99× | 26 / 26 | 1 / 1 | True |
| TestKeys/valid/Check | 79.830 | 82.630 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 101.800 | 102.100 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/Check | 51.490 | 52.900 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 161.100 | 158.900 | 1.01× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 64.330 | 66.160 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 92.790 | 94.040 | 0.99× | 0 / 0 | 0 / 0 | True |

### Standalone gt and controls

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| gt/invalid/Check | 5.143 | 5.131 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 81.940 | 65.860 | 1.24× | 41 / 41 | 2 / 2 | False |
| gt/valid/Check | 5.121 | 5.075 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 6.200 | 6.192 | 1.00× | 0 / 0 | 0 / 0 | True |

### Map controls

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 32.840 | 32.990 | 1.00× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 94.480 | 94.170 | 1.00× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.140 | 35.870 | 1.01× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 50.690 | 50.550 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/invalid/Check | 17.000 | 17.140 | 0.99× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 51.750 | 52.220 | 0.99× | 8 / 8 | 0 / 0 | True |
| gt/valid/Check | 13.030 | 12.870 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.890 | 15.880 | 1.00× | 0 / 0 | 0 / 0 | True |

### Nested index sizes

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0_0/valid/Check | 2.053 | 2.069 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_0/valid/AllIssues | 3.290 | 3.302 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_0/invalid/Check | 1.845 | 1.838 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_0/invalid/AllIssues | 27.960 | 23.140 | 1.21× | 16 / 16 | 1 / 1 | False |
| 0_9/valid/Check | 5.024 | 5.056 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0_9/valid/AllIssues | 11.530 | 11.740 | 0.98× | 0 / 0 | 0 / 0 | True |
| 0_9/invalid/Check | 4.820 | 4.777 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_9/invalid/AllIssues | 36.900 | 30.730 | 1.20× | 16 / 16 | 1 / 1 | False |
| 9_9/valid/Check | 8.196 | 8.107 | 1.01× | 0 / 0 | 0 / 0 | True |
| 9_9/valid/AllIssues | 15.660 | 15.460 | 1.01× | 0 / 0 | 0 / 0 | True |
| 9_9/invalid/Check | 7.225 | 7.292 | 0.99× | 0 / 0 | 0 / 0 | True |
| 9_9/invalid/AllIssues | 41.560 | 36.430 | 1.14× | 16 / 16 | 1 / 1 | False |
| 0_10/valid/Check | 5.367 | 5.355 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_10/valid/AllIssues | 12.670 | 12.440 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0_10/invalid/Check | 5.163 | 5.124 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_10/invalid/AllIssues | 42.230 | 42.340 | 1.00× | 16 / 16 | 1 / 1 | True |
| 10_10/valid/Check | 8.816 | 8.838 | 1.00× | 0 / 0 | 0 / 0 | True |
| 10_10/valid/AllIssues | 17.220 | 17.100 | 1.01× | 0 / 0 | 0 / 0 | True |
| 10_10/invalid/Check | 8.132 | 8.081 | 1.01× | 0 / 0 | 0 / 0 | True |
| 10_10/invalid/AllIssues | 48.680 | 48.660 | 1.00× | 24 / 24 | 1 / 1 | True |
| 0_99/valid/Check | 39.560 | 44.030 | 0.90× | 0 / 0 | 0 / 0 | False |
| 0_99/valid/AllIssues | 110.400 | 109.400 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_99/invalid/Check | 45.750 | 44.980 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0_99/invalid/AllIssues | 147.100 | 146.000 | 1.01× | 16 / 16 | 1 / 1 | True |
| 99_99/valid/Check | 77.080 | 76.390 | 1.01× | 0 / 0 | 0 / 0 | True |
| 99_99/valid/AllIssues | 164.300 | 164.000 | 1.00× | 0 / 0 | 0 / 0 | True |
| 99_99/invalid/Check | 79.030 | 85.970 | 0.92× | 0 / 0 | 0 / 0 | False |
| 99_99/invalid/AllIssues | 198.700 | 195.000 | 1.02× | 24 / 24 | 1 / 1 | True |
| 0_100/valid/Check | 39.610 | 39.350 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_100/valid/AllIssues | 111.500 | 110.400 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_100/invalid/Check | 44.900 | 44.820 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0_100/invalid/AllIssues | 159.100 | 158.600 | 1.00× | 27 / 27 | 2 / 2 | True |
| 100_100/valid/Check | 79.880 | 78.250 | 1.02× | 0 / 0 | 0 / 0 | True |
| 100_100/valid/AllIssues | 168.900 | 164.200 | 1.03× | 0 / 0 | 0 / 0 | True |
| 100_100/invalid/Check | 79.640 | 79.310 | 1.00× | 0 / 0 | 0 / 0 | True |
| 100_100/invalid/AllIssues | 224.400 | 222.600 | 1.01× | 30 / 30 | 3 / 3 | True |
| 0_1024/valid/Check | 399.800 | 395.200 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_1024/valid/AllIssues | 1059.000 | 1050.000 | 1.01× | 0 / 0 | 0 / 0 | True |
| 0_1024/invalid/Check | 404.500 | 394.800 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0_1024/invalid/AllIssues | 1109.000 | 1096.000 | 1.01× | 28 / 28 | 2 / 2 | True |
| 1024_1024/valid/Check | 773.400 | 807.800 | 0.96× | 0 / 0 | 0 / 0 | False |
| 1024_1024/valid/AllIssues | 1682.000 | 1635.000 | 1.03× | 0 / 0 | 0 / 0 | True |
| 1024_1024/invalid/Check | 778.800 | 786.800 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1024_1024/invalid/AllIssues | 1677.000 | 1646.000 | 1.02× | 32 / 32 | 3 / 3 | True |

### Direct path helper

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| empty/0_9 | 16.920 | 11.880 | 1.42× | 3 / 3 | 1 / 1 | False |
| empty/9_10 | 22.750 | 22.830 | 1.00× | 4 / 4 | 1 / 1 | True |
| empty/100_1024 | 39.050 | 38.880 | 1.00× | 16 / 16 | 3 / 3 | True |
| empty/-1_9 | 29.690 | 29.300 | 1.01× | 8 / 8 | 2 / 2 | True |
| field/0_9 | 20.920 | 15.170 | 1.38× | 16 / 16 | 1 / 1 | False |
| field/9_10 | 26.040 | 26.400 | 0.99× | 16 / 16 | 1 / 1 | True |
| field/100_1024 | 45.810 | 44.540 | 1.03× | 24 / 24 | 3 / 3 | True |
| field/-1_9 | 33.730 | 33.030 | 1.02× | 16 / 16 | 2 / 2 | True |
| child/0_9 | 22.290 | 15.490 | 1.44× | 16 / 16 | 1 / 1 | False |
| child/9_10 | 26.150 | 25.730 | 1.02× | 16 / 16 | 1 / 1 | True |
| child/100_1024 | 45.200 | 44.930 | 1.01× | 32 / 32 | 3 / 3 | True |
| child/-1_9 | 33.230 | 33.530 | 0.99× | 18 / 18 | 2 / 2 | True |
| unicode/0_9 | 21.790 | 15.170 | 1.44× | 16 / 16 | 1 / 1 | False |
| unicode/9_10 | 25.790 | 25.610 | 1.01× | 16 / 16 | 1 / 1 | True |
| unicode/100_1024 | 46.650 | 46.460 | 1.00× | 32 / 32 | 3 / 3 | True |
| unicode/-1_9 | 34.450 | 34.670 | 0.99× | 18 / 18 | 2 / 2 | True |
| invalid_utf8/0_9 | 21.980 | 15.630 | 1.41× | 16 / 16 | 1 / 1 | False |
| invalid_utf8/9_10 | 27.370 | 27.300 | 1.00× | 16 / 16 | 1 / 1 | True |
| invalid_utf8/100_1024 | 47.720 | 48.340 | 0.99× | 24 / 24 | 3 / 3 | True |
| invalid_utf8/-1_9 | 34.440 | 34.280 | 1.00× | 16 / 16 | 2 / 2 | True |
| prefix_12/0_9 | 21.020 | 15.050 | 1.40× | 16 / 16 | 1 / 1 | False |
| prefix_12/9_10 | 25.020 | 25.100 | 1.00× | 16 / 16 | 1 / 1 | True |
| prefix_12/100_1024 | 46.320 | 45.890 | 1.01× | 32 / 32 | 3 / 3 | True |
| prefix_12/-1_9 | 32.890 | 33.420 | 0.98× | 18 / 18 | 2 / 2 | True |
| prefix_13/0_9 | 19.810 | 14.080 | 1.41× | 16 / 16 | 1 / 1 | False |
| prefix_13/9_10 | 25.110 | 25.550 | 0.98× | 24 / 24 | 1 / 1 | True |
| prefix_13/100_1024 | 46.600 | 46.640 | 1.00× | 32 / 32 | 3 / 3 | True |
| prefix_13/-1_9 | 33.440 | 33.580 | 1.00× | 26 / 26 | 2 / 2 | True |
| prefix_14/0_9 | 20.250 | 20.330 | 1.00× | 24 / 24 | 1 / 1 | True |
| prefix_14/9_10 | 25.160 | 25.910 | 0.97× | 24 / 24 | 1 / 1 | True |
| prefix_14/100_1024 | 46.000 | 46.540 | 0.99× | 32 / 32 | 3 / 3 | True |
| prefix_14/-1_9 | 33.630 | 33.300 | 1.01× | 26 / 26 | 2 / 2 | True |
| suffix_13/0_9 | 20.030 | 14.280 | 1.40× | 16 / 16 | 1 / 1 | False |
| suffix_13/9_10 | 26.970 | 26.580 | 1.01× | 24 / 24 | 1 / 1 | True |
| suffix_13/100_1024 | 44.830 | 45.660 | 0.98× | 32 / 32 | 3 / 3 | True |
| suffix_13/-1_9 | 34.510 | 33.830 | 1.02× | 26 / 26 | 2 / 2 | True |
| suffix_14/0_9 | 20.470 | 20.890 | 0.98× | 24 / 24 | 1 / 1 | True |
| suffix_14/9_10 | 26.440 | 26.630 | 0.99× | 24 / 24 | 1 / 1 | True |
| suffix_14/100_1024 | 46.270 | 45.830 | 1.01× | 32 / 32 | 3 / 3 | True |
| suffix_14/-1_9 | 33.840 | 34.070 | 0.99× | 26 / 26 | 2 / 2 | True |
| split_13/0_9 | 21.230 | 15.050 | 1.41× | 16 / 16 | 1 / 1 | False |
| split_13/9_10 | 27.440 | 26.810 | 1.02× | 24 / 24 | 1 / 1 | True |
| split_13/100_1024 | 45.480 | 45.500 | 1.00× | 32 / 32 | 3 / 3 | True |
| split_13/-1_9 | 34.390 | 35.300 | 0.97× | 26 / 26 | 2 / 2 | True |
| split_14/0_9 | 21.270 | 21.700 | 0.98× | 24 / 24 | 1 / 1 | True |
| split_14/9_10 | 26.230 | 26.290 | 1.00× | 24 / 24 | 1 / 1 | True |
| split_14/100_1024 | 44.930 | 44.500 | 1.01× | 32 / 32 | 3 / 3 | True |
| split_14/-1_9 | 34.830 | 34.630 | 1.01× | 26 / 26 | 2 / 2 | True |
| long/0_9 | 76.980 | 76.230 | 1.01× | 1024 / 1024 | 1 / 1 | True |
| long/9_10 | 83.160 | 80.270 | 1.04× | 1024 / 1024 | 1 / 1 | True |
| long/100_1024 | 100.400 | 101.700 | 0.99× | 1032 / 1032 | 3 / 3 | True |
| long/-1_9 | 88.780 | 88.380 | 1.00× | 1026 / 1026 | 2 / 2 | True |

### Long-slice Check repeat

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0_99/valid/Check | 39.570 | 44.370 | 0.89× | 0 / 0 | 0 / 0 | True |
| 0_99/invalid/Check | 45.830 | 45.790 | 1.00× | 0 / 0 | 0 / 0 | True |
| 99_99/valid/Check | 77.460 | 77.300 | 1.00× | 0 / 0 | 0 / 0 | True |
| 99_99/invalid/Check | 78.320 | 84.230 | 0.93× | 0 / 0 | 0 / 0 | False |
| 1024_1024/valid/Check | 776.000 | 810.300 | 0.96× | 0 / 0 | 0 / 0 | False |
| 1024_1024/invalid/Check | 773.100 | 809.800 | 0.95× | 0 / 0 | 0 / 0 | False |

## Checks and evidence

Normal tests, race tests, and vet passed in all four modules. Generation and importer checks passed. The generated files did not change. The new fragment tests also pass with the baseline helper overlaid. Tests cover the 16-byte fit boundary, split prefix and suffix lengths, long fragments, UTF-8 and arbitrary bytes, negative indices, and integer limits.

Fuzzing executed 1,446,082 path helper inputs, 240,758 mode inputs, 350,180 map inputs, and 356,711 time inputs. It found no mismatch. Correctness and fuzzing finished before timing started.

Both paired binaries share the benchmark source. The baseline overlays only `path.go` from `8766a8d`. Paired raw logs, summaries, and source/binary hashes are `bench-index-buffer-{structs,rules,maps,sizes,helper,check-controls}-2026-10-12.{txt,json,environment.json}`. All six source-hash sets match the final source. See [the profile](index-buffer-profile-before-2026-10-12.txt), [the overlay record](index-buffer-overlay-2026-10-12.json), and [the Check instruction comparison](index-buffer-check-code-2026-10-12.json).

## Full matrix refresh

The [published matrix](upstream-matrix.md) now uses this change. It has 7,680 samples and 1,536 medians, with five samples per row. All 371 benchmark input groups and 1,685 case records match the preceding matrix. The fixed differences also match.

The fresh complete struct measurements put invalid `TestKeys/AllIssues` first at 158.7 ns. Invalid `TestThreeLevelNestedStructs/AllIssues` is 155.5 ns. Invalid `TestInterfaceErrValidation/AllIssues` is 137.0 ns. The slowest standalone validation group is invalid `Maps/dive/AllIssues` at 92.96 ns.

The full refresh uses 100ms samples and is separate from the paired 500ms group measurements. Use the paired samples to assess the change. Use the fresh matrix to select the next work. Its raw log, summary, and hashes are `bench-upstream-index-buffer-2026-10-12.{txt,json,environment.json}`.
