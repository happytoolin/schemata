# Speed comparison — 28 October 2026

This report compares the speed of Velo with five other Go JSON Schema libraries and with go-playground/validator. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 7.55× to 16.68× the time of Velo, as medians of 18 request cases. The lowest case was 2.91×, for santhosh-tekuri/jsonschema on the payment workload.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 6.27×, 6.32×, and 14.70× the time of Velo, as medians of 15 request cases.
- **Struct validation, complete JSON requests:** go-playground/validator took 1.94× the time of Velo, as the median of 15 cases. Both libraries decode with `encoding/json/v2`. The text fields had the smallest difference, 1.27×.
- **Struct rules:** for the median of 171 rules, go-playground/validator took 1.93× the time of Velo. No rule was below 1×. The lowest was `timezone`, at 1.01×.
- **Allocations:** for a valid JSON Schema request, Velo used no allocation in five workloads and 9 in the payment workload. The other libraries used 36 to 788. To collect the issues of an invalid request, Velo used 4 to 7, and the other libraries used 50 to 561. For struct requests, Velo used 2 to 8, and go-playground/validator used 13 to 51.
- **Cost of the quality changes:** Velo now uses `encoding/json/v2`, the regular expressions of go-playground/validator, and library code in place of its own code. A struct request takes 1.52× to 4.06× the time that it took with the removed `DecodeJSON` scanner, with a median of 2.33×. The JSON Schema requests did not change. The [performance log](performance-log.md#removed-for-quality) gives the details.

## JSON Schema

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of each library, and its lowest and highest ratio. The "accept or reject" mode has 18 cases: six workloads, each with valid, invalid, and mixed input. The "all issues" mode has 15 cases. The second chart gives the time of each valid request. The charts use plain names for the workloads. In the tables, the sign-up form is `SignupSubset`, the nested payload is `NestedPayloadSubset`, the configuration is `ConfigSubset`, the checkout order is `Checkout`, the partial update is `Patch`, and the payment is `Payment`.

The payment workload uses `oneOf`, `anyOf`, and `allOf`. The libraries report the failures of `oneOf` and `anyOf` subschemas in different ways, so only the "accept or reject" mode uses this workload.

In the "accept or reject" mode, each library does the least work that its API permits. Velo calls `IsValid` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues and returns them in its own result type. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Velo validates while it parses, so it does not build a tree of the value first. This is the largest difference between Velo and the other libraries. For `oneOf` and `anyOf`, Velo must check one value against more than one subschema. It keeps the bytes of the value and reads them again for each subschema. So the payment workload uses up to 9 allocations, and it gives the lowest ratio for four of the five other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid. The [performance log](performance-log.md) records the changes of 27 October 2026 that cut the time of Velo for these requests by 38% to 55%.

## Struct validation

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

Each request decodes strict JSON into the struct and collects all issues. Both libraries use the same tags and must return the same issues. Both libraries decode the body with `encoding/json/v2`. Generated `DecodeJSON` uses it with the `RejectUnknownMembers` option. The chart uses plain names for the fixtures. In the tables, the text fields are `Text`, the number limits are `Bounds`, the batch of records is `Batch`, the checkout order is `Checkout`, and the partial update is `Patch`.

For Velo, most of the time of a complete request is decoding. For values that are already decoded, go-playground/validator took 1.59× to 201.93× the time of Velo, with a median of 27.17×. The text fields have the smallest difference: their rules use the regular expressions of go-playground/validator, so both libraries run the same `regexp` matches. For an invalid value, each library allocates the issues that it returns. See the tables below.

The rule chart uses the per-rule results of the [upstream matrix](upstream-matrix.md#rule-matrix). The matrix ran after the request cases, on the same day. Its inputs come from the go-playground test suite.

![Struct rules: go-playground time compared with Velo](../images/validator-rule-speed.svg)

88 of the 171 rules are under 2×. Most of these rules use the regular expressions of go-playground/validator or a port of its code, so both libraries do almost the same work. For example, `email` is at 1.10× and `numeric` at 1.93×. `eth_addr_checksum` uses `golang.org/x/crypto/sha3` in the `ext` module, as go-playground/validator does, and is at 1.12×. `btc_addr` uses a port of the go-playground Base58 check, and is at 1.07×. Velo still finds a country or currency code in a bit set with one bit for each possible code. `country_code` is at 11.30×, `iso3166_1_alpha2` at 7.81×, and `iso4217` at 7.49×.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The request cases ran from 17:56 to 18:02 UTC on 28 October 2026, and the upstream matrix ran from 18:17 to 18:50 UTC. The paired runs of the [performance log](performance-log.md#removed-for-quality) ran between them. Each request case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The tables give the median of the samples. The machine was not CPU pinned. The code indexer ran at background priority. The 1-minute load average was 2.61 at the start and 2.79 at the end. In 238 of 243 request cases, the highest and the lowest sample differed by 15% or less. In the other cases, the highest sample was up to 1.33× the lowest one.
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
| santhosh-tekuri/jsonschema | v6.0.3 | 7.55× | 2.91× to 10.51× | 6.27× | 4.51× to 7.99× |
| kaptinlin/jsonschema | v0.9.9 | 16.68× | 10.58× to 23.48× | 14.70× | 10.73× to 16.66× |
| google/jsonschema-go | v0.4.3 | 8.56× | 4.08× to 10.21× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 7.61× | 4.98× to 18.01× | 6.32× | 4.97× to 8.88× |
| qri-io/jsonschema | v0.2.1 | 10.85× | 6.00× to 18.80× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
|---|---|---:|---:|---:|---:|---:|---:|
| SignupSubset | valid | 420 / 0 | 2,747 / 66 | 6,383 / 154 | 2,955 / 103 | 3,510 / 107 | 4,548 / 132 |
| SignupSubset | invalid | 331 / 0 | 2,818 / 70 | 7,655 / 184 | 2,192 / 65 | 5,056 / 139 | 5,826 / 170 |
| SignupSubset | mixed | 392 / 0 | 2,783 / 67 | 6,810 / 162 | 2,818 / 93 | 3,935 / 115 | 4,982 / 143 |
| NestedPayloadSubset | valid | 1,442 / 0 | 9,243 / 172 | 21,866 / 461 | 13,501 / 376 | 9,211 / 218 | 19,844 / 522 |
| NestedPayloadSubset | invalid | 1,075 / 0 | 9,556 / 183 | 23,722 / 512 | 7,417 / 193 | 10,476 / 243 | 20,208 / 544 |
| NestedPayloadSubset | mixed | 1,348 / 0 | 9,300 / 174 | 22,438 / 473 | 12,049 / 330 | 9,617 / 224 | 19,876 / 528 |
| ConfigSubset | valid | 882 / 0 | 7,145 / 198 | 14,727 / 417 | 8,035 / 272 | 5,833 / 208 | 6,953 / 186 |
| ConfigSubset | invalid | 683 / 0 | 7,171 / 197 | 16,025 / 441 | 5,797 / 175 | 8,785 / 248 | 7,411 / 195 |
| ConfigSubset | mixed | 822 / 0 | 7,185 / 197 | 15,120 / 423 | 7,638 / 247 | 6,647 / 218 | 7,144 / 188 |
| Checkout | valid | 1,303 / 0 | 10,434 / 223 | 21,409 / 524 | 13,302 / 370 | 7,707 / 217 | 13,991 / 333 |
| Checkout | invalid | 1,036 / 0 | 10,717 / 237 | 22,572 / 554 | 7,418 / 193 | 9,407 / 244 | 14,200 / 339 |
| Checkout | mixed | 1,260 / 0 | 10,506 / 226 | 21,767 / 531 | 12,231 / 332 | 8,181 / 224 | 14,113 / 335 |
| Patch | valid | 274 / 0 | 1,752 / 37 | 3,727 / 95 | 2,494 / 63 | 1,365 / 36 | 2,199 / 60 |
| Patch | invalid | 176 / 0 | 1,555 / 46 | 3,742 / 108 | 1,523 / 39 | 3,178 / 72 | 2,039 / 54 |
| Patch | mixed | 238 / 0 | 1,571 / 35 | 3,440 / 87 | 2,212 / 56 | 1,587 / 37 | 2,088 / 55 |
| Payment | valid | 3,191 / 9 | 9,293 / 202 | 33,761 / 788 | 13,028 / 361 | 16,007 / 421 | 19,140 / 456 |
| Payment | invalid | 2,148 / 4 | 9,964 / 226 | 35,791 / 845 | 9,756 / 250 | 17,395 / 455 | 18,640 / 454 |
| Payment | mixed | 2,847 / 8 | 9,806 / 212 | 34,504 / 801 | 12,250 / 332 | 16,380 / 425 | 19,175 / 455 |

### JSON Schema: all issues

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 436 / 0 | 2,734 / 66 | 6,414 / 154 | 3,480 / 107 |
| SignupSubset | invalid | 651 / 5 | 2,962 / 75 | 7,897 / 185 | 5,174 / 142 |
| SignupSubset | mixed | 487 / 1 | 2,808 / 68 | 6,915 / 162 | 3,962 / 115 |
| NestedPayloadSubset | valid | 1,455 / 0 | 9,151 / 172 | 21,840 / 461 | 9,202 / 218 |
| NestedPayloadSubset | invalid | 1,761 / 7 | 9,679 / 189 | 24,302 / 517 | 10,584 / 245 |
| NestedPayloadSubset | mixed | 1,531 / 1 | 9,334 / 176 | 22,535 / 475 | 9,661 / 224 |
| ConfigSubset | valid | 887 / 0 | 7,089 / 198 | 14,777 / 417 | 5,861 / 208 |
| ConfigSubset | invalid | 1,110 / 6 | 7,337 / 202 | 16,299 / 443 | 8,915 / 250 |
| ConfigSubset | mixed | 945 / 1 | 7,141 / 199 | 15,216 / 423 | 6,667 / 218 |
| Checkout | valid | 1,306 / 0 | 10,319 / 223 | 21,477 / 530 | 7,715 / 217 |
| Checkout | invalid | 1,552 / 6 | 10,782 / 241 | 23,215 / 561 | 9,444 / 246 |
| Checkout | mixed | 1,381 / 1 | 10,508 / 227 | 21,962 / 538 | 8,134 / 224 |
| Patch | valid | 275 / 0 | 1,724 / 37 | 3,765 / 95 | 1,366 / 36 |
| Patch | invalid | 362 / 4 | 1,632 / 50 | 3,878 / 108 | 3,211 / 73 |
| Patch | mixed | 278 / 0 | 1,575 / 35 | 3,482 / 87 | 1,587 / 38 |

### Struct validation: complete JSON requests

Each cell gives ns/op and allocations per request. The ratio divides the go-playground time by the Velo time.

| Fixture | State | Velo `DecodeJSON` and `ValidateAll` | go-playground | Ratio |
|---|---|---:|---:|---:|
| Text | valid | 1,668 / 2 | 2,112 / 13 | 1.27× |
| Text | invalid | 1,739 / 4 | 2,422 / 24 | 1.39× |
| Text | mixed | 1,731 / 2 | 2,237 / 15 | 1.29× |
| Bounds | valid | 771 / 2 | 1,761 / 22 | 2.28× |
| Bounds | invalid | 827 / 3 | 2,040 / 32 | 2.47× |
| Bounds | mixed | 805 / 2 | 1,863 / 24 | 2.32× |
| Batch | valid | 1,926 / 5 | 3,366 / 40 | 1.75× |
| Batch | invalid | 2,012 / 8 | 3,770 / 51 | 1.87× |
| Batch | mixed | 1,984 / 5 | 3,564 / 42 | 1.80× |
| Checkout | valid | 1,283 / 7 | 2,826 / 34 | 2.20× |
| Checkout | invalid | 1,299 / 8 | 3,045 / 43 | 2.34× |
| Checkout | mixed | 1,296 / 7 | 2,860 / 36 | 2.21× |
| Patch | valid | 486 / 7 | 944 / 15 | 1.94× |
| Patch | invalid | 268 / 4 | 685 / 15 | 2.55× |
| Patch | mixed | 426 / 6 | 826 / 14 | 1.94× |

### Struct validation: values that are already decoded

These cases do not decode JSON. `Struct` is the go-playground call without conversion of its errors to Velo issues.

| Fixture | State | Velo `ValidateAll` | go-playground, all issues | go-playground `Struct` | Ratio |
|---|---|---:|---:|---:|---:|
| Text | valid | 858 / 0 | 1,360 / 12 | 1,356 / 12 | 1.59× |
| Text | invalid | 843 / 1 | 1,619 / 22 | 1,590 / 20 | 1.92× |
| Text | mixed | 844 / 0 | 1,425 / 14 | 1,404 / 14 | 1.69× |
| Bounds | valid | 5.0 / 0 | 1,007 / 21 | 1,004 / 21 | 201.93× |
| Bounds | invalid | 35.2 / 1 | 1,249 / 31 | 1,217 / 29 | 35.50× |
| Bounds | mixed | 12.7 / 0 | 1,080 / 23 | 1,059 / 23 | 84.77× |
| Batch | valid | 113 / 0 | 1,562 / 36 | 1,543 / 36 | 13.77× |
| Batch | invalid | 170 / 2 | 1,894 / 47 | 1,807 / 44 | 11.16× |
| Batch | mixed | 126 / 0 | 1,660 / 38 | 1,616 / 38 | 13.16× |
| Checkout | valid | 29.9 / 0 | 1,565 / 28 | 1,562 / 28 | 52.29× |
| Checkout | invalid | 65.7 / 1 | 1,785 / 37 | 1,690 / 35 | 27.17× |
| Checkout | mixed | 37.4 / 0 | 1,604 / 30 | 1,596 / 29 | 42.95× |
| Patch | valid | 5.7 / 0 | 457 / 9 | 452 / 9 | 80.11× |
| Patch | invalid | 31.8 / 1 | 452 / 13 | 404 / 11 | 14.23× |
| Patch | mixed | 10.0 / 0 | 435 / 9 | 424 / 8 | 43.61× |

### Struct rules: time ratio of each rule

The benchmark of each rule cycles through its valid inputs from the go-playground test suite. The ratios come from the `AllIssues` column of the [upstream matrix](upstream-matrix.md#rule-matrix).
The table leaves out the rules with difference cases in the matrix, because their results differ from go-playground: `dive`, `gt`, `len`, `omitnil`, `required`.

| go-playground time ÷ Velo time | Rules | Rules in the group |
|---|---:|---|
| 1× to 2× | 88 | `alpha`, `alphanum`, `alphanumspace`, `alphanumunicode`, `alphaspace`, `alphaunicode`, `ascii`, `base32`, `base64`, `base64rawurl`, `base64url`, `bcp47_language_tag`, `bcp47_strict_language_tag`, `bic`, `bic_iso_9362_2014`, `btc_addr`, `btc_addr_bech32`, `cidr`, `cidrv4`, `cidrv6`, `cmyk`, `credit_card`, `cron`, `cve`, `datauri`, `datetime`, `dns_rfc1035_label`, `e164`, `ein`, `email`, `eth_addr`, `eth_addr_checksum`, `fqdn`, `hexadecimal`, `hexcolor`, `hostname`, `hostname_port`, `hostname_rfc1123`, `hsl`, `hsla`, `html`, `html_encoded`, `http_url`, `https_url`, `ip4_addr`, `ip6_addr`, `ip_addr`, `ipv6`, `isbn`, `isbn10`, `isbn13`, `iso3166_2`, `issn`, `jwt`, `luhn_checksum`, `mac`, `mongodb_connection_string`, `multibyte`, `numeric`, `origin`, `postcode_iso3166_alpha2`, `printascii`, `rgb`, `rgba`, `semver`, `spicedb`, `ssn`, `tcp4_addr`, `tcp6_addr`, `tcp_addr`, `timezone`, `udp4_addr`, `udp6_addr`, `udp_addr`, `ulid`, `uri`, `url`, `url_encoded`, `urn_rfc2141`, `urn_rfc8141`, `uuid`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid4_rfc4122`, `uuid5`, `uuid5_rfc4122`, `uuid_rfc4122` |
| 2× to 5× | 11 | `-`, `containsany`, `excludesall`, `ip`, `ipv4`, `json`, `latitude`, `longitude`, `number`, `unique`, `uppercase` |
| 5× to 10× | 40 | `boolean`, `contains`, `containsrune`, `endsnotwith`, `endswith`, `eq_ignore_case`, `excludes`, `excludesrune`, `fieldcontains`, `fieldexcludes`, `gtefield`, `gtfield`, `isdefault`, `iso3166_1_alpha2`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu`, `iso4217`, `iso4217_numeric`, `lowercase`, `lt`, `ltefield`, `ltfield`, `max`, `md4`, `min`, `ne`, `ne_ignore_case`, `necsfield`, `noneofci`, `omitempty`, `omitzero`, `oneof`, `oneofci`, `port`, `startsnotwith`, `startswith`, `unix_addr` |
| 10× to 20× | 19 | `country_code`, `eq`, `eqcsfield`, `eqfield`, `eu_country_code`, `gte`, `lte`, `md5`, `mongodb`, `nefield`, `noneof`, `ripemd128`, `ripemd160`, `sha256`, `sha384`, `sha512`, `tiger128`, `tiger160`, `tiger192` |
| 20× to 50× | 12 | `excluded_if`, `excluded_unless`, `excluded_with`, `excluded_without`, `excluded_without_all`, `required_if`, `required_unless`, `required_with`, `required_with_all`, `required_without`, `required_without_all`, `skip_unless` |
| 50× or more | 1 | `excluded_with_all` |

<!-- speed tables end -->
