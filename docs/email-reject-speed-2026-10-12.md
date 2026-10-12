# Invalid email syntax speed

Recorded 2026-10-12 on Go 1.27.1 and Apple M4. The baseline is `d9a082e`. The change is `a68a7f2`.

The map-buffer matrix put invalid email issue collection at 255.1 ns per operation. It was the slowest standalone rule group. An allocation profile attributes 98.53% of recorded allocation objects to the mail address parser and its callees. Profile timings include profiler cost and are not speed evidence.

The mail parser removes quotes, whitespace, display names, and comments from parsed addresses. Those inputs cannot satisfy Velo's contract that the parsed address equals the input. Invalid unquoted local parts now fail directly. A domain that fails the dot-atom check also fails directly unless it is enclosed in brackets. IP domain literals still use the mail parser.

Parser acceptance is unchanged. The case report matches the previous report exactly. It keeps 1,685 cases, 22 acceptance differences, and four issue-list differences. Runtime statement coverage is 627 of 644 statements, or 97.36%.

## Paired groups

Each row uses five serial 500ms samples with GOMAXPROCS=1. Before and after order alternates. The workstation was not CPU pinned. Sample ranges are not latency percentiles. The HTTP URL code is unchanged in this comparison. Its timings show variation in the control groups.

| Rule / state / mode | Before ns/op | After ns/op | Before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---|
| email/invalid/Check | 248.00 | 10.83 | 22.90× | 8 / 0 | False |
| email/invalid/AllIssues | 288.40 | 12.11 | 23.82× | 8 / 0 | False |
| email/valid/Check | 43.13 | 42.38 | 1.02× | 0 / 0 | True |
| email/valid/AllIssues | 42.24 | 42.91 | 0.98× | 0 / 0 | True |
| http_url/invalid/Check | 22.16 | 22.09 | 1.00× | 0 / 0 | True |
| http_url/invalid/AllIssues | 26.57 | 25.71 | 1.03× | 0 / 0 | True |
| http_url/valid/Check | 27.23 | 24.85 | 1.10× | 0 / 0 | True |
| http_url/valid/AllIssues | 25.50 | 24.71 | 1.03× | 0 / 0 | True |

The invalid email group drops from 138 averaged bytes per operation to zero. Valid email remains within the previous sample ranges.

## Individual email inputs

The saved run measures all 55 address inputs with five serial 100ms samples. This table shows the 14 email inputs. The JSON includes the 41 unchanged HTTP URL inputs and all sample ranges.

| Case | Before ns/op | After ns/op | Before / after | Allocations before / after | Ranges overlap |
|---|---:|---:|---:|---:|---|
| email/TestEmail:9612:run-1 | 14.83 | 14.91 | 0.99× | 0 / 0 | True |
| email/TestEmail:9616:run-1 | 31.71 | 29.63 | 1.07× | 0 / 0 | False |
| email/TestEmail:9620:run-1 | 49.12 | 45.42 | 1.08× | 0 / 0 | True |
| email/TestEmail:9624:run-1 | 48.72 | 46.91 | 1.04× | 0 / 0 | True |
| email/TestEmail:9628:run-1 | 60.73 | 59.73 | 1.02× | 0 / 0 | True |
| email/TestEmail:9632:run-1 | 24.66 | 24.24 | 1.02× | 0 / 0 | True |
| email/TestEmail:9641:run-1 | 279.30 | 8.88 | 31.47× | 10 / 0 | False |
| email/TestEmail:9646:run-1 | 289.10 | 8.86 | 32.62× | 10 / 0 | False |
| email/TestEmail:9651:run-1 | 457.40 | 9.03 | 50.64× | 17 / 0 | False |
| email/TestEmail:9655:run-1 | 4.27 | 4.21 | 1.01× | 0 / 0 | True |
| email/TestEmail:9665:run-1 | 264.50 | 9.31 | 28.42× | 10 / 0 | False |
| email/TestEmail:9670:run-1 | 5.49 | 4.86 | 1.13× | 0 / 0 | True |
| email/TestEmail:9679:run-1 | 257.40 | 6.79 | 37.92× | 9 / 0 | False |
| email/TestStructOnlyValidation:6989:run-10 | 22.31 | 22.47 | 0.99× | 0 / 0 | True |

## Validation

All four modules passed normal tests, race checks, and vet. Generation and importer checks passed. Syntax tests compare quoted local parts, comments, address groups, display names, and IP literals with `mail.ParseAddress`. Byte mutation tests include the accepted IPv6 literal spelling. The email fuzz run tested 787,585 inputs and found no mismatch. Correctness and fuzzing finished before timing.

## Reproduce

Build matching validator test binaries from `d9a082e` and `a68a7f2`. Run the paired script from the validator benchmark module.

```sh
python3 ../../scripts/bench-paired.py --before /tmp/before.test --after /tmp/after.test \
  --before-commit d9a082e \
  --bench '^BenchmarkUpstreamRules$/^(email|http_url)$/^(valid|invalid)$/^(Check|AllIssues)$/^Velo$' \
  --output /tmp/email-reject-paired.txt
python3 ../../scripts/bench-summary.py /tmp/email-reject-paired.txt
```

Use `--bench ^BenchmarkAddressCases$ --benchtime 100ms` for individual inputs. Evidence files use `bench-email-reject-paired-2026-10-12.*` and `bench-email-reject-cases-2026-10-12.*`. Each environment file stores source and binary hashes.
