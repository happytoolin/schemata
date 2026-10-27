# Speed comparison — 27 October 2026

This report compares the speed of Velo with five other Go JSON Schema libraries and with go-playground/validator. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 7.7× to 16.3× the time of Velo, as medians of 15 request cases. No case was below 4.7×.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 6.0×, 6.0×, and 14.1× the time of Velo.
- **Struct validation, complete JSON requests:** go-playground/validator took 4.1× the time of Velo with generated `DecodeJSON`, and 2.4× the time of Velo with `encoding/json/v2`. `Batch` had the smallest difference, 1.8×, because its body was too large for the fast path of `DecodeJSON` in this run.
- **Struct rules:** for the median of 176 rules, go-playground/validator took 7.6× the time of Velo in the run of 26 October 2026. Velo was slower for one rule, `eth_addr_checksum`.
- **Allocations:** Velo used no allocation for a valid JSON Schema request and up to 7 to collect the issues of an invalid one. The other libraries used 35 to 561. For struct requests, Velo used 1 to 8, and go-playground/validator used 13 to 51.

## JSON Schema

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of the 15 cases of each library: five workloads, each with valid, invalid, and mixed input. The second chart gives the time of each valid request.

In the "accept or reject" mode, each library does the least work that its API permits. Velo calls `IsValid` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues, and the test converts them to the same sorted list. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Velo validates while it parses, so it does not build a tree of the value first. This is the largest difference between Velo and the other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid. The [performance log](performance-log.md) records the changes of 27 October 2026 that cut the time of Velo for these requests by 38% to 55%.

## Struct validation

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

Each request decodes strict JSON into the struct and collects all issues. Both libraries use the same tags and must return the same issues. Velo has two decoders. In this run, generated `DecodeJSON` read a body of up to 1 KiB with its own scanner, also with nested structs, pointers to structs, and slices. It used `encoding/json/v2` for a larger body, such as the 1,029-byte `Batch` body. The limit is now 4 KiB. The other Velo row and go-playground/validator use `encoding/json/v2`.

For Velo, most of the time of a complete request is decoding. For values that are already decoded, go-playground/validator took 11× to 192× the time of Velo, with a median of 25×. For an invalid value, Velo `ValidateAll` allocates the slice that it returns, and go-playground/validator reuses one slice. See the tables below.

