# Email and HTTP URL speed

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. PR #1 merged into `feat/upstream-validation-coverage` at `89ddde8`. These changes use that merged code as their base.

`Email` accepts unchanged unquoted dot-atoms, including valid multibyte UTF-8, without constructing a mail address. Empty local or domain parts fail directly. The mail parser handles other syntax. `HTTPURL` scans a plain host and optional decimal port once. Common lowercase schemes use prefix checks. Uppercase schemes, queries and fragments keep the same acceptance. Bracketed hosts and path or fragment escapes still use `net/url.Parse`. Raw query escapes remain unchecked, as in that parser.

The public contracts are unchanged. The saved corpus still has 1,685 cases. It retains the same 22 acceptance differences and four issue-list differences. Runtime statement coverage is 97.33%, or 620 of 637 statements.

## Paired results

The baseline binary uses `117ce84`. The final source is `fb19d9c`. Both binaries use the same captured inputs and shared model shapes. Each row is the median of five serial 500ms samples with GOMAXPROCS=1. Before and after order alternates by round. Correctness and fuzz runs finished before timing. The workstation was not CPU pinned. Ranges are sample ranges, not latency percentiles.

| Rule / state / mode | Before ns/op | After ns/op | Before / after | Sample ranges overlap |
|---|---:|---:|---:|---|
| email/invalid/Check | 275.80 | 247.70 | 1.11× | True |
| email/invalid/AllIssues | 279.70 | 251.80 | 1.11× | False |
| email/valid/Check | 157.50 | 43.57 | 3.61× | False |
| email/valid/AllIssues | 156.80 | 43.28 | 3.62× | False |
| http_url/invalid/Check | 110.10 | 22.97 | 4.79× | False |
| http_url/invalid/AllIssues | 112.60 | 26.27 | 4.29× | False |
| http_url/valid/Check | 120.90 | 24.86 | 4.86× | False |
| http_url/valid/AllIssues | 121.10 | 25.47 | 4.75× | False |

The valid email group drops from three reported allocations per operation to zero. The valid URL group drops from 101 averaged bytes per operation to zero. Its old allocation average was below one and displayed as zero. Use the individual input rows for exact allocation counts.

## Individual inputs

This table includes all 55 equivalent address cases. Each result uses five serial 100ms samples. It includes inputs that slowed. The simple ASCII email cases add about 2 ns. Several URLs with a simple path add 3–5 ns. URLs with no path and the formerly parsed host, port, query and fragment inputs improve. Choose the input mix before applying these group ratios to an application.

