# Native struct validation fast paths

Measured on 26 September 2026 with Go 1.27.1 on Apple M4, darwin/arm64. These are checks on already-decoded Go structs. No JSON parsing, generation, network, or disk work is timed.

## Change

- `Email` accepts the common dot-atom ASCII subset without allocating a `net/mail` parser result. Other inputs still use `mail.ParseAddress`.
- `HTTPURL` accepts simple HTTP and HTTPS hosts and unescaped paths without allocating a `net/url.URL`. Other inputs still use `url.Parse`.
- `IPv4` checks four decimal octets directly. It retains the `netip.ParseAddr` acceptance contract for IPv4.
- `RuneLength` counts and validates UTF-8 in one pass for strings up to 64 bytes. Longer strings keep the prior two-pass path. A 1,024-byte ASCII probe made the one-pass path slower, which is why it is bounded.

No model, generated file, public API, runtime dependency, unsafe access, reflection, or SIMD changed.

## Paired results

The baseline is commit `86e5307` in a separate worktree. Both worktrees had warm builds. One Go execution thread ran the same `BenchmarkRequests` cases in alternating serial order. Each valid case has four baseline and four candidate samples, with 300 ms per sample. The table shows medians. The raw samples and source hash are in bench-native-fastpaths.json.

| Valid struct / mode | Baseline ns/op | Candidate ns/op | Ratio | Allocations before → after |
|---|---:|---:|---:|---:|
| Signup / Check | 207.3 | 35.3 | 5.87× | 5 → 0 |
| Signup / Validate | 214.3 | 36.0 | 5.95× | 5 → 0 |
| Signup / AppendIssues | 206.4 | 39.8 | 5.18× | 5 → 0 |
| NestedPayload / Check | 186.6 | 53.6 | 3.48× | 1 → 0 |
| NestedPayload / Validate | 183.3 | 54.6 | 3.36× | 1 → 0 |
| NestedPayload / AppendIssues | 188.1 | 56.9 | 3.31× | 1 → 0 |
| Config / Check | 50.5 | 40.7 | 1.24× | 0 → 0 |
| Config / Validate | 56.1 | 41.6 | 1.35× | 0 → 0 |
| Config / AppendIssues | 55.6 | 46.9 | 1.18× | 0 → 0 |

Config used a later alternating repeat after the IPv4 change. Its baseline samples had larger outliers. Treat its ratio as tentative. The signup and nested gaps were larger than their sample ranges.

Mixed input had one invalid value in four. In a separate two-sample-per-variant run, Signup `Check` changed from 281.1 to 102.5 ns/op, and NestedPayload `Check` changed from 204.6 to 53.4 ns/op. The invalid Signup email still uses `mail.ParseAddress`; its `Check` result was 277.6 versus 268.3 ns/op, with nine allocations in both versions. There is no established gain for that fallback case.

## Correctness and limits

Tests compare `Email`, `HTTPURL`, and `IPv4` with the previous standard-library acceptance checks. They cover edge cases and exhaustive short input sets. Bounded differential fuzz runs passed for all three helpers and for `RuneLength`. The root module passed `go test ./...`, `go test -race ./...`, and `go vet ./...` after the changes.

These cases are small synthetic structs. The workstation was not CPU-pinned and was under other load. Results do not establish throughput for every model or input distribution. Inputs outside the fast-path subsets still use the original parser paths. Repeat on target hardware before using the ratios for capacity planning.

The raw logs and median files for this report were removed from `docs/` on 21 October 2026. They remain on the `feat/upstream-validation-coverage` branch.
