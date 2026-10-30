# Performance log

This log records the speed work from 25 September to 13 October 2026, the cleanups on 21, 28, and 29 October 2026, and the cost of API changes. It replaces the separate plan, trial, and speed reports for each change. The raw samples, coverage profiles, and check logs stay in the commits of PRs #2 to #22 and in commit `3c651bc` of PR #23.

## Method

Each paired run compares two precompiled test binaries from `benchmarks/validator`. `scripts/bench-paired.py` runs them. The binaries run in alternating serial rounds, with five samples for each binary and `GOMAXPROCS=1`. The machine is an Apple M4 with Go 1.27.1. The samples use 500 ms to 4 s benchmark times. A result counts as a gain or a cost only when the before and after sample ranges are separate. Correctness, race, vet, and fuzz checks run before timing.

Most targets are captured go-playground/validator fixtures, such as `TestKeys` and `TestThreeLevelNestedStructs`. These fixtures exercise single rules and tag shapes. They are not complete requests. The request workloads are in [the speed comparison](speed.md) and [the consumer comparison](consumer-validation.md).

## Kept changes

All or part of the changes of #1, #2, #3, #6, #9, #10, #11, #12, #119, #124, #125, #127, #128, and #142 were removed on 28 October 2026, and the code sets and block indexes of #143 on 29 October 2026. See [Removed for quality](#removed-for-quality).

### September 2026

These changes landed before the stacked PRs. Each row compares the code before and after the change.

| Change | Measured result |
|---|---|
| JSON Schema validation reads the token stream. It does not build an ordered tree first. | Across 27 request cases, an ordered-tree reference took 1.19–1.66× the streaming time. |
| `Email` and `HTTPURL` accept common ASCII forms without the `net/mail` and `net/url` parsers. Other inputs still use those parsers. `RuneLength` checks and counts strings of up to 64 bytes in one pass. | Valid `Signup` `Check`: 207.3 → 35.3 ns, and 5 → 0 allocations. Valid `NestedPayload` `Check`: 186.6 → 53.6 ns. |
| Generated `Check` uses `len(s)` when the same string has a rule that accepts only ASCII. | Valid `Signup` `Check`: 43.3 → 31.9 ns. Valid `Config` `Check`: 53.8 → 37.2 ns. |
| Generated integer `Check` joins the conditions of one field into one short-circuit expression. | Eight-field fixture: valid 3.430 → 2.365 ns, invalid 2.124 → 1.967 ns. No gain for diagnostics or complete JSON requests. |

### October 2026