| Case | Before ns/op | After ns/op | Before / after | Before / after allocs/op |
|---|---:|---:|---:|---:|
| email/TestEmail:9612:run-1 | 12.97 | 15.31 | 0.85× | 0 / 0 |
| email/TestEmail:9616:run-1 | 192.30 | 31.43 | 6.12× | 5 / 0 |
| email/TestEmail:9620:run-1 | 193.60 | 48.45 | 4.00× | 5 / 0 |
| email/TestEmail:9624:run-1 | 192.70 | 48.59 | 3.97× | 5 / 0 |
| email/TestEmail:9628:run-1 | 209.40 | 59.33 | 3.53× | 5 / 0 |
| email/TestEmail:9632:run-1 | 166.20 | 24.48 | 6.79× | 5 / 0 |
| email/TestEmail:9641:run-1 | 290.20 | 281.80 | 1.03× | 10 / 10 |
| email/TestEmail:9646:run-1 | 304.10 | 299.50 | 1.02× | 10 / 10 |
| email/TestEmail:9651:run-1 | 467.70 | 463.70 | 1.01× | 17 / 17 |
| email/TestEmail:9655:run-1 | 18.14 | 4.17 | 4.35× | 1 / 0 |
| email/TestEmail:9665:run-1 | 262.10 | 265.20 | 0.99× | 10 / 10 |
| email/TestEmail:9670:run-1 | 206.80 | 5.09 | 40.59× | 8 / 0 |
| email/TestEmail:9679:run-1 | 264.50 | 260.70 | 1.01× | 9 / 9 |
| http_url/TestHttpUrl:9008:run-1 | 133.20 | 15.20 | 8.76× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-2 | 12.95 | 7.19 | 1.80× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-3 | 133.90 | 16.98 | 7.89× | 2 / 0 |
| http_url/TestHttpUrl:9008:run-4 | 13.27 | 7.59 | 1.75× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-5 | 91.19 | 7.68 | 11.88× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-6 | 14.81 | 18.20 | 0.81× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-7 | 147.40 | 24.54 | 6.01× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-8 | 12.87 | 17.73 | 0.73× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-9 | 149.90 | 19.67 | 7.62× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-10 | 111.30 | 9.32 | 11.94× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-11 | 105.70 | 10.93 | 9.67× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-12 | 120.50 | 10.23 | 11.78× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-14 | 13.20 | 18.39 | 0.72× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-15 | 149.50 | 18.78 | 7.96× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-16 | 148.40 | 18.12 | 8.19× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-17 | 150.00 | 20.49 | 7.32× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-18 | 130.20 | 17.34 | 7.51× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-19 | 160.50 | 25.74 | 6.24× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-20 | 64.09 | 4.00 | 16.03× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-21 | 88.48 | 7.51 | 11.78× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-22 | 108.80 | 9.11 | 11.94× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-23 | 87.12 | 6.92 | 12.60× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-24 | 76.99 | 5.29 | 14.55× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-25 | 108.10 | 10.50 | 10.30× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-26 | 143.10 | 21.01 | 6.81× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-27 | 146.10 | 18.22 | 8.02× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-28 | 143.30 | 18.23 | 7.86× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-29 | 144.30 | 17.05 | 8.46× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-30 | 185.80 | 20.82 | 8.92× | 2 / 0 |
| http_url/TestHttpUrl:9008:run-31 | 16.56 | 20.18 | 0.82× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-32 | 142.00 | 20.89 | 6.80× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-33 | 146.90 | 23.11 | 6.36× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-34 | 76.87 | 9.39 | 8.19× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-35 | 131.70 | 11.68 | 11.28× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-36 | 113.30 | 11.50 | 9.85× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-37 | 87.94 | 8.25 | 10.66× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-38 | 97.67 | 9.10 | 10.74× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-39 | 68.43 | 5.81 | 11.78× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-40 | 92.08 | 89.51 | 1.03× | 1 / 1 |
| http_url/TestHttpUrl:9008:run-41 | 110.10 | 107.00 | 1.03× | 1 / 1 |
| http_url/TestHttpUrl:9008:run-42 | 12.48 | 7.61 | 1.64× | 0 / 0 |
| email/TestStructOnlyValidation:6989:run-10 | 20.60 | 22.71 | 0.91× | 0 / 0 |

## Measurement controls

The Text fixture has no email or URL field. It is an unaffected control, not an address request benchmark. Its five paired 500ms samples are in `bench-addresses-control-2026-10-12.*`. The full upstream matrix includes complete structs that contain email checks.

The first candidate is preserved in `2856370`. Its paired, confirmation and input logs use `bench-addresses-paired`, `bench-addresses-confirm` and `bench-addresses-cases-paired`. The first 500ms run has wide ranges under workstation load. The 1s confirmation also records a gain. The final change removes repeated authority splits and restores cheap common scheme checks. Use the final logs above to assess the current code.

## Validation

All four modules passed `go test ./...`, `go test -race ./...`, and `go vet ./...`. Generator and importer checks passed. Byte mutation tests compare email and URL results directly with the Go parsers. The final helper fuzz runs tested 1,200,787 email inputs and 1,138,831 URL inputs. The final upstream mode fuzz run tested 345,290 inputs. None found a new difference. Root runtime dependencies remain limited to the standard library.

## Reproduce

Build the validator test binary at `117ce84` and `fb19d9c` in separate source directories. Use the same Go toolchain. Then run from the repository root.

```sh
python3 scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit 117ce84 \
  --bench '^BenchmarkUpstreamRules$/^(email|http_url)$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/addresses-paired.txt
python3 scripts/bench-summary.py /tmp/addresses-paired.txt
```

Use `--bench '^BenchmarkAddressCases$' --benchtime 100ms` for individual inputs. The paired runner refuses to overwrite evidence. Its environment file stores source and binary hashes. Run `scripts/bench-upstream.sh` and `scripts/build-upstream-matrix.py` to refresh the full matrix.
