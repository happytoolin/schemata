# Map entry path reuse

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `cddeb5e`. The generator change is `03fe0d2`.

The preceding full matrix measured `TestKeys/invalid/AllIssues` at 188.2 ns per call. This was the slowest complete struct group. Two of its three inputs report a key error and a value error at each of two map entries. The previous generated code constructed each entry path twice.

`AppendIssues` now creates an entry path at the first failed rule and reuses it for another failure at that entry. The generator selects this code only when key rules and value rules can both fail before child traversal. The path variable belongs to one loop iteration. Child fields, indices, and map keys clear that reuse. Valid entries do not construct paths. `Check` and `Validate` retain their prior traversal.

The case report matches the preceding report exactly. All 1,685 inputs retain their acceptance and issue results. There are still 22 acceptance differences and four issue-list differences. Combined runtime statement coverage remains 655 of 672 statements, or 97.47%.

## Measurements

Five samples per binary, with serial alternating before/after order and GOMAXPROCS=1. Complete struct and map groups use 500ms samples. Individual cases, map sizes, and key inputs use 100ms samples. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

The captured invalid `TestKeys` group improves from 188.5 to 164.5 ns, or 1.15×. Reported memory drops from 53 to 26 B/op. Its two repeated-path inputs drop from four allocations to two. The six individual repeated-path cases improve by 1.18 to 1.24×. Their sample ranges do not overlap. Invalid map `gt` improves from 59.83 to 52.54 ns, or 1.14×.

Go reports whole-number allocation counts for a cycling group. The invalid `TestKeys` group cycles one zero-allocation input and two inputs with path allocations. Its reported allocation count falls from 2 to 1 per operation. The per-input averages fall from 8/3 to 4/3. The map `gt` group reports zero allocs/op despite some inputs allocating. Individual case rows show the exact per-input counts.

Valid controls, map size controls, and the other complete struct groups have overlapping sample ranges. Two small `Check` controls have slower medians with nonoverlapping ranges: `TestKeys:11850:run-7` rises from 1.786 to 1.845 ns, and `TestKeys:11913:run-5` rises from 1.804 to 1.844 ns. The change does not emit path reuse in `Check`. These measurements do not establish a cause. All samples remain in the evidence.

### Complete structs

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/Check | 4.948 | 4.931 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/invalid/AllIssues | 174.700 | 175.900 | 0.99× | 96 / 96 | 6 / 6 | True |
| TestInterfaceErrValidation/valid/Check | 4.481 | 4.443 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestInterfaceErrValidation/valid/AllIssues | 5.241 | 5.205 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/Check | 21.620 | 22.010 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys/invalid/AllIssues | 188.500 | 164.500 | 1.15× | 53 / 26 | 2 / 1 | False |
| TestKeys/valid/Check | 80.050 | 80.570 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys/valid/AllIssues | 101.700 | 102.700 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/Check | 53.010 | 52.890 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/invalid/AllIssues | 160.400 | 161.100 | 1.00× | 32 / 32 | 1 / 1 | True |
| TestThreeLevelNestedStructs/valid/Check | 64.570 | 65.630 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestThreeLevelNestedStructs/valid/AllIssues | 92.330 | 93.470 | 0.99× | 0 / 0 | 0 / 0 | True |

### Map validation groups

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 33.060 | 33.320 | 0.99× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 95.250 | 95.420 | 1.00× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.600 | 36.860 | 0.99× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 51.240 | 51.040 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/invalid/Check | 17.260 | 17.390 | 0.99× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 59.830 | 52.540 | 1.14× | 13 / 8 | 0 / 0 | False |
| gt/valid/Check | 13.150 | 13.090 | 1.00× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.970 | 16.090 | 0.99× | 0 / 0 | 0 / 0 | True |
| required/invalid/Check | 23.020 | 22.880 | 1.01× | 0 / 0 | 0 / 0 | True |
| required/invalid/AllIssues | 62.830 | 62.430 | 1.01× | 10 / 10 | 0 / 0 | True |
| required/valid/Check | 4.679 | 4.694 | 1.00× | 0 / 0 | 0 / 0 | True |
| required/valid/AllIssues | 5.824 | 5.852 | 1.00× | 0 / 0 | 0 / 0 | True |