| PR | Change | Measured result |
|---|---|---|
| #1 | Split the generator into files and share test models. `Check` reads map values from the range loop. `UniqueMapValues` uses a stack array for up to eight entries. | Valid map dive `Check`: 42.19 → 36.34 ns. Valid map unique `AllIssues`: 60.32 → 52.04 ns. The upstream generated file fell from 112,901 to 59,455 lines. |
| #2 | Fast paths for email and HTTP URL inputs. An eight-key stack buffer for sorted map keys. Small pointer-map uniqueness uses the slice helper. | Valid email 4.70×, invalid email 23.82×, valid HTTP URL 4.78×, valid map dive 2.47×, and valid map unique 1.41× faster. |
| #3 | One shared `EscapePointerToken` for generated map paths and JSON Schema paths. | Plain keys: 74.62 → 68.80 ns. Mixed escapes: 135.10 → 96.94 ns. Long escaped keys: 2,997 → 1,255 ns. |
| #4 | Typed path parts in the generator. `PointerIndexPair` formats two adjacent slice indices. | Nested slice issues: 196.9 → 173.1 ns. |
| #5 | `AppendIssues` builds one map entry path at the first failure and reuses it for the key and the value. | Invalid `TestKeys`: 188.5 → 164.5 ns, and 53 → 26 B/op. |
| #6 | `PointerIndexPair` writes paths of up to 16 bytes into a stack buffer. | `TestInterfaceErrValidation`: 174.0 → 133.2 ns. `TestArrayDiveValidation`: 104.3 → 83.58 ns. |
| #7 | Skip the sort for zero or one map key. Compare two keys directly. | Invalid `TestKeys`: 155.2 → 149.6 ns. Nested maps: 158.1 → 153.3 ns. |
| #9 | `OrderedMapEntries` and `BoolMapEntries` yield entries of maps with small values. Other layouts keep the sorted key loop. | Nested diagnostics 1.108× and key diagnostics 1.104× faster. The generated files lost 1,834 lines. |
| #10 | Stop small map iteration after the known entry count. | Nested diagnostics 1.115× faster. |
| #11 | Write single-digit index bytes directly into the path buffer. | Interface diagnostics: 135.7 → 120.4 ns. Array diagnostics: 84.82 → 74.92 ns. |
| #12 | Size the key slice to the map length and stop after that count. Skip setup for empty maps. | `TestKeys`: 136.0 → 128.4 ns. Empty key-only maps: 6.495 → 2.612 ns. |
| #119 | Generated `DecodeJSON` reads nested structs, pointers to structs, and slices of scalars or structs with its own scanner. Before, one such field sent the model to `encoding/json/v2`. | Paired runs on 27 October 2026, `bee45a5` against the change, 500 ms samples, two runs. Valid `GeneratedDecodeAndValidate`: `Signup` 519.1 → 238.0 ns, `NestedPayload` 848.0 → 444.3 ns, `Config` 797.4 → 391.5 ns. Valid `Checkout` `GeneratedDecodeAllIssues`: 1,218 → 862.5 ns. Both runs confirm all 12 gains. Bytes rise because of the body copy: `Checkout` 272 → 848 B, 6 → 7 allocations. The `Config` `IsValid` rows are 2.5–3.6% slower; the function has the same instructions at a different 64-byte offset. `Batch` does not change, because its 1,029-byte body is over the 1 KiB limit. |
| #120 | JSON Schema validation reads the body with a pooled `jsontext.Decoder` over a `bytes.Buffer`. Before, each call made a new decoder over a `bytes.Reader`, which copied the body and grew its state buffers again. | Paired runs on 27 October 2026 in `jsonschema` and `benchmarks/schema`, `8edfcad` against the change, 500 ms samples, two runs. Valid streaming `IsValid`: `SignupSubset` 839.6 → 576.6 ns, `NestedPayloadSubset` 2,894 → 2,193 ns, `ConfigSubset` 1,832 → 1,279 ns, with 19 → 5, 46 → 15, and 35 → 10 allocations. Valid `Checkout` `Accept`: 2,854 → 2,043 ns, 40 → 11 allocations. 56 of 57 rows are faster in both runs; valid `NestedPayloadSubset` `Validate` is faster in one run and overlaps in the other. |
| #121 | JSON Schema compares the counts of objects, arrays, and strings with `int64` bounds. Before, each count was formatted with `strconv.Itoa` and parsed again as a decimal, also without a count bound. `parseDecimal` reads a number in one pass. | Paired runs on 27 October 2026 in `jsonschema` and `benchmarks/schema`, #120 against the change, 500 ms samples, two runs. Valid streaming `IsValid`: `SignupSubset` 559.5 → 455.5 ns, `NestedPayloadSubset` 2,176 → 1,645 ns, `ConfigSubset` 1,269 → 968.7 ns. Valid `Checkout` `Accept`: 2,029 → 1,532 ns. Both runs confirm all 57 gains, 11–25%. |
| #122 | JSON Schema reads each string and number with `ReadValue` and checks its bytes. A string becomes a Go string only for a format, pattern, or content check. `decimal.compare` uses `cmp.Compare`, so number text stays on the stack. | Paired runs on 27 October 2026 in `jsonschema` and `benchmarks/schema`, #121 against the change, 500 ms samples, two runs. Valid streaming `IsValid`: `SignupSubset` 456.9 → 411.2 ns, `NestedPayloadSubset` 1,657 → 1,470 ns, `ConfigSubset` 964.3 → 891.7 ns, all 5–15 → 0 allocations. Valid `Checkout` `Accept`: 1,522 → 1,369 ns, 11 → 0 allocations. 52 of 57 rows are faster in both runs. Five invalid or mixed `Validate` and `DecodeAllIssues` rows overlap in one or both runs; no row is slower. |
| #124 | Generated `DecodeJSON` keeps the read position in a local variable in its scanner loops. It reads a string in one pass with a 256-byte class table, reads integers without `strconv`, and compares ordered member names with constants. Before, each byte stored and loaded `p.pos` through the pointer. | Paired runs on 27 October 2026, `b68778b` against the change, 500 ms samples, two runs. Valid `GeneratedDecodeAllIssues`: `Text` 506.9 → 408.1 ns, `Bounds` 402.4 → 284.6 ns, `Checkout` 855.8 → 610.2 ns, `Patch` 219.4 → 178.5 ns. Valid `GeneratedDecodeAndValidate`: `Signup` 239.7 → 185.3 ns, `NestedPayload` 442.4 → 308.6 ns, `Config` 392.7 → 277.6 ns. All 21 decode rows outside `Batch` are 17–30% faster in both runs. `Batch` and the `AllIssues` rows do not change. Bytes and allocations do not change. |
| #125 | `keccakF1600` is unrolled with fixed rotation counts. `BitcoinAddress` reads each digit through a table and adds up to five digits to 32-bit limbs in each pass. | Paired runs on 27 October 2026, #124 against the change, 500 ms samples, two runs. `BenchmarkUpstreamRules` `Check`: `eth_addr_checksum` valid 2,898 → 348.7 ns, invalid 1,090 → 132.4 ns; `btc_addr` valid 543.4 → 128.7 ns, invalid 57.33 → 17.99 ns. Both runs confirm all four gains. go-playground/validator takes 700.1 ns and 443.6 ns for `eth_addr_checksum`, so it is no longer faster than Velo for this rule. |
| #126 | JSON Schema `walkObject` ends its member loop on the `}` token from `ReadToken`. Before, it called `PeekKind` before each member. | Paired runs on 27 October 2026 in `jsonschema` and `benchmarks/schema`, #125 against the change, 500 ms samples, two runs. Valid `Accept`: `Checkout` 1,382 → 1,303 ns, `NestedPayloadSubset` 1,503 → 1,452 ns, `Patch` 287.8 → 275.8 ns. 30 of 57 rows are faster in both runs, by 1–6%. The other rows overlap, and no row is slower. |
| #127 | Generated `DecodeJSON` gives the scalar pointer fields of one object one shared allocation when a model has two or more of them. Before, each field had its own allocation. | Paired runs on 27 October 2026, #126 against the change, 500 ms samples, two runs. `Patch` `GeneratedDecodeAllIssues`: valid 178.2 → 162.0 ns with 7 → 3 allocations, mixed 168.8 → 153.8 ns. Both runs confirm both gains. Invalid `Patch` overlaps, with 5 → 4 allocations and 181 → 223 B. `Checkout` makes one allocation fewer and overlaps. The request workloads do not change. |
| #128 | The fast path of generated `DecodeJSON` reads bodies of up to 4 KiB. Before, the limit was 1 KiB, so the 1,029-byte `Batch` body used `encoding/json/v2`. | Paired runs on 27 October 2026, #127 against the change, 500 ms samples, two runs. `Batch` `GeneratedDecodeAllIssues`: valid 1,872 → 1,207 ns, invalid 1,973 → 1,309 ns, mixed 1,943 → 1,230 ns, 34–37% faster in both runs. Bytes rise because of the body copy: valid `Batch` 944 → 2,096 B and 4 → 5 allocations. The other rows overlap. |
| #142 | `keccakF1600` gets the theta values from `keccakTheta`, which the compiler inlines. Before, the five values were computed in the loop body. | Paired runs on 28 October 2026, #141 (`983730a`) against the change, 1 s samples, two runs. `keccakF1600`: 241.3 → 210.5 ns. Valid `EthereumAddressChecksum`: 338.1 → 310.2 ns. The ranges separate in both runs. `BenchmarkRequests`: geomean 1.000, and no row is more than 2.6% slower. |
| #143 | Country, EU country, and currency checks read one bit of a `codetable.Set`. Before, each check made a binary search of its code table with string compares. IDNA maps ASCII code points without a table search. A block index of 256 code points limits each search of a range table to the ranges of one block: 1 to 3 steps in place of 12 to 13. IDNA skips NFC when each code point has `NFC_Quick_Check` Yes and combining class 0, the quick check of UAX #15. | Paired runs on 28 October 2026, #142 (`613e184`) against the change, 200 ms and 500 ms samples, two runs. `BenchmarkUpstreamRules` valid `Check`: `iso3166_1_alpha2` 26.7 → 5.9 ns, `iso4217` 25.0 → 6.3 ns, `iso4217_numeric` 30.0 → 5.3 ns, `country_code` 33.6 → 7.2 ns. 35 of the 36 code rule rows are faster in both runs, and the other row in one run. The BCP 47 rows overlap. Six host names: `Hostname` 698.1 → 276.9 ns and `IDNHostname` 4,961 → 803.6 ns, in both runs. The quick check alone takes `IDNHostname` from 1,117 to 812.8 ns. `BenchmarkRequests`: geomean 1.003 in both runs; see the layout row for #143. |
| #169 | `Email` runs the regular expression before `mail.ParseAddress`. `IP`, `IPv4`, and `IPv6` call `netip.ParseAddr` directly, as `net.ParseIP` does, and do not build a slice. `HTTPURL` and `HTTPSURL` parse the URL once. Before, they parsed the same lowercase text twice. | Paired runs on 30 October 2026, `b880391` against the change, 200 ms samples, two runs. `BenchmarkRequests`: geomean 0.902 and 0.894, and no row is more than 1.6% slower. Valid `NestedPayload` `IsValid`: 401.1 → 289.7 ns and 414.2 → 291.4 ns. `http_url` valid: 314.4 → 161.7 ns. `email` invalid: 291.1 → 321.3 ns, because these cases now run the expression first. `benchmarks/validator`: geomean 1.000 and 1.005. `Checkout` `AllIssues` was up to 6.9% slower. With three `-randlayout` seeds, its geomean was 1.006, 1.016, and 0.957, so that difference is layout. |
| #170 | `LuhnChecksum` and `CreditCard` read the digits in a byte loop. Before, `strings.Split` and `strconv.Atoi` made one string for each digit. | Paired runs on 30 October 2026, `b880391` against #170, 100 ms samples, two runs. `luhn_checksum` valid: 180.3 → 23.8 ns. `credit_card` valid: 190.4 → 27.7 ns, and 2 → 0 allocations. `BenchmarkRequests`, #169 against the change: geomean 1.001 and 1.000. No request model uses these rules. |
| #171 | `Unique` compares up to 8 elements directly. Before, it always built a map. | Paired runs on 30 October 2026, #170 against the change, 200 ms samples, two runs. `BenchmarkRequests`: geomean 0.924 and 0.932. Valid `Config` `IsValid`: 52.7 → 39.2 ns and 53.4 → 40.5 ns. `benchmarks/validator`: geomean 1.002 and 1.006. Invalid `Signup` `Validate` was 5.5–6.0% slower. It fails before `Unique`, and with three `-randlayout` seeds it was 0.990, 0.997, and 1.002, so that difference is layout. |
| #172 | `internal/regexdfa` builds a table of states from the `regexp/syntax` program of each expression. It covers 58 of 61 expressions and 158 of 161 postcode patterns. The rest use `regexp`. `sync.Once` replaces the `sync.OnceValue` closures. | Paired runs on 30 October 2026, #171 against the change, 200 ms samples, two runs. `BenchmarkRequests`: geomean 0.586 and 0.584, and no row is more than 4.0% slower. Valid `Signup` `IsValid`: 429.8 → 173.0 ns and 435.9 → 170.5 ns. `benchmarks/validator`: geomean 0.792 and 0.793. Valid `Text` `AllIssues`: 823.5 → 127.8 ns and 823.6 → 130.4 ns. JSON Schema `IsValid`: geomean 0.998 in both runs. The first use of an expression takes longer: `email` 24 → 66 µs, `mongodb` 16 → 311 µs. |
| #173 | `Email` skips `mail.ParseAddress` when the text is a dot-atom, `@`, and a dot-atom, which that parser accepts. | Paired runs on 30 October 2026, #172 against the change, 200 ms samples, two runs. `BenchmarkRequests`: geomean 0.794 and 0.795. Valid `Signup` `IsValid`: 169.5 → 44.1 ns and 168.7 → 44.0 ns, and 5 → 0 allocations. `benchmarks/validator`: geomean 0.993 and 0.996. Valid `Text` `AllIssues` was 4.1–6.0% slower. With three `-randlayout` seeds, the `Text` geomean was 1.004, 1.007, and 1.007, so most of that difference is layout. The whole stack against `b880391`: `BenchmarkRequests` geomean 0.384 and 0.385, and `benchmarks/validator` geomean 0.792. No request row is slower. |
| #174 | `Validate` and `ValidateAll` of a model with a sorted map loop call `IsValid` first. A model with a `func` rule, a `validateFn` rule, a valuer, or a recursive helper keeps its old form, because that user code must not run twice. | Paired runs on 30 October 2026, #173 against the change, 200 ms samples, two runs. `BenchmarkMapSizes`, `MapEntries`, valid `ValidateAll`: 1 entry 95 → 27 ns, 8 entries 379 → 44 ns, 64 entries 3,860 → 431 ns, 1,024 entries 100,318 → 6,917 ns (59,824 B and 15 allocations → 0). Invalid `ValidateAll`, which runs the extra check: 1 entry 131 → 160 ns, 8 entries 729 → 740 ns, 1,024 entries no change. `BenchmarkRequests`: geomean 1.000 and 0.998; these models have no sorted map. |
| #175 | A `oneof` or `noneof` with 8 or more distinct alternatives uses a Go `switch` in a function literal, which the compiler turns into a search by length and value. The `ci` forms and smaller enums keep the chain. | Paired runs on 30 October 2026, #174 with the same models against the change, 100 ms and 200 ms samples. `BenchmarkEnumSizes`, value not in the enum: 8 alternatives 2.6 → 1.7 ns, 16 alternatives 5.2 → 1.8 ns, 64 alternatives 18.2 → 2.8 ns, 64 integers 7.7 → 1.7 ns. First alternative and 4 alternatives: no change. No request model has an enum this large. |
| #176 | A JSON Schema `enum` with 16 or more string alternatives finds a string in a map. Numbers keep the decimal compare, and containers keep their list. | Paired runs on 30 October 2026, #175 against the change, 100 ms and 200 ms samples. `BenchmarkEnumSizes` in `jsonschema`, value not in the enum: 16 alternatives 99 → 76 ns, 64 alternatives 162 → 77 ns, 1,024 alternatives 1,171 → 78 ns. First alternative of a large enum: 72 → 80 ns. Smaller enums have no change. `BenchmarkJSONSchema` Streaming with the next change: geomean 1.005; `BenchmarkSchemaCompile`: 1.003. |
| #177 | `uniqueItems` keeps the canonical items in one buffer and sorts their offsets, in place of one string for each item. | Paired runs on 30 October 2026, #176 against the change, 100 ms and 200 ms samples. `BenchmarkUniqueItems`, `IsValid`: 4 items 444 → 425 ns, 64 items 6,191 → 5,183 ns, 1,024 items 112,848 → 94,231 ns, 16,384 items 2,285 → 1,792 µs (16,405 → 22 allocations). `BenchmarkJSONSchema` Streaming: geomean 1.005, and no row is more than 2.7% slower. |
| #178 | A translated JSON Schema pattern also gets a table from `internal/regexdfa` when the table needs at most 64 states, and `Match` then uses that table. The wrap `^(?s:.*?)(?:expr)` gives a search anywhere in the text. | Paired runs on 30 October 2026, #177 against the change, 100 ms and 200 ms samples. `BenchmarkPatternKeyword`, `IsValid`: slug 418 → 153 ns, search 363 → 164 ns, Unicode letters 215 → 117 ns, date 154 → 104 ns, prefix 124 → 119 ns. `BenchmarkPatternProperties`, 64 members: 1 pattern 7,084 → 6,453 ns, 8 patterns 17,037 → 11,200 ns, 64 patterns 31,225 → 34,927 ns, because `regexp` rejects a distinct literal prefix more quickly. `BenchmarkPatternCompile`: 2.0–4.7 times slower (slug 4.0 → 8.2 µs, Unicode letters 11 → 53 µs). In seven hostile trial patterns, the worst build took about 4.5 ms and 2 MB, and `regexp` alone took about 0.5 ms. The cost grows with the size of the pattern. `BenchmarkJSONSchema` Streaming: geomean 1.003 and 1.006; `BenchmarkSchemaCompile`: 0.996; `BenchmarkSchemaLibraries` Velo: 1.007. These workloads have no pattern that the change helps. |

