# Email and HTTP URL speed

This report records the first address speed phase. See [invalid email syntax speed](email-reject-speed-2026-10-12.md) for the later parser rejection change.

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. PR #1 merged into `feat/upstream-validation-coverage` at `89ddde8`. These changes use that merged code as their base.

`Email` accepts unchanged unquoted dot-atoms, including valid multibyte UTF-8, without constructing a mail address. Empty local or domain parts fail directly. The mail parser handles other syntax. `HTTPURL` scans a plain host and optional decimal port once. Common lowercase schemes use prefix checks. Uppercase schemes, queries and fragments keep the same acceptance. Bracketed hosts and path or fragment escapes still use `net/url.Parse`. Raw query escapes remain unchecked, as in that parser.

URL scheme matching also checks the ASCII byte length. Its regression tests cover every Unicode simple-fold variant of `http` and `https`.

The public contracts are unchanged. The saved corpus still has 1,685 cases. It retains the same 22 acceptance differences and four issue-list differences. Runtime statement coverage is 97.34%, or 623 of 640 statements.

## Paired results

The baseline binary uses `117ce84`. The final source is `1b68c7c`. Both binaries use the same captured inputs and shared model shapes. Each row is the median of five serial 500ms samples with GOMAXPROCS=1. Before and after order alternates by round. Correctness and fuzz runs finished before timing. The workstation was not CPU pinned. Ranges are sample ranges, not latency percentiles.

| Rule / state / mode | Before ns/op | After ns/op | Before / after | Sample ranges overlap |
|---|---:|---:|---:|---|
| email/invalid/Check | 296.10 | 243.70 | 1.22× | True |
| email/invalid/AllIssues | 287.20 | 248.80 | 1.15× | True |
| email/valid/Check | 163.10 | 42.61 | 3.83× | False |
| email/valid/AllIssues | 202.10 | 42.96 | 4.70× | False |
| http_url/invalid/Check | 122.60 | 22.42 | 5.47× | False |
| http_url/invalid/AllIssues | 119.20 | 25.82 | 4.62× | False |
| http_url/valid/Check | 123.90 | 25.19 | 4.92× | False |
| http_url/valid/AllIssues | 122.10 | 25.57 | 4.78× | False |

The valid email group drops from three reported allocations per operation to zero. The valid URL group drops from 101 averaged bytes per operation to zero. Its old allocation average was below one and displayed as zero. Use the individual input rows for exact allocation counts.

## Individual inputs

This table includes all 55 equivalent address cases. Each result uses five serial 100ms samples. It includes inputs that slowed. The simple ASCII email cases add about 2 ns. Several URLs with a simple path add 3–5 ns. URLs with no path and the formerly parsed host, port, query and fragment inputs improve. Choose the input mix before applying these group ratios to an application.