### All imported TestKeys inputs

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| TestKeys:11831:run-1/Check | 1.807 | 1.820 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-1/AllIssues | 20.740 | 21.020 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/Check | 1.815 | 1.819 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-2/AllIssues | 8.595 | 8.501 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-3/Check | 1.799 | 1.809 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-3/AllIssues | 2.436 | 2.470 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/Check | 1.815 | 1.821 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-4/AllIssues | 7.712 | 7.918 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/Check | 1.796 | 1.819 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-5/AllIssues | 2.478 | 2.467 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/Check | 1.801 | 1.824 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-6/AllIssues | 7.586 | 7.687 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-7/Check | 1.790 | 1.802 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11831:run-7/AllIssues | 2.421 | 2.431 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/Check | 74.950 | 75.230 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-1/AllIssues | 93.260 | 94.310 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/Check | 25.770 | 26.260 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-2/AllIssues | 35.840 | 37.000 | 0.97× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/Check | 1.806 | 1.819 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-3/AllIssues | 1.846 | 1.854 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/Check | 25.730 | 25.750 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-4/AllIssues | 31.580 | 32.120 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/Check | 1.793 | 1.837 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-5/AllIssues | 1.851 | 1.878 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/Check | 26.070 | 26.360 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-6/AllIssues | 29.350 | 29.710 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11850:run-7/Check | 1.786 | 1.845 | 0.97× | 0 / 0 | 0 / 0 | False |
| TestKeys:11850:run-7/AllIssues | 1.842 | 1.878 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/Check | 24.020 | 24.490 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-1/AllIssues | 239.900 | 197.700 | 1.21× | 80 / 40 | 4 / 2 | False |
| TestKeys:11856:run-2/Check | 23.880 | 23.920 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-2/AllIssues | 110.500 | 91.680 | 1.21× | 48 / 24 | 2 / 1 | False |
| TestKeys:11856:run-3/Check | 1.805 | 1.818 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-3/AllIssues | 1.868 | 1.861 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/Check | 23.820 | 23.610 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-4/AllIssues | 88.240 | 72.790 | 1.21× | 32 / 16 | 2 / 1 | False |
| TestKeys:11856:run-5/Check | 1.801 | 1.824 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-5/AllIssues | 1.863 | 1.877 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/Check | 26.010 | 26.220 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-6/AllIssues | 29.650 | 30.020 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/Check | 1.793 | 1.829 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11856:run-7/AllIssues | 1.869 | 1.863 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/Check | 23.950 | 24.220 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-1/AllIssues | 240.700 | 203.300 | 1.18× | 80 / 40 | 4 / 2 | False |
| TestKeys:11913:run-2/Check | 23.860 | 23.700 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-2/AllIssues | 111.400 | 91.500 | 1.22× | 48 / 24 | 2 / 1 | False |
| TestKeys:11913:run-3/Check | 1.819 | 1.809 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-3/AllIssues | 1.872 | 1.852 | 1.01× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/Check | 23.750 | 23.750 | 1.00× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-4/AllIssues | 90.840 | 72.990 | 1.24× | 32 / 16 | 2 / 1 | False |
| TestKeys:11913:run-5/Check | 1.804 | 1.844 | 0.98× | 0 / 0 | 0 / 0 | False |
| TestKeys:11913:run-5/AllIssues | 1.863 | 1.875 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/Check | 25.790 | 26.220 | 0.98× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-6/AllIssues | 29.360 | 29.760 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/Check | 1.820 | 1.830 | 0.99× | 0 / 0 | 0 / 0 | True |
| TestKeys:11913:run-7/AllIssues | 1.864 | 1.863 | 1.00× | 0 / 0 | 0 / 0 | True |

### Map sizes

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0/valid/Check | 3.985 | 4.017 | 0.99× | 0 / 0 | 0 / 0 | True |
| 0/valid/AllIssues | 8.302 | 8.340 | 1.00× | 0 / 0 | 0 / 0 | True |
| 0/invalid/Check | 4.124 | 3.996 | 1.03× | 0 / 0 | 0 / 0 | True |
| 0/invalid/AllIssues | 8.326 | 8.412 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1/valid/Check | 27.740 | 27.900 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1/valid/AllIssues | 37.340 | 37.460 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1/invalid/Check | 24.030 | 23.700 | 1.01× | 0 / 0 | 0 / 0 | True |
| 1/invalid/AllIssues | 68.420 | 67.730 | 1.01× | 16 / 16 | 1 / 1 | True |
| 8/valid/Check | 47.080 | 48.700 | 0.97× | 0 / 0 | 0 / 0 | True |
| 8/valid/AllIssues | 160.300 | 160.400 | 1.00× | 0 / 0 | 0 / 0 | True |
| 8/invalid/Check | 13.690 | 13.360 | 1.02× | 0 / 0 | 0 / 0 | True |
| 8/invalid/AllIssues | 419.000 | 411.300 | 1.02× | 128 / 128 | 8 / 8 | True |
| 9/valid/Check | 88.030 | 87.780 | 1.00× | 0 / 0 | 0 / 0 | True |
| 9/valid/AllIssues | 368.500 | 363.000 | 1.02× | 144 / 144 | 1 / 1 | True |
| 9/invalid/Check | 23.280 | 23.280 | 1.00× | 0 / 0 | 0 / 0 | True |
| 9/invalid/AllIssues | 592.000 | 585.400 | 1.01× | 288 / 288 | 10 / 10 | True |
| 64/valid/Check | 499.700 | 507.300 | 0.99× | 0 / 0 | 0 / 0 | True |
| 64/valid/AllIssues | 3296.000 | 3360.000 | 0.98× | 1152 / 1152 | 1 / 1 | True |
| 64/invalid/Check | 23.310 | 23.180 | 1.01× | 0 / 0 | 0 / 0 | True |
| 64/invalid/AllIssues | 4915.000 | 4841.000 | 1.02× | 2176 / 2176 | 65 / 65 | True |
| 1024/valid/Check | 8028.000 | 7942.000 | 1.01× | 0 / 0 | 0 / 0 | True |
| 1024/valid/AllIssues | 87866.000 | 88985.000 | 0.99× | 18432 / 18432 | 1 / 1 | True |
| 1024/invalid/Check | 24.000 | 24.030 | 1.00× | 0 / 0 | 0 / 0 | True |
| 1024/invalid/AllIssues | 115995.000 | 113764.000 | 1.02× | 34816 / 34816 | 1025 / 1025 | True |