## Removed in the cleanup

The cleanup on 21 October 2026 removed the changes below. Their gains need one of two narrow conditions:

- **One tag shape.** #13, #14, and #18 apply only to `dive,keys,eq=<literal>,endkeys`. That shape requires a map with exactly one allowed key.
- **A reused issue slice with the same failures.** #15, #16, #17, #19, #20, and #21 copy a matching path from the unused capacity of the caller's `dst` slice. They gain only when the caller reuses the slice and the same paths fail again. Fresh-slice controls showed no gain.

| PR | Change | Measured result before removal |
|---|---|---|
| #13 | `Check` uses one lookup for a fixed-key map. | Valid fixed-key `Check`: 81.19 → 12.54 ns. |
| #14 | `Validate` and `AppendIssues` skip traversal for a matching fixed key. | Invalid: 129.7 → 109.6 ns. Valid: 80.07 → 58.66 ns. Wrong-key medians rose 3.4–5.0%, with overlapping ranges. |
| #18 | `FixedKeyMapEntries` looks up a matching singleton map directly. | Valid mixed map keys: 59.42 → 15.00 ns. Invalid ranges overlapped. |
| #15 | `CachedIssuePath` for nested map paths. | Reused slice: 149 → 93.91 ns. Fresh-slice ranges overlapped. |
| #16 | `ReusePointerIndexPair` for paired slice indices. | Reused slice: 124.2 → 47.48 ns. |
| #17 | A byte-length check before each map path cache probe. | Reused-slice fixture: 148 → 94.23 ns. Mixed `TestKeys` ranges overlapped. |
| #19 | Probe the adjacent saved path when the current slot has a different length. | 13 → 8 B/op. All timing ranges overlapped. |
| #20 | `CachedIssuePathPair` matches five path fragments. | Nested diagnostics: 87.55 → 84.00 ns. |
| #21 | `CachedIssuePathKey` matches a prefix and one key. | Mixed map keys: 93.13 → 91.29 ns. No change in bytes or allocations. |

