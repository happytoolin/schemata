# Speed comparison — 27 October 2026

This report compares the speed of Velo with five other Go JSON Schema libraries and with go-playground/validator. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 8.0× to 17.1× the time of Velo, as medians of 15 request cases. No case was below 4.9×.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 6.3×, 6.4×, and 14.6× the time of Velo.
- **Struct validation, complete JSON requests:** go-playground/validator took 5.0× the time of Velo with generated `DecodeJSON`, and 2.4× the time of Velo with `encoding/json/v2`. `Batch` had the smallest difference, 2.8×.
- **Struct rules:** for the median of 176 rules, go-playground/validator took 8.3× the time of Velo. No rule was below 1×. The lowest was `timezone`, at 1.01×.
- **Allocations:** Velo used no allocation for a valid JSON Schema request and up to 7 to collect the issues of an invalid one. The other libraries used 35 to 561. For struct requests, Velo used 1 to 7, and go-playground/validator used 13 to 51.

## JSON Schema

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of the 15 cases of each library: five workloads, each with valid, invalid, and mixed input. The second chart gives the time of each valid request.

In the "accept or reject" mode, each library does the least work that its API permits. Velo calls `IsValid` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues, and the test converts them to the same sorted list. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Velo validates while it parses, so it does not build a tree of the value first. This is the largest difference between Velo and the other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid. The [performance log](performance-log.md) records the changes of 27 October 2026 that cut the time of Velo for these requests by 38% to 55%.

## Struct validation

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

Each request decodes strict JSON into the struct and collects all issues. Both libraries use the same tags and must return the same issues. Velo has two decoders. Generated `DecodeJSON` reads a body of up to 4 KiB with its own scanner, also with nested structs, pointers to structs, and slices. It uses `encoding/json/v2` for a larger body. All five fixture bodies are under 4 KiB. The largest is the 1,029-byte `Batch` body. The other Velo row and go-playground/validator use `encoding/json/v2`.

For Velo, most of the time of a complete request is decoding. For values that are already decoded, go-playground/validator took 11× to 195× the time of Velo, with a median of 25×. For an invalid value, Velo `ValidateAll` allocates the slice that it returns, and go-playground/validator reuses one slice. See the tables below.

