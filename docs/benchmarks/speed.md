# Speed comparison — 28 and 29 October 2026

This report compares the speed of Velo with five other Go JSON Schema libraries and with go-playground/validator. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 7.43× to 16.46× the time of Velo, as medians of 18 request cases. The lowest case was 2.94×, for santhosh-tekuri/jsonschema on the payment workload.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 6.19×, 6.26×, and 14.40× the time of Velo, as medians of 15 request cases.
- **Struct validation, complete JSON requests:** go-playground/validator took 1.93× the time of Velo, as the median of 15 cases. Both libraries decode with `encoding/json/v2`. The text fields had the smallest difference, 1.25×.
- **Struct rules:** for the median of 171 rules, go-playground/validator took 1.88× the time of Velo. No rule was below 1×. The lowest was `timezone`, at 1.03×.
- **Allocations:** for a valid JSON Schema request, Velo used no allocation in five workloads and 9 in the payment workload. The other libraries used 36 to 788. To collect the issues of an invalid request, Velo used 4 to 7, and the other libraries used 46 to 554. For struct requests, Velo used 2 to 8, and go-playground/validator used 13 to 49.
- **Cost of the quality changes:** Velo now uses `encoding/json/v2`, the regular expressions of go-playground/validator, and library code in place of its own code. A struct request takes 1.52× to 4.06× the time that it took with the removed `DecodeJSON` scanner, with a median of 2.33×. The JSON Schema requests did not change. A second change set on 29 October 2026 replaced more speed-only code with maps, `sort.Search`, and `net/netip`. The request cases did not change with it, but the regex engine and the IDNA checks are slower. The comparison now times the result of each library without the conversion to Velo issues. The [performance log](performance-log.md#removed-for-quality) gives the details.

## JSON Schema

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of each library, and its lowest and highest ratio. The "accept or reject" mode has 18 cases: six workloads, each with valid, invalid, and mixed input. The "all issues" mode has 15 cases. The second chart gives the time of each valid request. The charts use plain names for the workloads. In the tables, the sign-up form is `SignupSubset`, the nested payload is `NestedPayloadSubset`, the configuration is `ConfigSubset`, the checkout order is `Checkout`, the partial update is `Patch`, and the payment is `Payment`.

The payment workload uses `oneOf`, `anyOf`, and `allOf`. The libraries report the failures of `oneOf` and `anyOf` subschemas in different ways, so only the "accept or reject" mode uses this workload.

In the "accept or reject" mode, each library does the least work that its API permits. Velo calls `IsValid` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues and returns them in its own result type. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Velo validates while it parses, so it does not build a tree of the value first. This is the largest difference between Velo and the other libraries. For `oneOf` and `anyOf`, Velo must check one value against more than one subschema. It keeps the bytes of the value and reads them again for each subschema. So the payment workload uses up to 9 allocations, and it gives the lowest ratio for all five other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid. The [performance log](performance-log.md) records the changes of 27 October 2026 that cut the time of Velo for these requests by 38% to 55%.

## Struct validation

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

Each request decodes strict JSON into the struct and collects all issues. Both libraries use the same tags and must return the same issues. Both libraries decode the body with `encoding/json/v2`. Generated `DecodeJSON` uses it with the `RejectUnknownMembers` option. The chart uses plain names for the fixtures. In the tables, the text fields are `Text`, the number limits are `Bounds`, the batch of records is `Batch`, the checkout order is `Checkout`, and the partial update is `Patch`.

For Velo, most of the time of a complete request is decoding. For values that are already decoded, go-playground/validator took 1.57× to 193.73× the time of Velo, with a median of 26.68×. The text fields have the smallest difference: their rules use the regular expressions of go-playground/validator. On the date of these runs, both libraries ran the same `regexp` matches. Velo now runs most of these expressions with `internal/regexdfa`, so these numbers do not show that change. For an invalid value, each library allocates the issues that it returns. See the tables below.

The rule chart uses the per-rule results of the [upstream matrix](upstream-matrix.md#rule-matrix). The matrix ran on 29 October 2026, after the request cases and the paired runs of the performance log. Its inputs come from the go-playground test suite.

![Struct rules: go-playground time compared with Velo](../images/validator-rule-speed.svg)

87 of the 171 rules are under 2×. Most of these rules use the regular expressions of go-playground/validator or a port of its code, so both libraries do almost the same work. For example, `email` is at 1.06× and `numeric` at 1.85×. `eth_addr_checksum` uses `golang.org/x/crypto/sha3` in the `ext` module, as go-playground/validator does, and is at 1.09×. `btc_addr` uses a port of the go-playground Base58 check, and is at 1.06×.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The request cases ran from 23:08 UTC on 28 October to 00:02 UTC on 29 October 2026, and the upstream matrix ran from 04:02 to 04:34 UTC on 29 October. The paired runs of the [performance log](performance-log.md#removed-for-quality) ran between them. Each request case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The tables give the median of the samples. The machine was not CPU pinned, and other jobs ran on it. Each script started when the 1-minute load average was under 2.5 and no other benchmark ran, and it ran again when its samples spread too much. The consumer cases ran eight times, and the tables use the run with the smallest spread. The code indexer ran at background priority. In 223 of 228 request cases, the highest and the lowest sample differed by 15% or less. In the other cases, the highest sample was up to 1.25× the lowest one.
- **JSON Schema fixtures:** the six workloads of `testdata/schema-requests.json` and `testdata/consumer-requests.json`. Each case cycles through 16 prepared bodies. In a mixed case, one body in four is invalid. The schemas use only assertions that all six libraries support. Compilation occurs before the timed loop.
- **JSON Schema decoding:** the other libraries get the value from the same strict `encoding/json/v2` decoder, which rejects duplicate names and invalid UTF-8. santhosh-tekuri/jsonschema, kaptinlin/jsonschema, and xeipuuv/gojsonschema get exact `json.Number` values. google/jsonschema-go and qri-io/jsonschema get `float64` values: google/jsonschema-go gives `json.Number` the string type, and qri-io/jsonschema cannot read it.
- **JSON Schema results:** before each benchmark, each library must give the same acceptance as Velo for each body. In the "all issues" mode, the test also converts the result of each library to a sorted list of Velo issues, and the lists must be equal. The timed loop does not include the conversion and the sort. kaptinlin/jsonschema also validates null for a missing required property. The conversion drops that second result, so each library gives one `required` issue.
- **Struct fixtures:** the models in `examples/rules/models.go` and `examples/consumer/models.go`, with go-playground/validator v10.30.5. The go-playground/validator instance is warmed before the timed loop. Before the timed loop, the test converts the go-playground/validator errors to Velo issues, and they must equal the Velo issues. The timed loop measures the issues of Velo `ValidateAll` and the error of go-playground/validator `Struct`, without the conversion.

## Limits

- The fixtures are small synthetic requests. They are not production traffic. The results do not include HTTP handling, parallel throughput, or tail latency.
- One machine and one core give these results. Another CPU, Go version, or load can change them. Measure the requests of your application before you choose a library for its speed.
- The libraries have different features. For example, go-playground/validator supports custom validators at runtime, and the JSON Schema libraries accept custom format checks. Velo does not. See the [compliance comparison](json-schema-compliance.md) for the correctness of the JSON Schema libraries.
- Only the payment workload uses `oneOf` and `anyOf`. Velo is closest to the other libraries on that workload. If your schemas use many of these keywords, measure them.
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
python3 scripts/share-images.py /tmp/velo-speed-schema.json /tmp/velo-speed-validator.json /tmp/velo-speed-consumer.json
```

`speed-charts.py` writes the four charts in `docs/images` and the tables below. It reads the rule ratios from the [upstream matrix](upstream-matrix.md). Keep the logs and the median files out of git.

`share-images.py` writes four cards to share, in a light and a dark version, in `docs/images/share`. The cards use the same numbers in plain words. The script docstring gives the browser command that makes a PNG at twice the size.

## Results

<!-- speed tables start -->

### JSON Schema: time compared with Velo

The ratio is the library time divided by the Velo time. An accept-or-reject value is the median of 18 cases in six workloads. An all-issues value is the median of 15 cases in five workloads: the libraries report the failures of `oneOf` and `anyOf` subschemas in different ways, so that mode leaves out Payment.

| Library | Version | Accept or reject | Range | All issues | Range |
|---|---|---:|---:|---:|---:|
| Velo | this repository | 1.00× | 1.00× to 1.00× | 1.00× | 1.00× to 1.00× |
| santhosh-tekuri/jsonschema | v6.0.3 | 7.43× | 2.94× to 10.37× | 6.19× | 4.31× to 7.96× |
| kaptinlin/jsonschema | v0.9.9 | 16.46× | 10.52× to 23.20× | 14.40× | 10.36× to 16.55× |
| google/jsonschema-go | v0.4.3 | 8.47× | 4.04× to 10.01× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 7.50× | 4.94× to 17.90× | 6.26× | 4.92× to 8.97× |
| qri-io/jsonschema | v0.2.1 | 10.86× | 5.96× to 18.67× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
|---|---|---:|---:|---:|---:|---:|---:|
| SignupSubset | valid | 416 / 0 | 2,752 / 66 | 6,383 / 154 | 2,922 / 103 | 3,492 / 107 | 4,574 / 132 |
| SignupSubset | invalid | 329 / 0 | 2,794 / 70 | 7,595 / 184 | 2,205 / 65 | 5,154 / 139 | 5,742 / 170 |
| SignupSubset | mixed | 394 / 0 | 2,744 / 67 | 6,725 / 162 | 2,789 / 93 | 3,887 / 115 | 4,915 / 143 |
| NestedPayloadSubset | valid | 1,442 / 0 | 9,215 / 172 | 21,611 / 461 | 13,308 / 376 | 9,222 / 218 | 19,604 / 522 |
| NestedPayloadSubset | invalid | 1,075 / 0 | 9,487 / 183 | 23,836 / 512 | 7,426 / 193 | 10,429 / 243 | 20,069 / 544 |
| NestedPayloadSubset | mixed | 1,350 / 0 | 9,220 / 174 | 22,081 / 473 | 11,812 / 330 | 9,601 / 224 | 19,662 / 528 |
| ConfigSubset | valid | 890 / 0 | 7,101 / 198 | 14,742 / 417 | 7,935 / 272 | 5,775 / 208 | 6,943 / 186 |
| ConfigSubset | invalid | 689 / 0 | 7,146 / 197 | 15,980 / 441 | 5,771 / 175 | 8,663 / 248 | 7,382 / 195 |
| ConfigSubset | mixed | 827 / 0 | 7,149 / 197 | 15,104 / 423 | 7,571 / 247 | 6,624 / 218 | 7,094 / 188 |
| Checkout | valid | 1,306 / 0 | 10,288 / 223 | 21,267 / 524 | 13,075 / 370 | 7,649 / 217 | 13,804 / 333 |
| Checkout | invalid | 1,036 / 0 | 10,583 / 237 | 22,294 / 554 | 7,255 / 193 | 9,324 / 244 | 13,980 / 339 |
| Checkout | mixed | 1,258 / 0 | 10,454 / 226 | 21,524 / 531 | 12,024 / 332 | 8,161 / 224 | 14,038 / 335 |
| Patch | valid | 272 / 0 | 1,711 / 37 | 3,705 / 95 | 2,478 / 63 | 1,351 / 36 | 2,181 / 60 |
| Patch | invalid | 176 / 0 | 1,529 / 46 | 3,702 / 108 | 1,502 / 39 | 3,142 / 72 | 2,015 / 54 |
| Patch | mixed | 240 / 0 | 1,533 / 35 | 3,375 / 87 | 2,184 / 56 | 1,575 / 37 | 2,063 / 55 |
| Payment | valid | 3,204 / 9 | 9,422 / 202 | 33,715 / 788 | 12,933 / 361 | 15,827 / 421 | 19,104 / 456 |
| Payment | invalid | 2,183 / 4 | 9,852 / 226 | 35,534 / 845 | 9,621 / 250 | 17,227 / 455 | 18,466 / 454 |
| Payment | mixed | 2,833 / 8 | 9,655 / 212 | 34,141 / 801 | 12,043 / 332 | 16,181 / 425 | 18,833 / 455 |

### JSON Schema: all issues

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 438 / 0 | 2,696 / 66 | 6,333 / 154 | 3,483 / 107 |
| SignupSubset | invalid | 623 / 5 | 2,795 / 70 | 7,557 / 184 | 5,017 / 139 |
| SignupSubset | mixed | 490 / 1 | 2,734 / 67 | 6,777 / 162 | 3,905 / 115 |
| NestedPayloadSubset | valid | 1,478 / 0 | 9,142 / 172 | 21,786 / 461 | 9,226 / 218 |
| NestedPayloadSubset | invalid | 1,768 / 7 | 9,376 / 183 | 23,488 / 512 | 10,385 / 243 |
| NestedPayloadSubset | mixed | 1,524 / 1 | 9,214 / 174 | 22,137 / 473 | 9,534 / 224 |
| ConfigSubset | valid | 885 / 0 | 7,045 / 198 | 14,651 / 417 | 5,886 / 208 |
| ConfigSubset | invalid | 1,103 / 6 | 7,090 / 197 | 15,884 / 441 | 8,710 / 248 |
| ConfigSubset | mixed | 967 / 1 | 7,112 / 197 | 15,061 / 423 | 6,571 / 218 |
| Checkout | valid | 1,320 / 0 | 10,175 / 223 | 20,863 / 524 | 7,586 / 217 |
| Checkout | invalid | 1,565 / 6 | 10,508 / 237 | 22,318 / 554 | 9,293 / 244 |
| Checkout | mixed | 1,382 / 1 | 10,456 / 226 | 21,427 / 531 | 8,070 / 224 |
| Patch | valid | 277 / 0 | 1,723 / 37 | 3,697 / 95 | 1,361 / 36 |
| Patch | invalid | 360 / 4 | 1,554 / 46 | 3,732 / 108 | 3,231 / 72 |
| Patch | mixed | 284 / 0 | 1,549 / 35 | 3,381 / 87 | 1,575 / 37 |

### Struct validation: complete JSON requests

Each cell gives ns/op and allocations per request. The ratio divides the go-playground time by the Velo time.

| Fixture | State | Velo `DecodeJSON` and `ValidateAll` | go-playground | Ratio |
|---|---|---:|---:|---:|
| Text | valid | 1,665 / 2 | 2,079 / 13 | 1.25× |
| Text | invalid | 1,719 / 4 | 2,335 / 22 | 1.36× |
| Text | mixed | 1,706 / 2 | 2,165 / 15 | 1.27× |
| Bounds | valid | 765 / 2 | 1,746 / 22 | 2.28× |
| Bounds | invalid | 810 / 3 | 1,985 / 30 | 2.45× |
| Bounds | mixed | 789 / 2 | 1,841 / 24 | 2.33× |
| Batch | valid | 1,906 / 5 | 3,366 / 40 | 1.77× |
| Batch | invalid | 1,997 / 8 | 3,657 / 49 | 1.83× |
| Batch | mixed | 1,960 / 5 | 3,471 / 42 | 1.77× |
| Checkout | valid | 1,314 / 7 | 2,884 / 34 | 2.19× |
| Checkout | invalid | 1,321 / 8 | 3,010 / 41 | 2.28× |
| Checkout | mixed | 1,319 / 7 | 2,918 / 35 | 2.21× |
| Patch | valid | 499 / 7 | 954 / 15 | 1.91× |
| Patch | invalid | 278 / 4 | 648 / 14 | 2.33× |
| Patch | mixed | 441 / 6 | 849 / 13 | 1.93× |

### Struct validation: values that are already decoded

These cases do not decode JSON.

| Fixture | State | Velo `ValidateAll` | go-playground `Struct` | Ratio |
|---|---|---:|---:|---:|
| Text | valid | 862 / 0 | 1,357 / 12 | 1.57× |
| Text | invalid | 848 / 1 | 1,562 / 20 | 1.84× |
| Text | mixed | 825 / 0 | 1,387 / 14 | 1.68× |
| Bounds | valid | 5.2 / 0 | 1,008 / 21 | 193.73× |
| Bounds | invalid | 35.1 / 1 | 1,212 / 29 | 34.51× |
| Bounds | mixed | 13.0 / 0 | 1,062 / 23 | 81.94× |
| Batch | valid | 102 / 0 | 1,555 / 36 | 15.29× |
| Batch | invalid | 165 / 2 | 1,793 / 44 | 10.86× |
| Batch | mixed | 119 / 0 | 1,617 / 38 | 13.59× |
| Checkout | valid | 29.0 / 0 | 1,576 / 28 | 54.36× |
| Checkout | invalid | 66.2 / 1 | 1,766 / 35 | 26.68× |
| Checkout | mixed | 39.1 / 0 | 1,635 / 29 | 41.78× |
| Patch | valid | 6.1 / 0 | 460 / 9 | 76.02× |
| Patch | invalid | 32.8 / 1 | 413 / 11 | 12.58× |
| Patch | mixed | 10.5 / 0 | 431 / 8 | 41.02× |

### Struct rules: time ratio of each rule

The benchmark of each rule cycles through its valid inputs from the go-playground test suite. The ratios come from the `AllIssues` column of the [upstream matrix](upstream-matrix.md#rule-matrix).
The table leaves out the rules with difference cases in the matrix, because their results differ from go-playground: `dive`, `gt`, `len`, `omitnil`, `required`.

| go-playground time ÷ Velo time | Rules | Rules in the group |
|---|---:|---|
| 1× to 2× | 87 | `alpha`, `alphanum`, `alphanumspace`, `alphanumunicode`, `alphaspace`, `alphaunicode`, `ascii`, `base32`, `base64`, `base64rawurl`, `base64url`, `bcp47_language_tag`, `bcp47_strict_language_tag`, `bic`, `bic_iso_9362_2014`, `btc_addr`, `btc_addr_bech32`, `cidr`, `cidrv4`, `cidrv6`, `cmyk`, `credit_card`, `cron`, `cve`, `datauri`, `datetime`, `dns_rfc1035_label`, `e164`, `ein`, `email`, `eth_addr`, `eth_addr_checksum`, `fqdn`, `hexadecimal`, `hexcolor`, `hostname`, `hostname_port`, `hostname_rfc1123`, `hsl`, `hsla`, `html`, `html_encoded`, `http_url`, `https_url`, `ip4_addr`, `ip6_addr`, `ip_addr`, `ipv6`, `isbn`, `isbn10`, `isbn13`, `issn`, `jwt`, `luhn_checksum`, `mac`, `mongodb_connection_string`, `multibyte`, `numeric`, `origin`, `postcode_iso3166_alpha2`, `printascii`, `rgb`, `rgba`, `semver`, `spicedb`, `ssn`, `tcp4_addr`, `tcp6_addr`, `tcp_addr`, `timezone`, `udp4_addr`, `udp6_addr`, `udp_addr`, `ulid`, `uri`, `url`, `url_encoded`, `urn_rfc2141`, `urn_rfc8141`, `uuid`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid4_rfc4122`, `uuid5`, `uuid5_rfc4122`, `uuid_rfc4122` |
| 2× to 5× | 19 | `-`, `containsany`, `excludesall`, `ip`, `ipv4`, `iso3166_1_alpha2`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric`, `iso3166_2`, `iso4217`, `json`, `latitude`, `longitude`, `lowercase`, `number`, `unique`, `uppercase` |
| 5× to 10× | 40 | `boolean`, `contains`, `containsrune`, `country_code`, `endsnotwith`, `endswith`, `eq_ignore_case`, `eqcsfield`, `eqfield`, `eu_country_code`, `excludes`, `excludesrune`, `fieldcontains`, `fieldexcludes`, `gte`, `gtefield`, `gtfield`, `isdefault`, `iso3166_1_alpha_numeric_eu`, `iso4217_numeric`, `lt`, `lte`, `ltefield`, `ltfield`, `max`, `min`, `ne`, `ne_ignore_case`, `necsfield`, `nefield`, `noneof`, `noneofci`, `omitempty`, `omitzero`, `oneof`, `oneofci`, `port`, `startsnotwith`, `startswith`, `unix_addr` |
| 10× to 20× | 12 | `eq`, `md4`, `md5`, `mongodb`, `ripemd128`, `ripemd160`, `sha256`, `sha384`, `sha512`, `tiger128`, `tiger160`, `tiger192` |
| 20× to 50× | 13 | `excluded_if`, `excluded_unless`, `excluded_with`, `excluded_with_all`, `excluded_without`, `excluded_without_all`, `required_if`, `required_unless`, `required_with`, `required_with_all`, `required_without`, `required_without_all`, `skip_unless` |

<!-- speed tables end -->