### Map key paths

| Input / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| empty/Check | 23.780 | 23.860 | 1.00× | 0 / 0 | 0 / 0 | True |
| empty/AllIssues | 48.590 | 43.300 | 1.12× | 0 / 0 | 0 / 0 | False |
| plain/Check | 25.840 | 25.630 | 1.01× | 0 / 0 | 0 / 0 | True |
| plain/AllIssues | 69.930 | 69.850 | 1.00× | 16 / 16 | 1 / 1 | True |
| slash/Check | 24.270 | 24.210 | 1.00× | 0 / 0 | 0 / 0 | True |
| slash/AllIssues | 100.900 | 101.200 | 1.00× | 24 / 24 | 2 / 2 | True |
| tilde/Check | 24.850 | 24.580 | 1.01× | 0 / 0 | 0 / 0 | True |
| tilde/AllIssues | 100.900 | 101.200 | 1.00× | 24 / 24 | 2 / 2 | True |
| both/Check | 25.330 | 25.680 | 0.99× | 0 / 0 | 0 / 0 | True |
| both/AllIssues | 98.620 | 97.160 | 1.02× | 40 / 40 | 2 / 2 | True |
| unicode/Check | 28.400 | 28.110 | 1.01× | 0 / 0 | 0 / 0 | True |
| unicode/AllIssues | 105.800 | 104.900 | 1.01× | 24 / 24 | 2 / 2 | True |
| invalid_utf8/Check | 25.360 | 25.500 | 0.99× | 0 / 0 | 0 / 0 | True |
| invalid_utf8/AllIssues | 149.200 | 104.500 | 1.43× | 48 / 24 | 4 / 2 | False |
| long/Check | 213.800 | 215.200 | 0.99× | 0 / 0 | 0 / 0 | True |
| long/AllIssues | 424.100 | 404.700 | 1.05× | 704 / 704 | 1 / 1 | True |
| long_escaped/Check | 147.100 | 145.100 | 1.01× | 0 / 0 | 0 / 0 | False |
| long_escaped/AllIssues | 1326.000 | 1284.000 | 1.03× | 1984 / 1984 | 3 / 3 | True |

## Checks and evidence

Normal tests, race tests, and vet passed in the root, validator, schema, and approaches modules. Generation and importer checks passed. Added tests cover key and value failures at one path, escaped keys, nil pointers, child fields, child indices, issue limits, and valid calls after invalid calls. The generator tests reject unnecessary path variables for omission-only rules and child-only traversal.

The final fuzz runs executed 321,128 mode inputs, 407,565 map inputs, and 359,720 time inputs. They found no mismatch. These correctness runs finished before timing started.

A four-second profile of the old invalid TestKeys group put 11.84% of samples in string concatenation and its callees. Map iterator next and initialization had cumulative costs of 14.61% and 6.30%. `kevent` and `madvise` together took 44.33% of samples. This profile has substantial system noise. It selected work to inspect; it is not speedup evidence. See [the profile](map-path-reuse-profile-before-2026-10-12.txt) and [the six repeated-path case records](map-path-reuse-duplicate-path-cases-2026-10-12.json).

Paired raw logs, summaries, and source/binary hashes are stored as `bench-map-paths-{structs,maps,cases,sizes,keys}-2026-10-12.{txt,json,environment.json}`. Both binaries use the same benchmark harness. The baseline binary overlays the generated validators from `cddeb5e`; the after binary uses `03fe0d2`. The new example model is a correctness fixture and is not added to the upstream corpus.

The runtime library has no added statements or dependencies. This change adds generator code and an example fixture. It does not reduce total Go source lines. Generated key and value paths keep the same acceptance, first-error order, sorted traversal, and issue limits.

## Full matrix refresh

The [published matrix](upstream-matrix.md) now uses this change. The refresh has 7,680 samples and 1,536 medians, with five samples per row. Its 371 benchmark input groups match the preceding matrix exactly. The case records, fixed differences, and coverage counts also match.

The fresh complete struct measurements put invalid `TestInterfaceErrValidation/AllIssues` first at 172.3 ns. Invalid `TestThreeLevelNestedStructs/AllIssues` is 160.1 ns. Invalid `TestKeys/AllIssues` is 155.6 ns. The slowest standalone validation group is invalid `Maps/dive/AllIssues` at 94.91 ns.

The full refresh uses 100ms samples and is a separate experiment from the paired 500ms group measurements. Use the paired measurements to assess this change. Use the fresh matrix to select the next case. Its raw log, summary, and hashes are `bench-upstream-map-paths-2026-10-12.{txt,json,environment.json}`.
