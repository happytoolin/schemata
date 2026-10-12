# Diagnostic path speed

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `92f4201`. The final runtime change is `17f1c5f`.

The full map-uniqueness matrix put invalid map dive issue collection first among standalone validation groups at 102.4 ns per operation. A four-second CPU profile showed map traversal, path concatenation, and string replacement in that path. The profile also contained substantial system-call samples. Profile timings are not benchmark results.

Generated string map paths and JSON Schema object paths now share `EscapePointerToken`. Tokens without escape bytes return directly. A token with only one escape byte kind uses one replacement. Mixed tokens use a shared standard-library replacer. It replaces both byte kinds together and does not rescan the replacement text. Parent path concatenation stays in the caller.

The helper preserves every byte except `/` and `~`. Invalid UTF-8 is preserved. The upstream case report matches the preceding report exactly. It retains 1,685 cases, 22 acceptance differences, and four issue-list differences. Runtime statement coverage is 651 of 668 statements, or 97.46%.

## Measurements

### Captured map groups

Five serial 500ms samples per binary. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Case / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| dive/invalid/Check | 33.42 | 33.71 | 0.99× | 0 / 0 | 0 / 0 | True |
| dive/invalid/AllIssues | 98.77 | 97.87 | 1.01× | 16 / 16 | 0 / 0 | True |
| dive/valid/Check | 36.43 | 35.88 | 1.02× | 0 / 0 | 0 / 0 | True |
| dive/valid/AllIssues | 53.97 | 50.84 | 1.06× | 0 / 0 | 0 / 0 | True |
| gt/invalid/Check | 17.38 | 17.19 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/invalid/AllIssues | 62.98 | 58.14 | 1.08× | 13 / 13 | 0 / 0 | True |
| gt/valid/Check | 13.31 | 13.22 | 1.01× | 0 / 0 | 0 / 0 | True |
| gt/valid/AllIssues | 15.87 | 16.20 | 0.98× | 0 / 0 | 0 / 0 | True |

### Key inputs

Five serial 100ms samples per binary. All nine key inputs are included. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Case / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| empty/Check | 23.61 | 23.81 | 0.99× | 0 / 0 | 0 / 0 | True |
| empty/AllIssues | 54.16 | 48.40 | 1.12× | 0 / 0 | 0 / 0 | False |
| plain/Check | 25.15 | 25.84 | 0.97× | 0 / 0 | 0 / 0 | True |
| plain/AllIssues | 74.62 | 68.80 | 1.08× | 16 / 16 | 1 / 1 | False |
| slash/Check | 24.35 | 24.18 | 1.01× | 0 / 0 | 0 / 0 | True |
| slash/AllIssues | 98.53 | 101.00 | 0.98× | 24 / 24 | 2 / 2 | True |
| tilde/Check | 24.19 | 24.41 | 0.99× | 0 / 0 | 0 / 0 | True |
| tilde/AllIssues | 99.33 | 101.60 | 0.98× | 24 / 24 | 2 / 2 | True |
| both/Check | 25.19 | 24.80 | 1.02× | 0 / 0 | 0 / 0 | True |
| both/AllIssues | 135.10 | 96.94 | 1.39× | 48 / 40 | 3 / 2 | False |
| unicode/Check | 28.38 | 28.53 | 0.99× | 0 / 0 | 0 / 0 | True |
| unicode/AllIssues | 105.60 | 104.60 | 1.01× | 24 / 24 | 2 / 2 | True |
| invalid_utf8/Check | 25.43 | 24.95 | 1.02× | 0 / 0 | 0 / 0 | True |
| invalid_utf8/AllIssues | 146.50 | 146.40 | 1.00× | 48 / 48 | 4 / 4 | True |
| long/Check | 213.10 | 211.10 | 1.01× | 0 / 0 | 0 / 0 | True |
| long/AllIssues | 402.80 | 400.50 | 1.01× | 704 / 704 | 1 / 1 | True |
| long_escaped/Check | 143.70 | 144.40 | 1.00× | 0 / 0 | 0 / 0 | True |
| long_escaped/AllIssues | 2997.00 | 1255.00 | 2.39× | 1856 / 1984 | 3 / 3 | False |