### Cost of the removal

A paired run on 21 October 2026 compares `0725d4a` with the cleanup. It uses 500 ms samples. The machine had a load average near 11 during this run, so all absolute times are higher than in the rows above. Compare the before and after columns only. The removal deletes 112 generator lines, 94 runtime lines, and 138 test lines. The generated files lose 1,262 lines.

The request models `Text`, `Bounds`, `Batch`, `Checkout`, and `Patch` have byte-identical generated code before and after. Their speed cannot change. Fresh-slice controls have overlapping ranges. The affected fixtures are slower:

| Case | Before ns/op | After ns/op | Allocations before → after |
|---|---:|---:|---|
| Fixed-key map, matching key, `Check` | 3.78 | 37.79 | 0 → 0 |
| Fixed-key map, two keys, `Check` | 2.23 | 31.34 | 0 → 0 |
| `TestKeys` valid, `Check` | 19.10 | 116.10 | 0 → 0 |
| `TestKeys` invalid, `AllIssues` | 126.70 | 193.30 | 0 → 1 |
| `TestInterfaceErrValidation` invalid, `AllIssues` | 72.67 | 202.80 | 0 → 6 |
| `TestArrayDiveValidation` invalid, `AllIssues` | 88.12 | 130.90 | 1 → 3 |
| Map key paths, reused slice | 122.60 | 264.00 | 0 → 2 |
| Nested slice paths, reused slice | 61.00 | 204.00 | 0 → 6 |
| Map key paths, fresh slice | 438.60 | 463.80, ranges overlap | 5 → 5 |
| Nested slice paths, fresh slice | 541.50 | 548.60, ranges overlap | 10 → 10 |

