# First library baseline

Measured on 23 September 2026 with Go 1.27.1, Apple M4, darwin/arm64. Five complete rounds, 200 ms per case, GOMAXPROCS=1, cpu=1. No experimental compiler flag. Tests and fuzzing finished before timing. Each case rotates through 16 prepared values; mixed input has 25% failures in a predictable cycle.

These are measurements of the new generated library examples, not the earlier lab and not a comparison with another library. A result under one microsecond is not a service latency guarantee. The workstation was not CPU-pinned. Ranges are sample min/max, not percentiles.

## Valid requests

| Workload | Check ns | Validate ns | AppendIssues ns | Decode + validate ns | Decode B / allocs |
|---|---:|---:|---:|---:|---:|
| Signup | 189.8 | 184.3 | 190.7 | 758.8 | 264 / 10 |
| NestedPayload | 167.1 | 164.1 | 173.2 | 1,076.0 | 376 / 7 |
| Config | 44.3 | 43.8 | 49.7 | 896.0 | 232 / 8 |

Signup includes the email parser, which can allocate even for valid input. NestedPayload includes a URL parser. Config uses bounds, uniqueness, a sibling comparison, nested values, and IPv4 parsing. AppendIssues reuses a caller buffer and limits new issues to 16. Decode-and-validate creates a fresh typed value with encoding/json/v2, rejects unknown members, then returns the first validation error.

## All cases

| Case | Median ns | Min–max ns | B/op | Allocs/op |
|---|---:|---:|---:|---:|
| Signup/valid/Check | 189.8 | 184.6–208.6 | 88 | 5 |
| Signup/valid/Validate | 184.3 | 180.7–315.2 | 88 | 5 |
| Signup/valid/AppendIssues | 190.7 | 186.1–322.6 | 88 | 5 |
| Signup/valid/DecodeAndValidate | 758.8 | 743.5–1050 | 264 | 10 |
| NestedPayload/valid/Check | 167.1 | 162.3–240.4 | 144 | 1 |
| NestedPayload/valid/Validate | 164.1 | 162.8–239.3 | 144 | 1 |
| NestedPayload/valid/AppendIssues | 173.2 | 169.8–228.7 | 144 | 1 |
| NestedPayload/valid/DecodeAndValidate | 1076 | 1056–1351 | 376 | 7 |
| Config/valid/Check | 44.26 | 43.87–59.91 | 0 | 0 |
| Config/valid/Validate | 43.83 | 42.63–51.81 | 0 | 0 |
| Config/valid/AppendIssues | 49.72 | 49.11–56.11 | 0 | 0 |
| Config/valid/DecodeAndValidate | 896 | 887–956.7 | 232 | 8 |
| Signup/invalid/Check | 216 | 209.3–245.7 | 144 | 9 |
| Signup/invalid/Validate | 219.4 | 210.9–235 | 144 | 9 |
| Signup/invalid/AppendIssues | 251.7 | 234.7–283.2 | 144 | 9 |
| Signup/invalid/DecodeAndValidate | 793.6 | 783.1–1094 | 320 | 14 |
| NestedPayload/invalid/Check | 53.2 | 50.08–59.98 | 0 | 0 |
| NestedPayload/invalid/Validate | 97.28 | 89.62–118.4 | 56 | 2 |
| NestedPayload/invalid/AppendIssues | 212.5 | 188.1–255.2 | 168 | 2 |
| NestedPayload/invalid/DecodeAndValidate | 1002 | 978.8–1056 | 288 | 8 |
| Config/invalid/Check | 43.33 | 42.8–47.26 | 0 | 0 |
| Config/invalid/Validate | 80.22 | 77.69–121 | 56 | 2 |
| Config/invalid/AppendIssues | 74.28 | 68.96–94.56 | 24 | 1 |
| Config/invalid/DecodeAndValidate | 968.8 | 944.9–1577 | 288 | 10 |
| Signup/mixed/Check | 195.9 | 191–404.9 | 102 | 6 |
| Signup/mixed/Validate | 202.1 | 191.9–327.2 | 102 | 6 |
| Signup/mixed/AppendIssues | 207.1 | 202.2–289.7 | 102 | 6 |
| Signup/mixed/DecodeAndValidate | 781.9 | 764.4–1350 | 278 | 11 |
| NestedPayload/mixed/Check | 141.1 | 134.5–276 | 108 | 0 |
| NestedPayload/mixed/Validate | 152 | 147.2–278.4 | 122 | 1 |
| NestedPayload/mixed/AppendIssues | 178.5 | 172–275.9 | 150 | 1 |
| NestedPayload/mixed/DecodeAndValidate | 1084 | 1058–1449 | 354 | 7 |
| Config/mixed/Check | 46.05 | 44.96–55.27 | 0 | 0 |
| Config/mixed/Validate | 56.54 | 54.65–59.91 | 14 | 0 |
| Config/mixed/AppendIssues | 57.75 | 55.69–63.33 | 6 | 0 |
| Config/mixed/DecodeAndValidate | 935.1 | 911.4–1225 | 246 | 8 |

## Checks

- Full tests and go vet passed.
- Race tests passed, including concurrent readers.
- Predicate differential fuzzing passed 110,761 executions.
- Generated signup result-mode parity fuzzing passed 189,823 executions.
- Generated source is checked for deterministic reproduction.

The original logs are [bench-initial.txt](bench-initial.txt), [tests-race.txt](tests-race.txt), [fuzz-predicates.txt](fuzz-predicates.txt), and [fuzz-signup.txt](fuzz-signup.txt). Structured medians are in [bench-initial.json](bench-initial.json).

To repeat the timed run after correctness work ends:

```sh
for round in 1 2 3 4 5; do
  GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRequests' \
    -benchmem -benchtime=200ms -count=1 -cpu=1 ./examples/requests
done
```