### Map sizes

Five serial 100ms samples per binary. Both input states pass at zero entries. Before and after order alternates with GOMAXPROCS=1. The workstation is not CPU pinned. Sample ranges are not latency percentiles.

| Case / mode | Before ns/op | After ns/op | Before / after | Bytes before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---:|---|
| 0/valid/Check | 3.98 | 3.92 | 1.02× | 0 / 0 | 0 / 0 | True |
| 0/valid/AllIssues | 7.85 | 8.43 | 0.93× | 0 / 0 | 0 / 0 | True |
| 0/invalid/Check | 3.92 | 4.01 | 0.98× | 0 / 0 | 0 / 0 | True |
| 0/invalid/AllIssues | 7.89 | 8.48 | 0.93× | 0 / 0 | 0 / 0 | False |
| 1/valid/Check | 27.54 | 28.24 | 0.98× | 0 / 0 | 0 / 0 | True |
| 1/valid/AllIssues | 37.26 | 38.21 | 0.98× | 0 / 0 | 0 / 0 | True |
| 1/invalid/Check | 24.78 | 25.00 | 0.99× | 0 / 0 | 0 / 0 | True |
| 1/invalid/AllIssues | 70.54 | 68.19 | 1.03× | 16 / 16 | 1 / 1 | True |
| 8/valid/Check | 47.28 | 49.41 | 0.96× | 0 / 0 | 0 / 0 | True |
| 8/valid/AllIssues | 162.40 | 165.20 | 0.98× | 0 / 0 | 0 / 0 | True |
| 8/invalid/Check | 13.51 | 13.52 | 1.00× | 0 / 0 | 0 / 0 | True |
| 8/invalid/AllIssues | 456.60 | 434.00 | 1.05× | 128 / 128 | 8 / 8 | True |
| 9/valid/Check | 87.53 | 88.35 | 0.99× | 0 / 0 | 0 / 0 | True |
| 9/valid/AllIssues | 370.10 | 377.10 | 0.98× | 144 / 144 | 1 / 1 | True |
| 9/invalid/Check | 24.23 | 23.58 | 1.03× | 0 / 0 | 0 / 0 | True |
| 9/invalid/AllIssues | 625.40 | 576.00 | 1.09× | 288 / 288 | 10 / 10 | True |
| 64/valid/Check | 502.90 | 508.80 | 0.99× | 0 / 0 | 0 / 0 | True |
| 64/valid/AllIssues | 3478.00 | 3390.00 | 1.03× | 1152 / 1152 | 1 / 1 | True |
| 64/invalid/Check | 23.91 | 24.86 | 0.96× | 0 / 0 | 0 / 0 | True |
| 64/invalid/AllIssues | 5289.00 | 4906.00 | 1.08× | 2176 / 2176 | 65 / 65 | True |
| 1024/valid/Check | 8249.00 | 8000.00 | 1.03× | 0 / 0 | 0 / 0 | True |
| 1024/valid/AllIssues | 88217.00 | 88706.00 | 0.99× | 18432 / 18432 | 1 / 1 | True |
| 1024/invalid/Check | 24.26 | 24.80 | 0.98× | 0 / 0 | 0 / 0 | True |
| 1024/invalid/AllIssues | 117646.00 | 117116.00 | 1.00× | 34816 / 34816 | 1025 / 1025 | True |

Short plain and mixed-escape keys improve with disjoint ranges. Slash-only and tilde-only keys measure about 2% slower with overlapping ranges. The long escaped key improves by 2.39×. It uses 128 more bytes per operation, with the same allocation count. Most captured map group ranges overlap. Their small measured gains remain uncertain. Empty-map controls do not call the escaping helper; their small regressions are recorded in the size table. No cause was established. Integer allocation output can round fractional allocations in grouped benchmarks to zero. Zero in those rows does not prove that every case allocates nothing.