The upstream matrix reuses its issue slices and repeats the same inputs. Its `AllIssues` rows for maps and nested slices therefore show these costs. Restore #13 first if exact single-key maps become a real workload. It is the smallest of the removed changes.

The upstream matrix of 21 October ran under the same load. Peer times rose about 2× compared with the run of 13 October. The upstream matrices of 24 and 25 October replaced it. The [upstream matrix](upstream-matrix.md) of 26 October replaces them. Its core times are within 8% of the run of 25 October, and the median changed by about 1%, so the same caution applies. Use its peer/Velo ratios. Run `scripts/bench-upstream.sh` again on a quiet machine before you quote its absolute times.

## Removed for quality

On 28 October 2026, Velo replaced its own code with standard or upstream code where the two give the same result. The goal is correctness and code that is easy to check, not speed. These changes remove all or part of the speed work of #1, #2, #3, #6, #9, #10, #11, #12, #119, #124, #125, #127, #128, and #142:

- Generated `DecodeJSON` calls `encoding/json/v2` with `RejectUnknownMembers`. The scanner of #119, #124, #127, and #128 is gone.
- The rules that go-playground/validator checks with a regular expression use the same expression. Other rules use a port of its code.
- `eth_addr_checksum` uses `golang.org/x/crypto/sha3` in the `ext` module. The unrolled Keccak code of #125 and #142 is gone. `btc_addr` uses a port of the go-playground Base58 check in place of the 32-bit limbs of #125.
- `Email` and `HTTPURL` use the checks of go-playground/validator in place of the fast paths of #2.
- Generated map loops use `slices.Sorted(maps.Keys(m))`, and map uniqueness uses `maps.Values`. The small-map code and stack arrays of #1, #2, #9, #10, and #12 are gone.
- JSON Pointer paths use `strings.Replacer` and `strconv.Itoa`. The fast paths and stack buffers of #3, #6, and #11 are gone.
- `Date` uses `time.Parse`.
- JSON Schema fails a value when a backtracking match reaches its limit. Before, the check ran again for each outcome of the unfinished match (#93).

Paired runs on 28 October 2026 compare `de38741` with the changes (`c19887d`). They ran from 18:01 to 18:17 UTC, between the runs of the [speed comparison](speed.md), with 500 ms samples. The map, path, and date changes were not measured alone; the request rows include them. The later commits of the change set change tests and scripts, add one compile check to JSON Schema, and remove one unused field.

| Area | Measured result |
|---|---|
| Struct requests, `DecodeJSON` and `ValidateAll` | 1.52× to 4.06× the time of the removed scanner, with a median of 2.33×. All 15 rows are slower, and the ranges separate. Valid `Text` 407.6 → 1,656 ns, valid `Checkout` 622.3 → 1,278 ns, and valid `Patch` 161.1 → 487.2 ns with 3 → 7 allocations. Against `encoding/json/v2` with the old rules, the rows outside `Text` are from 1% faster to 9% slower, and each row uses one more allocation. |
| Struct validation of decoded values, `ValidateAll` | Median 0.97×. The `Text` rules now run the go-playground regular expressions: valid `Text` 89.4 → 809.8 ns, invalid 124.3 → 839.5 ns. The other fixtures are 0.85× to 1.10×, with valid `Batch` 102.0 → 112.6 ns. go-playground/validator, as a control, is 0.97× to 1.01×. |
| Struct rules, upstream matrix | Against the matrix of `de38741`, the median ratio of go-playground time to Velo time fell from 8.6× over 176 rules to 1.93× over 171 rules. `email` 15.90× → 1.10×, `numeric` 15.14× → 1.93×, `eth_addr_checksum` 2.16× → 1.12×, and `btc_addr` 10.82× → 1.07×, all as `AllIssues` on valid input. The email rule had three difference cases before, and it now has none. |
| JSON Schema requests, `BenchmarkJSONSchema` | 72 rows, median 1.007×, from 0.99× to 1.03×. No range separates. The streaming rows have the same allocations. |

On 29 October 2026, a second change set removed more speed-only code and made the speed comparison fairer. It removes the code sets and the block indexes of #143:

- The comparison benchmarks time the result of each library: the Velo issues, the go-playground/validator error, or the result value of each JSON Schema library. The conversion of the other results to Velo issues, and the sort, occur only in the equality check before timing. Before, the timed loop of each other library also converted and sorted its result.
- The country, subdivision, and currency codes are in maps, as in go-playground/validator. The `codetable` bit sets and sorted tables of #143 are gone.
- The postcode patterns are in a map, and each pattern compiles at its first use with `sync.OnceValue`. Before, an atomic pointer kept each compiled pattern.
- The `ipv6` format and the IPv6 literal of a URI use `net/netip`. The IPv6 literal of an email address keeps its RFC 5321 check.
- The regex parser keeps its open groups and group references in slices, and its group names in a map. Before, the first eight entries were in arrays, so that `Valid` needed no allocation. A character set lookup uses `slices.BinarySearchFunc`.
- The backtracking loop calls one function for each instruction and one for the backtrack. Before, one function held the loop, with a `//nolint` comment for its size.
- The IDNA range tables use `sort.Search`. The block index of #143 is gone.

Paired runs on 29 October 2026 compare each commit with its parent, from 00:03 to 02:05 UTC, with 200 ms samples and five rounds. Each step waited for a 1-minute load under 2.5 (under 4 from the `regex` format row on) and ran again when more than 15% of its cases had a spread over 15%. The code rows use test binaries with temporary benchmarks of the changed functions. The request rows compare `0f803e1` with the last commit (`94ddcac`).

| Change | Measured result |
|---|---|
| Benchmark harness | In the 28 October run, the conversion to Velo issues added 0.2% to 11.9% to the go-playground time on decoded values, and 2 to 3 allocations on invalid input. Invalid `Patch`: 2 allocations and 11.9%. |
| Code maps | `CountryAlpha2` 2.77 → 5.53 ns, `CountryAlpha3` 3.03 → 5.28 ns, `CountryCode` 7.05 → 15.40 ns, `Currency` 3.03 → 5.28 ns, and `CurrencyNumericUint` 1.76 → 3.39 ns. `CountrySubdivision` 27.73 → 5.71 ns. Package init (`GODEBUG=inittrace=1`, five runs): 13,472 B and 193 allocations → 275,536 B and 235 allocations, and a median of 0.017 → 0.13 ms. |
| Postcode `sync.OnceValue` | `Postcode("US", ...)` 70.7 → 48.4 ns and `Postcode("GB", ...)` 244.3 → 231.6 ns. A map lookup replaces the binary search over 161 countries. |
| IPv6 with `net/netip` | `2001:db8::1` 61.7 → 18.1 ns, `1:2:3:4:5:6:1.2.3.4` 156.3 → 29.6 ns, and the invalid `1:2:3:4:5:6:7:8:9` 189.6 → 44.9 ns with one new 48 B allocation for the error. The email IPv6 literal does not change. |
| Regex slices | `Valid`: an email pattern 99.2 → 105.9 ns with 0 → 1 allocation, two named groups 213.4 → 305.7 ns with 0 → 4 allocations, and the invalid `(a]` 14.0 → 33.4 ns with 0 → 2 allocations. Matches in the backtracking engine are 3% to 34% slower, because `charSet.has` is no longer inlined. |
| Regex loop split | Matches in the backtracking engine are 12% to 26% slower, such as `^(?:(a)\|b)+\1$` 320.2 → 404.7 ns and the `^(a+)+\1$` limit case 37.7 → 45.3 µs. `Valid` does not change. |
| IDNA `sort.Search` | `idn-hostname`: `例え.テスト` 151.4 → 243.5 ns and a mixed name 563.6 → 745.4 ns. `hostname` with `xn--` labels 203.9 → 246.0 ns. An ASCII hostname does not change. |
| Struct rules, upstream matrix | Against the matrix of 28 October, the median ratio of go-playground time to Velo time fell from 1.93× to 1.88× over 171 rules, as `AllIssues` on valid input. The code rules changed with the maps: `iso3166_1_alpha2` 7.81× → 4.78×, `iso4217` 7.49× → 4.18×, `country_code` 11.30× → 6.79×, and `iso3166_2` 1.47× → 4.45×. |
| JSON Schema requests, `BenchmarkJSONSchema` | 72 rows, geomean +0.04%. Eight rows differ, all by less than 2%. No row allocates more. |
| Struct requests, Velo rows of `BenchmarkValidator` and `BenchmarkConsumer` | 30 rows, geomean +0.37%. Five rows differ, from −7.5% (valid `Batch` 111.5 → 103.1 ns) to +5.2% (valid `Bounds` 4.96 → 5.22 ns). No row allocates more. |

## Safety costs

These changes limit the time or memory that one value can use. They are not speed work, but this table records their measured cost.

| PR | Change | Measured result |
|---|---|---|
| #93 | The backtracking engine checks an 8 MiB limit on its backtrack state every 1,024 steps. | Four engine fixtures, 1 s samples, load average 3–6. In two runs, the medians were 4–11% higher on a match that reaches the step limit and on a backreference loop over 401 bytes. One run swapped the binary order. Its ranges overlapped, and the ranges of the other run separated. A run of one binary against itself showed up to 5% bias against the second binary. RE2 patterns and the request workloads do not use the engine. |

## API and layout costs

These changes alter the public API or the package layout. They are not speed work, but this table records their measured cost.

| PR | Change | Measured result |
|---|---|---|
| #106 | Rename the result methods to `IsValid`, `Validate`, and `ValidateAll`, and remove `AppendIssues`. `ValidateAll` returns a new slice, so a failed call allocates it. | Paired run on 27 October 2026, `95afa27` against the change, `BenchmarkValidator` and `BenchmarkConsumer`, 500 ms samples. The load average fell from about 34 to about 3 during the run. Valid input: all ranges overlap, with no new allocations. Invalid validation alone, with one more allocation: Bounds 6.7 → 35.6 ns, Patch 6.7 → 32.8 ns, Text 94.3 → 127.9 ns, Batch 138.5 → 173.6 ns. Invalid requests: Patch with `encoding/json/v2` 217.7 → 255.8 ns, and Text with `DecodeJSON` 548.7 → 596.2 ns. The other request rows overlap. |
| #107 | Move the regex engine and the IDNA code to `internal/ecmaregex` and `internal/idna`. `Pattern.Match` does not inline, so a pattern check makes one more call. | Paired run on 27 October 2026, `1471a26` against the change, 500 ms samples. A schema with an RE2 pattern and a backtracking pattern: valid 514.8 → 517.0 ns, invalid 392.0 → 390.2 ns, with overlapping ranges. `BenchmarkJSONSchema`: 52 of 54 rows overlap, and two ConfigSubset rows were 1–2% slower. A repeat of ConfigSubset with 1 s samples overlaps in all rows. |
| #108 | Move JSON Schema to the `jsonschema` package. The code is the same; only the package and the file names change. | Paired run on 27 October 2026, `e16d0a8` against the change, `BenchmarkJSONSchema` and `BenchmarkSchemaCompile`, 500 ms samples. 51 of 57 rows have overlapping ranges, and 6 rows are 1–3 % faster. No row is slower. Allocations do not change: two rows switch between 34 and 35 allocations in both binaries. |
| #109 | Move the BCP 47 parser and the image-type detection to `internal/bcp47` and `internal/imagetype`, with root wrappers. `codes.go` and `internal/bcp47` share `codetable.Contains`. | Paired run on 27 October 2026, `7795bee` against the change, `BenchmarkUpstreamRules` rows for the BCP 47, country, subdivision, and currency rules, 500 ms samples. All 40 rows have overlapping ranges, and allocations do not change. The wrappers inline into their callers, and `codetable.Contains` inlines where `tableCode` inlined. |
| #112 | Clean up the generated code: one import block, variables numbered per function, `negate` without double negations, `tidyLoops`, and fewer redundant guards. Acceptance and issues do not change. | Paired runs on 27 October 2026, `783b503` against the change, 500 ms samples. `BenchmarkValidator`, `BenchmarkConsumer`, 13 upstream comparison rules, the upstream conditional and map rules, and the generated approaches: 324 of 340 rows overlap, 14 rows are faster, and 2 rows are 0.3–1.3 % slower. `BenchmarkRequests`, run twice: `Signup` `IsValid` on invalid input 7.2 → 7.8 ns and `Validate` on invalid input 11.6 → 11.8 ns in both runs. That path runs the same instructions and calls the same addresses in both binaries; only the code placement changes. Allocations do not change. |
| #114 | Split the JSON Schema compiler and `walkLocal` into one function per keyword group and value kind. | Paired run on 27 October 2026, `7100a16` against the change, `BenchmarkJSONSchema` and `BenchmarkSchemaCompile`, 500 ms samples. All 57 rows have overlapping ranges, and allocations do not change. The first version returned a slice of compiled children from `compileSchemaMap`, which added one allocation for each `properties`, `$defs`, or `dependentSchemas` keyword: `SchemaCompile` 237 → 238, 392 → 394, and 367 → 370 allocations. The callers now compile the members in their own loops, as before. |
| #142 | Remove the speed `//nolint` comments from `OrderedMapEntries`, `MongoDBConnectionString`, `strictASCII`, `punycodeEncode`, and the generated JSON number scanner. Each one now calls small helpers. | Paired run on 28 October 2026, #141 (`983730a`) against the change, 200 ms to 1 s samples. Maps with 2 or 3 entries are 2–5% slower, for example `MapSizes` 2 valid `AllIssues` 35.7 → 37.4 ns. Other map sizes overlap. `punycodeEncode` is 96.7 → 105.7 ns, but `Hostname` and `IDNHostname` overlap. The Mongo, BCP 47, and `BenchmarkRequests` rows have geomeans of 0.97–1.00, and no row is more than 3.3% slower. |
| #143 | The package builds the code sets at start, in 2.6 µs with 7.5 KB. The block indexes and the code sets add about 6.6 KB of code and data to a binary that uses both IDNA checks. The new code also moves the code after it. | Paired runs on 28 October 2026, #142 (`613e184`) against the change. In three `BenchmarkRequests` runs, `Signup` valid `IsValid`, `Validate`, and `ValidateAll` are 3–4% slower. Only one run separates the ranges, for `IsValid` 30.0 → 31.1 ns and two `NestedPayload` rows by 1%. These functions have the same size in both binaries and start 32 bytes later modulo 64. A build of the change with 80 bytes of padding restores the old alignment. In two `Signup` runs, it matches #142 within 1.4%, and so does the change. |

## Rejected trials

These trials were measured and then reverted. None of them is in the source. The trial branches were deleted on 21 October 2026, so the rows below are the only record of the unmerged trials.

| Trial | Result |
|---|---|
| Replace `Numeric` digit loops with `Number` and `strings.Cut` (#1) | All four measured inputs were slower. |
| Collect map keys directly into the sort slice | No clear gain on `TestKeys` or nested maps. |
| `JoinPointerPath` with a 32-byte output buffer | Targets 1.02–1.04×, with overlapping ranges. Plain keys of 25–64 bytes were up to 16% slower. |
| Typed entry iterator for all map values | A valid two-entry map with 4 KB values was 14.31× slower. |
| Key iterator with value loads after key checks | Valid nested diagnostics were 6.07% slower. |
| Shared `SortedMapKeys` helper | Valid nested diagnostics were 3.85% slower. The helper cannot inline. |
| Direct two-entry yields, first version | `TestKeys` medians were higher, with overlapping ranges. |
| Map path cache with a `strings.Join` fallback | Fresh slices were 32.9% slower. A revised version became #15. |
| Entry pointer order, indexed reads, and pointer swaps for two-entry maps | No clear gain on the target. |
| Direct lookups for fixed-key map pairs | Valid inputs were about 24% slower. |
| Length guard before small map traversal | Valid mixed maps: 14.80 → 15.43 ns, slower. |
| Separate ASCII prefix scan in `RuneLength` | Valid `min` diagnostics: 16.03 → 12.80 ns. A 1,024-byte ASCII prefix with an invalid UTF-8 tail: 19.64 → 275.9 ns. |
| ASCII scan limited to 64 bytes | No clear gain for nested diagnostics. Several short Unicode controls were slower. |
| Two short ASCII wrapper forms | Neither form could inline (cost 91 and 94). They were not timed. |
| Rune counter that starts at the byte length | No gain on the target. |
| 300-byte table for index pair paths | Interface diagnostics: 132.2 → 158.1 ns, slower. |
| In-place `Reset` for an ordered map cursor | `TestKeys` diagnostics: 128.0 → 129.9 ns, with overlapping ranges. |
| Direct two-entry yields, second version (#22) | The first run showed 84.18 → 81.96 ns. The repeat showed 83.96 → 88.29 ns. 8 of 9 separated controls were slower. |
| Split the backtracking loop `(*program).run` into an instruction switch, a `backtrack` method, and small helpers | Paired runs on 28 October 2026, two runs: the eight engine fixtures were 3–14% slower, geomean 1.075. Each failed instruction calls `backtrack`. The loop keeps its `//nolint`. |
| `keccakChi` for each row of the chi step | `keccakF1600`: 242.2 → 253.6 ns, 4.7% slower. |
| A 36-byte digit table in `punycodeEncode` | `punycodeEncode` was 20% slower, even with an inlined helper. |
| `OrderedMapEntries` with a helper that returns the small-map entries | Maps with 1 to 3 entries were 13–48% slower. The helper read the map to the end, which needs one more iterator call. |

## Rules for new speed work

- Measure a request workload as well as the target fixture. A fixture gain alone is not enough.
- Repeat the target run. Keep a change only if the repeat confirms the gain.
- Keep raw samples outside `docs/`. Record the result here, in one table row.