The rule chart uses the per-rule results of the [upstream matrix](upstream-matrix.md#rule-matrix). The matrix ran again on the same day as the request cases. Its inputs come from the go-playground test suite.

![Struct rules: go-playground time compared with Velo](../images/validator-rule-speed.svg)

The 19 rules under 2× include the rules for network addresses, URLs, time zones, dates, and country, currency, and postal codes. `eth_addr_checksum` computes a Keccak-256 hash. In the run of 26 October 2026, Velo used a compact loop for the hash and took 4.2× the time of go-playground/validator, which uses the unrolled code of `golang.org/x/crypto/sha3`. Velo now uses unrolled code too, and go-playground/validator takes 2.0× the time of Velo. A new Base58 decoder changed `btc_addr` from 2.5× to 10.5×.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The runs started at 22:11 UTC on 27 October 2026. Each case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The tables give the median of the samples. The machine was not CPU pinned. The code indexer ran at background priority, and the load average was about 2. In 233 of 240 cases, the highest and the lowest sample differed by 15% or less. In the other cases, the highest sample was up to 1.38× the lowest one.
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
| santhosh-tekuri/jsonschema | v6.0.3 | 8.06× | 6.34× to 10.49× | 6.26× | 4.51× to 7.97× |
| kaptinlin/jsonschema | v0.9.9 | 17.11× | 13.55× to 23.16× | 14.60× | 10.68× to 16.66× |
| google/jsonschema-go | v0.4.3 | 9.01× | 6.67× to 10.09× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 8.01× | 4.99× to 17.67× | 6.38× | 4.98× to 8.93× |
| qri-io/jsonschema | v0.2.1 | 11.04× | 7.80× to 18.52× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
|---|---|---:|---:|---:|---:|---:|---:|
| SignupSubset | valid | 410 / 0 | 2,716 / 66 | 6,258 / 154 | 2,924 / 103 | 3,465 / 107 | 4,457 / 132 |
| SignupSubset | invalid | 326 / 0 | 2,787 / 70 | 7,542 / 184 | 2,177 / 65 | 5,020 / 139 | 5,712 / 170 |
| SignupSubset | mixed | 389 / 0 | 2,735 / 67 | 6,653 / 162 | 2,780 / 93 | 3,899 / 115 | 4,892 / 143 |
| NestedPayloadSubset | valid | 1,429 / 0 | 9,116 / 172 | 21,389 / 461 | 13,392 / 376 | 9,146 / 218 | 19,415 / 522 |
| NestedPayloadSubset | invalid | 1,068 / 0 | 9,369 / 183 | 23,491 / 512 | 7,358 / 193 | 10,395 / 243 | 19,780 / 544 |
| NestedPayloadSubset | mixed | 1,331 / 0 | 9,185 / 174 | 21,922 / 473 | 11,998 / 330 | 9,575 / 224 | 19,602 / 528 |
| ConfigSubset | valid | 878 / 0 | 7,076 / 198 | 14,601 / 417 | 8,016 / 272 | 5,781 / 208 | 6,848 / 186 |
| ConfigSubset | invalid | 678 / 0 | 7,112 / 197 | 15,698 / 441 | 5,696 / 175 | 8,689 / 248 | 7,270 / 195 |
| ConfigSubset | mixed | 818 / 0 | 7,060 / 197 | 14,926 / 423 | 7,396 / 248 | 6,554 / 218 | 7,098 / 188 |
| Checkout | valid | 1,295 / 0 | 10,191 / 223 | 20,924 / 524 | 13,070 / 370 | 7,590 / 217 | 13,685 / 333 |
| Checkout | invalid | 1,027 / 0 | 10,529 / 237 | 22,180 / 554 | 7,316 / 193 | 9,164 / 244 | 13,825 / 339 |
| Checkout | mixed | 1,251 / 0 | 10,304 / 226 | 21,430 / 531 | 12,062 / 332 | 8,043 / 224 | 13,811 / 335 |
| Patch | valid | 271 / 0 | 1,717 / 37 | 3,668 / 95 | 2,451 / 63 | 1,351 / 36 | 2,149 / 60 |
| Patch | invalid | 176 / 0 | 1,531 / 46 | 3,697 / 108 | 1,494 / 39 | 3,118 / 72 | 1,998 / 54 |
| Patch | mixed | 237 / 0 | 1,550 / 35 | 3,349 / 87 | 2,169 / 56 | 1,563 / 37 | 2,022 / 55 |

### JSON Schema: all issues

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 434 / 0 | 2,698 / 66 | 6,341 / 154 | 3,441 / 107 |
| SignupSubset | invalid | 638 / 5 | 2,920 / 75 | 7,734 / 185 | 5,091 / 142 |
| SignupSubset | mixed | 482 / 1 | 2,751 / 68 | 6,833 / 162 | 3,932 / 115 |
| NestedPayloadSubset | valid | 1,432 / 0 | 9,070 / 172 | 21,436 / 461 | 9,133 / 218 |
| NestedPayloadSubset | invalid | 1,735 / 7 | 9,566 / 189 | 23,819 / 517 | 10,525 / 245 |
| NestedPayloadSubset | mixed | 1,516 / 1 | 9,219 / 176 | 22,037 / 475 | 9,504 / 224 |
| ConfigSubset | valid | 881 / 0 | 7,023 / 198 | 14,677 / 417 | 5,781 / 208 |
| ConfigSubset | invalid | 1,098 / 6 | 7,239 / 202 | 16,254 / 443 | 8,782 / 250 |
| ConfigSubset | mixed | 941 / 1 | 7,103 / 199 | 15,054 / 423 | 6,600 / 218 |
| Checkout | valid | 1,301 / 0 | 10,160 / 223 | 21,199 / 530 | 7,536 / 217 |
| Checkout | invalid | 1,553 / 6 | 10,645 / 241 | 22,748 / 561 | 9,299 / 246 |
| Checkout | mixed | 1,353 / 1 | 10,296 / 227 | 21,616 / 538 | 8,096 / 224 |
| Patch | valid | 273 / 0 | 1,709 / 37 | 3,751 / 95 | 1,358 / 36 |
| Patch | invalid | 359 / 4 | 1,618 / 50 | 3,831 / 108 | 3,203 / 73 |
| Patch | mixed | 267 / 0 | 1,550 / 35 | 3,433 / 87 | 1,569 / 38 |

### Struct validation: complete JSON requests

Each cell gives ns/op and allocations per request. The ratios divide the go-playground time by each Velo time.

| Fixture | State | Velo, `DecodeJSON` | Velo, `encoding/json/v2` | go-playground | Ratio to `DecodeJSON` | Ratio to `encoding/json/v2` |
|---|---|---:|---:|---:|---:|---:|
| Text | valid | 415 / 2 | 822 / 1 | 2,129 / 13 | 5.14× | 2.59× |
| Text | invalid | 478 / 3 | 896 / 3 | 2,406 / 24 | 5.04× | 2.68× |
| Text | mixed | 432 / 2 | 859 / 1 | 2,217 / 15 | 5.13× | 2.58× |
| Bounds | valid | 287 / 2 | 724 / 1 | 1,774 / 22 | 6.18× | 2.45× |
| Bounds | invalid | 354 / 3 | 786 / 2 | 2,041 / 32 | 5.77× | 2.60× |
| Bounds | mixed | 306 / 2 | 754 / 1 | 1,877 / 24 | 6.13× | 2.49× |
| Batch | valid | 1,212 / 5 | 1,917 / 4 | 3,397 / 40 | 2.80× | 1.77× |
| Batch | invalid | 1,321 / 7 | 2,013 / 7 | 3,774 / 51 | 2.86× | 1.87× |
| Batch | mixed | 1,242 / 5 | 1,987 / 4 | 3,566 / 42 | 2.87× | 1.79× |
| Checkout | valid | 612 / 6 | 1,249 / 6 | 2,818 / 34 | 4.61× | 2.26× |
| Checkout | invalid | 652 / 7 | 1,266 / 7 | 3,066 / 43 | 4.71× | 2.42× |
| Checkout | mixed | 623 / 6 | 1,261 / 6 | 2,876 / 36 | 4.61× | 2.28× |
| Patch | valid | 163 / 3 | 461 / 6 | 946 / 15 | 5.79× | 2.05× |
| Patch | invalid | 158 / 4 | 246 / 3 | 694 / 15 | 4.40× | 2.83× |
| Patch | mixed | 156 / 3 | 403 / 5 | 832 / 14 | 5.32× | 2.06× |

### Struct validation: values that are already decoded

These cases do not decode JSON. `Struct` is the go-playground call without conversion of its errors to Velo issues.

| Fixture | State | Velo `ValidateAll` | go-playground, all issues | go-playground `Struct` | Ratio |
|---|---|---:|---:|---:|---:|
| Text | valid | 96.6 / 0 | 1,374 / 12 | 1,366 / 12 | 14.22× |
| Text | invalid | 125 / 1 | 1,598 / 22 | 1,556 / 20 | 12.81× |
| Text | mixed | 101 / 0 | 1,416 / 14 | 1,406 / 14 | 14.06× |
| Bounds | valid | 5.2 / 0 | 1,014 / 21 | 1,016 / 21 | 194.55× |
| Bounds | invalid | 35.8 / 1 | 1,270 / 31 | 1,221 / 29 | 35.48× |
| Bounds | mixed | 13.1 / 0 | 1,081 / 23 | 1,068 / 23 | 82.71× |
| Batch | valid | 113 / 0 | 1,567 / 36 | 1,552 / 36 | 13.85× |
| Batch | invalid | 174 / 2 | 1,910 / 47 | 1,805 / 44 | 11.00× |
| Batch | mixed | 126 / 0 | 1,663 / 38 | 1,630 / 38 | 13.23× |
| Checkout | valid | 34.7 / 0 | 1,538 / 28 | 1,568 / 28 | 44.30× |
| Checkout | invalid | 71.0 / 1 | 1,809 / 37 | 1,725 / 35 | 25.49× |
| Checkout | mixed | 41.8 / 0 | 1,596 / 30 | 1,594 / 29 | 38.15× |
| Patch | valid | 6.4 / 0 | 457 / 9 | 458 / 9 | 70.88× |
| Patch | invalid | 33.7 / 1 | 451 / 13 | 409 / 11 | 13.36× |
| Patch | mixed | 10.9 / 0 | 426 / 9 | 418 / 8 | 38.95× |

### Struct rules: time ratio of each rule

The benchmark of each rule cycles through its valid inputs from the go-playground test suite. The ratios come from the `AllIssues` column of the [upstream matrix](upstream-matrix.md#rule-matrix).

| go-playground time ÷ Velo time | Rules | Rules in the group |
|---|---:|---|
| 1× to 2× | 19 | `datetime`, `ip4_addr`, `ip6_addr`, `ip_addr`, `iso3166_1_alpha2`, `iso3166_1_alpha3`, `iso3166_1_alpha_numeric`, `iso3166_2`, `iso4217_numeric`, `postcode_iso3166_alpha2`, `tcp4_addr`, `tcp6_addr`, `tcp_addr`, `timezone`, `udp4_addr`, `udp6_addr`, `udp_addr`, `uri`, `url` |
| 2× to 5× | 29 | `-`, `alphaunicode`, `bcp47_language_tag`, `cidr`, `cidrv4`, `cidrv6`, `cmyk`, `containsany`, `country_code`, `eth_addr_checksum`, `eu_country_code`, `excludesall`, `hsl`, `hsla`, `https_url`, `ip`, `ipv4`, `ipv6`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric_eu`, `iso4217`, `json`, `min`, `omitnil`, `origin`, `rgb`, `rgba`, `urn_rfc8141` |
| 5× to 10× | 55 | `alphanumunicode`, `bcp47_strict_language_tag`, `boolean`, `btc_addr_bech32`, `contains`, `containsrune`, `credit_card`, `cron`, `endsnotwith`, `endswith`, `eq_ignore_case`, `excludes`, `excludesrune`, `fieldcontains`, `fieldexcludes`, `gt`, `gtefield`, `gtfield`, `hostname_port`, `html`, `html_encoded`, `isbn`, `isbn13`, `isdefault`, `len`, `lowercase`, `lt`, `ltefield`, `ltfield`, `mac`, `max`, `mongodb_connection_string`, `ne`, `ne_ignore_case`, `necsfield`, `noneofci`, `omitempty`, `omitzero`, `oneofci`, `port`, `semver`, `startsnotwith`, `startswith`, `ulid`, `unix_addr`, `uppercase`, `urn_rfc2141`, `uuid`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid4_rfc4122`, `uuid5`, `uuid5_rfc4122`, `uuid_rfc4122` |
| 10× to 20× | 51 | `alpha`, `alphanum`, `alphanumspace`, `alphaspace`, `base64`, `bic`, `bic_iso_9362_2014`, `btc_addr`, `cve`, `datauri`, `e164`, `ein`, `email`, `eq`, `eqcsfield`, `eqfield`, `eth_addr`, `gte`, `hexadecimal`, `hexcolor`, `hostname`, `hostname_rfc1123`, `http_url`, `isbn10`, `issn`, `jwt`, `latitude`, `longitude`, `lte`, `luhn_checksum`, `md4`, `md5`, `mongodb`, `multibyte`, `nefield`, `noneof`, `number`, `numeric`, `oneof`, `printascii`, `ripemd128`, `ripemd160`, `sha256`, `sha384`, `sha512`, `ssn`, `tiger128`, `tiger160`, `tiger192`, `unique`, `url_encoded` |
| 20× to 50× | 21 | `ascii`, `base32`, `base64rawurl`, `base64url`, `dive`, `dns_rfc1035_label`, `excluded_if`, `excluded_unless`, `excluded_with`, `excluded_without`, `excluded_without_all`, `fqdn`, `required`, `required_if`, `required_unless`, `required_with`, `required_with_all`, `required_without`, `required_without_all`, `skip_unless`, `spicedb` |
| 50× or more | 1 | `excluded_with_all` |

<!-- speed tables end -->
