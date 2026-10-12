# Map uniqueness speed

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `71c69f1`. The change is `9863f9d`.

The map-buffer matrix measured valid map uniqueness issue collection at 51.03 ns per operation. A CPU profile of its valid boolean group put 43.18% of samples in map iterator advance and its callees. Iterator setup also took 11.11%. Pointer values still used a temporary map.

Both map uniqueness helpers now return directly for zero or one entry. Small pointer maps copy the pointed-to values into an eight-entry stack buffer. They use the existing slice uniqueness helper. Duplicate nil pointers fail before the slice check. Nil remains distinct from a zero value. Larger maps retain the temporary-map path. Value iteration uses `maps.Values`.

The case report matches the previous report exactly. It retains 1,685 cases, 22 acceptance differences, and four issue-list differences. Runtime statement coverage is 643 of 660 statements, or 97.42%.

## Paired groups

Each row uses five serial 500ms samples with GOMAXPROCS=1. Before and after order alternates. The workstation was not CPU pinned. Sample ranges are not latency percentiles.

| State / mode | Before ns/op | After ns/op | Before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---|
| invalid/Check | 45.37 | 38.14 | 1.19× | 0 / 0 | True |
| invalid/AllIssues | 46.52 | 40.04 | 1.16× | 0 / 0 | False |
| valid/Check | 50.10 | 34.67 | 1.45× | 0 / 0 | False |
| valid/AllIssues | 51.25 | 36.26 | 1.41× | 0 / 0 | False |

The valid group improves in both modes. Invalid issue collection also improves. The invalid boolean ranges overlap. Both versions report zero allocations for these small captured maps.

## Individual inputs

These tests include all 15 captured map uniqueness inputs. Each row uses five serial 100ms samples. The scalar map cases remain within their previous ranges. Distinct pointer values and the single nil value show the largest gains.

| Case | Before ns/op | After ns/op | Before / after | Ranges overlap |
|---|---:|---:|---:|---|
| TestUniqueValidation:11450:run-33 | 33.20 | 33.53 | 0.99× | True |
| TestUniqueValidation:11450:run-34 | 30.28 | 30.99 | 0.98× | True |
| TestUniqueValidation:11450:run-35 | 31.20 | 31.35 | 1.00× | True |
| TestUniqueValidation:11450:run-38 | 30.45 | 30.78 | 0.99× | True |
| TestUniqueValidation:11450:run-39 | 31.14 | 31.07 | 1.00× | True |
| TestUniqueValidation:11450:run-40 | 32.05 | 32.32 | 0.99× | True |
| TestUniqueValidation:11450:run-43 | 44.96 | 33.58 | 1.34× | True |
| TestUniqueValidation:11450:run-44 | 55.15 | 33.56 | 1.64× | False |
| TestUniqueValidation:11450:run-45 | 39.37 | 32.39 | 1.22× | False |
| TestUniqueValidation:11450:run-46 | 47.89 | 31.57 | 1.52× | False |
| TestUniqueValidation:11450:run-47 | 50.09 | 31.51 | 1.59× | False |
| TestUniqueValidation:11450:run-48 | 58.43 | 31.23 | 1.87× | False |
| TestUniqueValidationNilPtrSlice:11666:run-1 | 34.09 | 28.28 | 1.21× | False |
| TestUniqueValidationNilPtrSlice:11674:run-1 | 34.32 | 1.83 | 18.74× | False |
| TestUniqueValidationNilPtrSlice:11683:run-1 | 43.67 | 32.39 | 1.35× | False |

## Pointer map sizes

These tests use integer keys and pointed-to integer values. The invalid input repeats the zero value when the map has at least two entries. Both states pass at zero and one entry. Each row uses five serial 100ms samples.

| Entries / input state | Before ns/op | After ns/op | Before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---|
| 0/valid | 10.28 | 1.82 | 5.65× | 0 / 0 | False |
| 0/invalid | 10.21 | 1.80 | 5.67× | 0 / 0 | False |
| 1/valid | 35.70 | 1.79 | 19.92× | 0 / 0 | False |
| 1/invalid | 35.43 | 1.81 | 19.57× | 0 / 0 | False |
| 8/valid | 93.84 | 44.70 | 2.10× | 0 / 0 | False |
| 8/invalid | 66.63 | 42.58 | 1.56× | 0 / 0 | False |
| 9/valid | 297.60 | 300.20 | 0.99× | 3 / 3 | True |
| 9/invalid | 252.60 | 252.90 | 1.00× | 3 / 3 | True |
| 64/valid | 1795.00 | 1839.00 | 0.98× | 3 / 3 | True |
| 64/invalid | 1424.00 | 1440.00 | 0.99× | 3 / 3 | True |
| 1024/valid | 28114.00 | 28204.00 | 1.00× | 5 / 5 | True |
| 1024/invalid | 19184.00 | 20051.00 | 0.96× | 5 / 5 | True |

The eight-entry valid test improves by 2.10×. All larger-map sample ranges overlap. Their allocation counts remain unchanged. Duplicate detection in large maps can stop at different entries because Go map order varies.

## Validation

All four modules passed normal tests, race checks, and vet. Generation and importer checks passed. Boundary tests cover 0, 1, 2, 7, 8, 9, 32, 64, and 1,024 entries. They check distinct values, duplicate pointed-to values, nil versus zero, and duplicate nil values. Pointed-to NaNs still compare unequal. Map fuzzing tested 208,787 inputs and found no mismatch. Correctness and fuzzing finished before timing.

## Reproduce

Both binaries use the same new individual-input and size benchmarks. The baseline build uses a Go overlay with `map.go` from `71c69f1`. Other runtime code matches. The JSON stores the baseline source hash and shared benchmark hash. Each environment file stores both binary hashes.

Build matching validator test binaries with that overlay or use separate source directories. Run the paired script from the validator benchmark module.

```sh
python3 ../../scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit 71c69f1 \
  --bench '^BenchmarkUpstreamMaps$/^unique$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/map-unique-paired.txt
python3 ../../scripts/bench-summary.py /tmp/map-unique-paired.txt
```

Use `--bench ^BenchmarkMapUniqueCases$ --benchtime 100ms` for captured inputs. Use `--bench ^BenchmarkMapPointerSizes$ --benchtime 100ms` for sizes. Evidence files use `bench-map-unique-{paired,cases,sizes}-2026-10-12.*`. The full matrix uses `bench-upstream-map-unique-2026-10-12.*`.