The rule chart uses the per-rule results of the [upstream matrix](upstream-matrix.md#rule-matrix) of 26 October 2026. Its inputs come from the go-playground test suite. After that run, the generated code changed, and the rule functions changed only for `eth_addr_checksum` and `btc_addr`. The matrix has its own procedure and was not run again.

![Struct rules: go-playground time compared with Velo](../images/validator-rule-speed.svg)

The 21 rules under 2× include the rules for network addresses, URLs, time zones, and country and currency codes. `eth_addr_checksum` computes a Keccak-256 hash. In that run, Velo used a compact loop for the hash, and go-playground/validator used the unrolled code of `golang.org/x/crypto/sha3`. Velo now uses unrolled code too.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The runs started at 10:19 UTC on 27 October 2026. Each case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The struct cases of `benchmarks/validator` have ten samples from two runs, because short load peaks raised single samples of the first run. The tables give the median of the samples. The machine was not CPU pinned. The code indexer ran at background priority, and the load average was about 2. In 210 of 240 cases, the highest and the lowest sample differed by 15% or less. In the other cases, the highest sample was up to 3.1× the lowest one.
- **JSON Schema fixtures:** the five workloads of `testdata/schema-requests.json` and `testdata/consumer-requests.json`. Each case cycles through 16 prepared bodies. In a mixed case, one body in four is invalid. The schemas use only assertions that all six libraries support. Compilation occurs before the timed loop.
- **JSON Schema decoding:** the other libraries get the value from the same strict `encoding/json/v2` decoder, which rejects duplicate names and invalid UTF-8. santhosh-tekuri/jsonschema, kaptinlin/jsonschema, and xeipuuv/gojsonschema get exact `json.Number` values. google/jsonschema-go and qri-io/jsonschema get `float64` values: google/jsonschema-go gives `json.Number` the string type, and qri-io/jsonschema cannot read it.
- **JSON Schema results:** before each benchmark, each library must give the same acceptance as Velo for each body. In the "all issues" mode, each library must also give the same sorted issue list. The conversion and the sort are in the timed loop. kaptinlin/jsonschema also validates null for a missing required property. The conversion drops that second result, so each library gives one `required` issue.
- **Struct fixtures:** the models in `examples/rules/models.go` and `examples/consumer/models.go`, with go-playground/validator v10.30.5. The go-playground/validator instance is warmed before the timed loop. go-playground/validator reuses one issue slice, and Velo `ValidateAll` returns a new slice. The conversion of go-playground/validator errors to Velo issues is in the timed loop.

## Limits

- The fixtures are small synthetic requests. They are not production traffic. The results do not include HTTP handling, parallel throughput, or tail latency.
- One machine and one core give these results. Another CPU, Go version, or load can change them. Measure the requests of your application before you choose a library for its speed.
- The libraries have different features. For example, go-playground/validator supports custom validators at runtime, and the JSON Schema libraries accept custom format checks. Velo does not. See the [compliance comparison](json-schema-compliance.md) for the correctness of the JSON Schema libraries.
- The JSON Schema request bodies are indented JSON. A compact body has less white space to skip, so each library can take less time for it.

## Run the comparison

Run the correctness checks first. Then run each timing script alone, and write the medians:

```sh
sh scripts/check.sh benchmarks/schema benchmarks/validator
sh scripts/bench-schema-libraries.sh /tmp/velo-speed-schema.txt
sh scripts/bench-validator.sh /tmp/velo-speed-validator.txt
sh scripts/bench-consumer.sh /tmp/velo-speed-consumer.txt
for log in /tmp/velo-speed-*.txt; do python3 scripts/bench-summary.py "$log"; done
python3 scripts/speed-charts.py /tmp/velo-speed-schema.json /tmp/velo-speed-validator.json /tmp/velo-speed-consumer.json
```

The last command writes the four charts in `docs/images` and the tables below. It reads the rule ratios from the [upstream matrix](upstream-matrix.md). Keep the logs and the median files out of git.

## Results

<!-- speed tables start -->

### JSON Schema: time compared with Velo

The ratio is the library time divided by the Velo time. Each value is the median of the 15 cases.

| Library | Version | Accept or reject | Range | All issues | Range |
|---|---|---:|---:|---:|---:|
| Velo | this repository | 1.00× | 1.00× to 1.00× | 1.00× | 1.00× to 1.00× |
| santhosh-tekuri/jsonschema | v6.0.3 | 7.76× | 5.92× to 10.01× | 6.00× | 4.42× to 7.68× |
| kaptinlin/jsonschema | v0.9.9 | 16.29× | 12.73× to 22.27× | 14.10× | 10.55× to 16.11× |
| google/jsonschema-go | v0.4.3 | 8.55× | 6.38× to 9.48× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 7.71× | 4.76× to 17.03× | 6.04× | 4.72× to 8.71× |
| qri-io/jsonschema | v0.2.1 | 10.71× | 7.47× to 17.71× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
|---|---|---:|---:|---:|---:|---:|---:|
| SignupSubset | valid | 431 / 0 | 2,741 / 66 | 6,272 / 154 | 2,911 / 103 | 3,462 / 107 | 4,443 / 132 |
| SignupSubset | invalid | 345 / 0 | 2,796 / 70 | 7,475 / 184 | 2,198 / 65 | 5,019 / 139 | 5,789 / 170 |
| SignupSubset | mixed | 410 / 0 | 2,786 / 67 | 6,842 / 162 | 2,881 / 93 | 3,918 / 115 | 4,894 / 143 |
| NestedPayloadSubset | valid | 1,507 / 0 | 9,132 / 172 | 21,442 / 461 | 13,530 / 376 | 9,188 / 218 | 19,155 / 522 |
| NestedPayloadSubset | invalid | 1,112 / 0 | 9,328 / 183 | 23,422 / 512 | 7,320 / 193 | 10,356 / 243 | 19,697 / 544 |
| NestedPayloadSubset | mixed | 1,401 / 0 | 9,185 / 174 | 21,767 / 473 | 11,994 / 330 | 9,561 / 224 | 19,651 / 528 |
| ConfigSubset | valid | 913 / 0 | 7,084 / 198 | 14,718 / 417 | 7,929 / 272 | 5,850 / 208 | 6,901 / 186 |
| ConfigSubset | invalid | 712 / 0 | 7,122 / 197 | 15,850 / 441 | 5,693 / 175 | 8,710 / 248 | 7,319 / 195 |
| ConfigSubset | mixed | 855 / 0 | 7,096 / 197 | 14,885 / 423 | 7,434 / 248 | 6,592 / 218 | 7,027 / 188 |
| Checkout | valid | 1,373 / 0 | 10,240 / 223 | 20,928 / 524 | 13,022 / 370 | 7,667 / 217 | 13,729 / 333 |
| Checkout | invalid | 1,089 / 0 | 10,521 / 237 | 22,149 / 554 | 7,203 / 193 | 9,193 / 244 | 13,726 / 339 |
| Checkout | mixed | 1,316 / 0 | 10,504 / 226 | 21,438 / 531 | 11,766 / 332 | 8,087 / 224 | 14,200 / 335 |
| Patch | valid | 286 / 0 | 1,695 / 37 | 3,644 / 95 | 2,448 / 63 | 1,363 / 36 | 2,139 / 60 |
| Patch | invalid | 182 / 0 | 1,541 / 46 | 3,664 / 108 | 1,494 / 39 | 3,108 / 72 | 1,954 / 54 |
| Patch | mixed | 250 / 0 | 1,544 / 35 | 3,368 / 87 | 2,171 / 56 | 1,579 / 37 | 2,028 / 55 |

### JSON Schema: all issues

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 452 / 0 | 2,710 / 66 | 6,371 / 154 | 3,454 / 107 |
| SignupSubset | invalid | 657 / 5 | 2,922 / 75 | 7,752 / 185 | 5,112 / 142 |
| SignupSubset | mixed | 499 / 1 | 2,765 / 68 | 6,701 / 162 | 3,950 / 115 |
| NestedPayloadSubset | valid | 1,512 / 0 | 9,065 / 172 | 21,368 / 461 | 9,120 / 218 |
| NestedPayloadSubset | invalid | 1,816 / 7 | 9,560 / 189 | 24,008 / 517 | 10,546 / 245 |
| NestedPayloadSubset | mixed | 1,587 / 1 | 9,247 / 176 | 22,210 / 475 | 9,583 / 224 |
| ConfigSubset | valid | 907 / 0 | 6,966 / 198 | 14,608 / 417 | 5,787 / 208 |
| ConfigSubset | invalid | 1,140 / 6 | 7,228 / 202 | 16,199 / 443 | 8,788 / 250 |
| ConfigSubset | mixed | 972 / 1 | 7,071 / 199 | 15,222 / 423 | 6,613 / 218 |
| Checkout | valid | 1,377 / 0 | 10,230 / 223 | 21,152 / 530 | 7,599 / 217 |
| Checkout | invalid | 1,618 / 6 | 10,672 / 241 | 22,910 / 561 | 9,367 / 246 |
| Checkout | mixed | 1,431 / 1 | 10,379 / 227 | 21,685 / 538 | 8,123 / 224 |
| Patch | valid | 288 / 0 | 1,728 / 37 | 3,727 / 95 | 1,359 / 36 |
| Patch | invalid | 364 / 4 | 1,611 / 50 | 3,843 / 108 | 3,171 / 73 |
| Patch | mixed | 283 / 0 | 1,558 / 35 | 3,415 / 87 | 1,565 / 38 |

### Struct validation: complete JSON requests

Each cell gives ns/op and allocations per request. The ratios divide the go-playground time by each Velo time.

| Fixture | State | Velo, `DecodeJSON` | Velo, `encoding/json/v2` | go-playground | Ratio to `DecodeJSON` | Ratio to `encoding/json/v2` |
|---|---|---:|---:|---:|---:|---:|
| Text | valid | 508 / 2 | 812 / 1 | 2,118 / 13 | 4.17× | 2.61× |
| Text | invalid | 586 / 3 | 883 / 3 | 2,400 / 24 | 4.09× | 2.72× |
| Text | mixed | 532 / 2 | 854 / 1 | 2,226 / 15 | 4.18× | 2.61× |
| Bounds | valid | 404 / 2 | 719 / 1 | 1,756 / 22 | 4.35× | 2.44× |
| Bounds | invalid | 474 / 3 | 771 / 2 | 2,026 / 32 | 4.27× | 2.63× |
| Bounds | mixed | 430 / 2 | 757 / 1 | 1,888 / 24 | 4.39× | 2.49× |
| Batch | valid | 1,915 / 4 | 1,890 / 4 | 3,393 / 40 | 1.77× | 1.79× |
| Batch | invalid | 2,004 / 7 | 1,994 / 7 | 3,767 / 51 | 1.88× | 1.89× |
| Batch | mixed | 1,965 / 4 | 1,956 / 4 | 3,550 / 42 | 1.81× | 1.82× |
| Checkout | valid | 856 / 7 | 1,227 / 6 | 2,846 / 34 | 3.32× | 2.32× |
| Checkout | invalid | 909 / 8 | 1,247 / 7 | 3,021 / 43 | 3.32× | 2.42× |
| Checkout | mixed | 869 / 7 | 1,226 / 6 | 2,846 / 36 | 3.27× | 2.32× |
| Patch | valid | 218 / 7 | 453 / 6 | 945 / 15 | 4.33× | 2.09× |
| Patch | invalid | 186 / 5 | 244 / 3 | 686 / 15 | 3.68× | 2.81× |
| Patch | mixed | 203 / 6 | 400 / 5 | 836 / 14 | 4.11× | 2.09× |

### Struct validation: values that are already decoded

These cases do not decode JSON. `Struct` is the go-playground call without conversion of its errors to Velo issues.

| Fixture | State | Velo `ValidateAll` | go-playground, all issues | go-playground `Struct` | Ratio |
|---|---|---:|---:|---:|---:|
| Text | valid | 98.1 / 0 | 1,370 / 12 | 1,380 / 12 | 13.97× |
| Text | invalid | 126 / 1 | 1,604 / 22 | 1,556 / 20 | 12.69× |
| Text | mixed | 102 / 0 | 1,428 / 14 | 1,406 / 14 | 14.05× |
| Bounds | valid | 5.2 / 0 | 1,006 / 21 | 1,000 / 21 | 192.46× |
| Bounds | invalid | 35.6 / 1 | 1,264 / 31 | 1,227 / 29 | 35.46× |
| Bounds | mixed | 13.4 / 0 | 1,092 / 23 | 1,087 / 23 | 81.80× |
| Batch | valid | 114 / 0 | 1,604 / 36 | 1,590 / 36 | 14.05× |
| Batch | invalid | 169 / 2 | 1,938 / 47 | 1,821 / 44 | 11.45× |
| Batch | mixed | 124 / 0 | 1,666 / 38 | 1,629 / 38 | 13.43× |
| Checkout | valid | 35.9 / 0 | 1,569 / 28 | 1,527 / 28 | 43.69× |
| Checkout | invalid | 71.0 / 1 | 1,791 / 37 | 1,708 / 35 | 25.23× |
| Checkout | mixed | 43.6 / 0 | 1,608 / 30 | 1,601 / 29 | 36.85× |
| Patch | valid | 6.1 / 0 | 459 / 9 | 458 / 9 | 74.88× |
| Patch | invalid | 33.0 / 1 | 449 / 13 | 405 / 11 | 13.61× |
| Patch | mixed | 10.6 / 0 | 434 / 9 | 415 / 8 | 41.11× |

### Struct rules: time ratio of each rule

The benchmark of each rule cycles through its valid inputs from the go-playground test suite. The ratios come from the `AllIssues` column of the [upstream matrix](upstream-matrix.md#rule-matrix).

| go-playground time ÷ Velo time | Rules | Rules in the group |
|---|---:|---|
| Under 1× | 1 | `eth_addr_checksum` |
| 1× to 2× | 20 | `ip4_addr`, `ip6_addr`, `ip_addr`, `ipv6`, `iso3166_1_alpha2`, `iso3166_1_alpha3`, `iso3166_1_alpha_numeric`, `iso3166_2`, `iso4217`, `iso4217_numeric`, `postcode_iso3166_alpha2`, `tcp4_addr`, `tcp6_addr`, `tcp_addr`, `timezone`, `udp4_addr`, `udp6_addr`, `udp_addr`, `uri`, `url` |
| 2× to 5× | 29 | `-`, `alphaunicode`, `bcp47_language_tag`, `btc_addr`, `btc_addr_bech32`, `cidr`, `cidrv4`, `cidrv6`, `cmyk`, `containsany`, `country_code`, `datetime`, `eu_country_code`, `excludesall`, `hsl`, `hsla`, `https_url`, `ip`, `ipv4`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric_eu`, `json`, `min`, `omitnil`, `origin`, `rgb`, `rgba`, `urn_rfc8141` |
| 5× to 10× | 63 | `alphanumunicode`, `bcp47_strict_language_tag`, `boolean`, `contains`, `containsrune`, `credit_card`, `cron`, `endsnotwith`, `endswith`, `eq_ignore_case`, `eqcsfield`, `eqfield`, `excludes`, `excludesrune`, `fieldcontains`, `fieldexcludes`, `gt`, `gte`, `gtefield`, `gtfield`, `hostname_port`, `html`, `html_encoded`, `isbn`, `isbn10`, `isbn13`, `isdefault`, `len`, `lowercase`, `lt`, `lte`, `ltefield`, `ltfield`, `mac`, `max`, `mongodb_connection_string`, `ne`, `ne_ignore_case`, `necsfield`, `nefield`, `noneof`, `noneofci`, `number`, `omitempty`, `omitzero`, `oneof`, `oneofci`, `port`, `semver`, `startsnotwith`, `startswith`, `ulid`, `unix_addr`, `uppercase`, `urn_rfc2141`, `uuid`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid4_rfc4122`, `uuid5`, `uuid5_rfc4122`, `uuid_rfc4122` |
| 10× to 20× | 42 | `alpha`, `alphanum`, `alphanumspace`, `alphaspace`, `base64`, `bic`, `bic_iso_9362_2014`, `cve`, `datauri`, `e164`, `ein`, `email`, `eq`, `eth_addr`, `hexadecimal`, `hexcolor`, `hostname`, `hostname_rfc1123`, `http_url`, `issn`, `jwt`, `latitude`, `longitude`, `luhn_checksum`, `md4`, `md5`, `mongodb`, `multibyte`, `numeric`, `printascii`, `ripemd128`, `ripemd160`, `sha256`, `sha384`, `sha512`, `spicedb`, `ssn`, `tiger128`, `tiger160`, `tiger192`, `unique`, `url_encoded` |
| 20× to 50× | 21 | `ascii`, `base32`, `base64rawurl`, `base64url`, `dive`, `dns_rfc1035_label`, `excluded_if`, `excluded_unless`, `excluded_with`, `excluded_with_all`, `excluded_without`, `excluded_without_all`, `fqdn`, `required`, `required_if`, `required_unless`, `required_with`, `required_with_all`, `required_without`, `required_without_all`, `skip_unless` |

<!-- speed tables end -->