| Case | Before ns/op | After ns/op | Before / after | Before / after allocs/op |
|---|---:|---:|---:|---:|
| email/TestEmail:9612:run-1 | 13.19 | 14.82 | 0.89× | 0 / 0 |
| email/TestEmail:9616:run-1 | 194.20 | 31.62 | 6.14× | 5 / 0 |
| email/TestEmail:9620:run-1 | 196.30 | 47.68 | 4.12× | 5 / 0 |
| email/TestEmail:9624:run-1 | 197.90 | 49.53 | 4.00× | 5 / 0 |
| email/TestEmail:9628:run-1 | 239.90 | 59.41 | 4.04× | 5 / 0 |
| email/TestEmail:9632:run-1 | 184.90 | 23.89 | 7.74× | 5 / 0 |
| email/TestEmail:9641:run-1 | 302.70 | 295.80 | 1.02× | 10 / 10 |
| email/TestEmail:9646:run-1 | 328.40 | 302.10 | 1.09× | 10 / 10 |
| email/TestEmail:9651:run-1 | 495.50 | 476.70 | 1.04× | 17 / 17 |
| email/TestEmail:9655:run-1 | 20.05 | 4.26 | 4.71× | 1 / 0 |
| email/TestEmail:9665:run-1 | 284.70 | 269.80 | 1.06× | 10 / 10 |
| email/TestEmail:9670:run-1 | 224.70 | 4.79 | 46.88× | 8 / 0 |
| email/TestEmail:9679:run-1 | 275.50 | 263.80 | 1.04× | 9 / 9 |
| http_url/TestHttpUrl:9008:run-1 | 135.70 | 15.57 | 8.72× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-2 | 13.47 | 7.86 | 1.71× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-3 | 141.30 | 16.64 | 8.49× | 2 / 0 |
| http_url/TestHttpUrl:9008:run-4 | 13.64 | 7.78 | 1.75× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-5 | 94.74 | 8.02 | 11.81× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-6 | 14.92 | 18.84 | 0.79× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-7 | 156.40 | 26.15 | 5.98× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-8 | 13.49 | 18.20 | 0.74× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-9 | 154.20 | 20.55 | 7.50× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-10 | 113.40 | 8.03 | 14.12× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-11 | 109.30 | 9.70 | 11.27× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-12 | 129.30 | 9.76 | 13.25× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-14 | 13.60 | 18.96 | 0.72× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-15 | 154.00 | 18.63 | 8.27× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-16 | 152.20 | 18.74 | 8.12× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-17 | 155.60 | 21.17 | 7.35× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-18 | 135.40 | 17.86 | 7.58× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-19 | 172.40 | 27.68 | 6.23× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-20 | 65.78 | 4.37 | 15.07× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-21 | 90.58 | 6.18 | 14.66× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-22 | 113.20 | 7.85 | 14.42× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-23 | 92.19 | 7.22 | 12.77× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-24 | 81.44 | 5.66 | 14.40× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-25 | 108.30 | 9.72 | 11.14× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-26 | 147.00 | 21.39 | 6.87× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-27 | 157.10 | 18.28 | 8.59× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-28 | 148.90 | 19.14 | 7.78× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-29 | 153.90 | 18.89 | 8.15× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-30 | 200.00 | 21.44 | 9.33× | 2 / 0 |
| http_url/TestHttpUrl:9008:run-31 | 16.58 | 21.00 | 0.79× | 0 / 0 |
| http_url/TestHttpUrl:9008:run-32 | 149.90 | 21.79 | 6.88× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-33 | 169.50 | 24.27 | 6.98× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-34 | 86.14 | 9.99 | 8.63× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-35 | 145.40 | 9.32 | 15.59× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-36 | 114.60 | 8.93 | 12.83× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-37 | 89.15 | 8.64 | 10.32× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-38 | 102.10 | 9.44 | 10.82× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-39 | 66.63 | 6.24 | 10.67× | 1 / 0 |
| http_url/TestHttpUrl:9008:run-40 | 91.34 | 91.95 | 0.99× | 1 / 1 |
| http_url/TestHttpUrl:9008:run-41 | 111.40 | 115.60 | 0.96× | 1 / 1 |
| http_url/TestHttpUrl:9008:run-42 | 12.10 | 8.01 | 1.51× | 0 / 0 |
| email/TestStructOnlyValidation:6989:run-10 | 20.91 | 22.20 | 0.94× | 0 / 0 |

## Measurement controls

The Text fixture has no email or URL field. It is an unaffected control, not an address request benchmark. Its five paired 500ms samples are in `bench-addresses-control-2026-10-12.*`. The full upstream matrix includes complete structs that contain email checks.

The first candidate is preserved in `2856370`. Its paired, confirmation and input logs use `bench-addresses-paired`, `bench-addresses-confirm` and `bench-addresses-cases-paired`. The first 500ms run has wide ranges under workstation load. The 1s confirmation also records a gain. The final change removes repeated authority splits and restores cheap common scheme checks. The `bench-addresses-final-*` logs measure `fb19d9c` before the ASCII scheme fix. Those earlier revisions accepted `httpſ://a`, which the Go parser rejects. A regression test proved that mismatch before the fix. Use `bench-addresses-corrected-*` for the current code. The final group medians still vary with workstation load; the JSON records all sample ranges.

## Validation

All four modules passed `go test ./...`, `go test -race ./...`, and `go vet ./...`. Generator and importer checks passed. Byte mutation tests compare email and URL results directly with the Go parsers. The email helper fuzz run tested 1,200,787 inputs. The final URL helper fuzz run tested 1,878,019 inputs. The upstream mode fuzz run tested 345,290 inputs before the ASCII scheme guard. The final copied-case tests passed after that guard. None found a new difference. Root runtime dependencies remain limited to the standard library.

## Reproduce

Build the validator test binary at `117ce84` and `1b68c7c` in separate source directories. Use the same Go toolchain. Then run from the repository root.

```sh
python3 scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit 117ce84 \
  --bench '^BenchmarkUpstreamRules$/^(email|http_url)$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/addresses-paired.txt
python3 scripts/bench-summary.py /tmp/addresses-paired.txt
```

Use `--bench '^BenchmarkAddressCases$' --benchtime 100ms` for individual inputs. The paired runner refuses to overwrite evidence. Its environment file stores source and binary hashes. Run `scripts/bench-upstream.sh` and `scripts/build-upstream-matrix.py` to refresh the full matrix.