### Token helper

Both algorithms run in one binary through matching function values. Five serial 100ms samples alternate method order. These ratios describe the helper only.

| Token | Legacy ns/op | Velo ns/op | Legacy / Velo | Allocations legacy / Velo | Ranges overlap |
|---|---:|---:|---:|---:|---|
| empty | 6.61 | 2.80 | 2.36× | 0 / 0 | False |
| short | 6.66 | 3.63 | 1.83× | 0 / 0 | False |
| plain | 10.22 | 3.71 | 2.76× | 0 / 0 | False |
| unicode | 9.24 | 3.68 | 2.51× | 0 / 0 | False |
| slash | 26.70 | 24.40 | 1.09× | 1 / 1 | False |
| tilde | 25.50 | 24.29 | 1.05× | 1 / 1 | True |
| both | 50.79 | 25.40 | 2.00× | 2 / 1 | False |
| long | 21.13 | 15.02 | 1.41× | 0 / 0 | False |
| long_escaped | 2427.00 | 777.70 | 3.12× | 2 / 2 | False |

## Full matrix

The full refresh records 7,680 samples and 1,536 medians. All 371 captured input groups match the preceding matrix. Invalid map dive issue collection is 92.97 ns per operation. Invalid `gt` issue collection is 91.94 ns. The slowest complete-struct group is `TestInterfaceErrValidation/invalid/AllIssues` at 200.5 ns. It reports six nested slice issues. These full-matrix results are separate from the paired improvement tests.

The next measured target is nested slice diagnostic path construction. Complete-struct and standalone rankings now include invalid inputs. Future full runs also record the test binary hash and the example source hashes.

## Earlier candidates

The first candidate used two replacements for escaped tokens. It improved plain-key diagnostics but made single-escape keys slower in some samples. The second candidate skipped the unused replacement. One mixed-escape key still measured 4.5% slower with disjoint sample ranges. The final candidate uses the standard-library replacer for mixed tokens.

All earlier samples remain available. The first candidate is `daba99c`; its evidence uses `bench-paths-{paired,keys,sizes,confirm}` and `bench-path-tokens`. The second candidate is `feccd57`; its evidence adds `final` to those names. The final candidate uses `replacer`. All names end in `2026-10-12`.

## Validation

All four modules passed normal tests, race checks, and vet. Generation and importer checks passed. Unit tests cover ordinary and escaped tokens, replacement-looking input, Unicode, invalid UTF-8, and all 256 byte values at each position in three seed strings. Token fuzzing checked 1,515,323 inputs. Map fuzzing checked 366,553 inputs. Neither found a mismatch. Correctness and fuzzing finished before timing.

## Reproduce

The baseline native binary uses an overlay with the generated validators and `schema.go` from `92f4201`. The new helper exists in that binary but is unused by baseline map and schema paths. The key benchmark is shared by both binaries. `bench-paths-baseline-overlay-2026-10-12.json` records the old file hashes and shared benchmark hash. Each paired environment file records both binary hashes and the current source hashes.

Build matching test binaries from those sources. Run the paired script from the validator benchmark module.

```sh
python3 ../../scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit 92f4201 \
  --bench '^BenchmarkUpstreamMaps$/^(dive|gt)$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/paths-paired.txt
python3 ../../scripts/bench-summary.py /tmp/paths-paired.txt
```

Use `--bench ^BenchmarkMapPathKeys$ --benchtime 100ms` for key inputs. Use `--bench ^BenchmarkMapSizes$ --benchtime 100ms` for map sizes. The token microbenchmark runs `BenchmarkPointerTokens` in the root module. It compares both algorithms in one binary through matching function values. Alternate Legacy/Velo order for each of five serial 100ms runs. Its ratios describe the helper only.

The full matrix uses `bench-upstream-paths-2026-10-12.*`. Its optimization summary ranks valid and invalid issue-collection groups. Complete structs have a separate ranking because each input can run several validations. Timing logs are kept outside `docs/research`.
