# Speed comparison — 26 October 2026

This report compares the speed of Velo with five other Go JSON Schema libraries and with go-playground/validator. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 3.5× to 7.7× the time of Velo, as medians of 15 request cases. No case was below 2.2×.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 2.9×, 3.1×, and 7.3× the time of Velo.
- **Struct validation, complete JSON requests:** go-playground/validator took 4.2× the time of Velo with generated `DecodeJSON`, and 2.5× the time of Velo with `encoding/json/v2`. The cases with nested structs had the smallest difference, 1.8×.
- **Struct rules:** for the median of 176 rules, go-playground/validator took 7.6× the time of Velo. Velo was slower for one rule, `eth_addr_checksum`.
- **Allocations:** Velo used 9 to 50 allocations for each JSON Schema request, and the other libraries used 35 to 561. For struct requests, Velo used 1 to 7, and go-playground/validator used 13 to 51.

## JSON Schema

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of the 15 cases of each library: five workloads, each with valid, invalid, and mixed input. The second chart gives the time of each valid request.

In the "accept or reject" mode, each library does the least work that its API permits. Velo calls `CheckJSON` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues, and the test converts them to the same sorted list. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Velo validates while it parses, so it does not build a tree of the value first. This is the largest difference between Velo and the other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid. These results predate later changes to the Velo validator; the [performance log](performance-log.md) records their effect.

## Struct validation

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

Each request decodes strict JSON into the struct and collects all issues. Both libraries use the same tags and must return the same issues. Velo has two decoders. Generated `DecodeJSON` reads flat structs directly and uses `encoding/json/v2` for nested structs. The other Velo row and go-playground/validator use `encoding/json/v2`. These results predate the nested `DecodeJSON` path; the [performance log](performance-log.md) records its effect.

For Velo, most of the time of a complete request is decoding. For values that are already decoded, go-playground/validator took 14× to 192× the time of Velo, with a median of 42×. See the tables below.

The rule chart uses the per-rule results of the [upstream matrix](upstream-matrix.md#rule-matrix) of 26 October 2026. Its inputs come from the go-playground test suite. The validator code of Velo did not change after that run.

![Struct rules: go-playground time compared with Velo](../images/validator-rule-speed.svg)

The 21 rules under 2× include the rules for network addresses, URLs, time zones, and country and currency codes. `eth_addr_checksum` computes a Keccak-256 hash. Velo uses a compact loop for the hash, and go-playground/validator uses the unrolled code of `golang.org/x/crypto/sha3`.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The runs started at 18:59 UTC on 26 October 2026. Each case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The tables give the median of the five samples. The machine was not CPU pinned. The code indexer ran at background priority, and the load average was 3 to 4. The highest and the lowest sample of a case differed by 15% or less.
- **JSON Schema fixtures:** the five workloads of `testdata/schema-requests.json` and `testdata/consumer-requests.json`. Each case cycles through 16 prepared bodies. In a mixed case, one body in four is invalid. The schemas use only assertions that all six libraries support. Compilation occurs before the timed loop.
- **JSON Schema decoding:** the other libraries get the value from the same strict `encoding/json/v2` decoder, which rejects duplicate names and invalid UTF-8. santhosh-tekuri/jsonschema, kaptinlin/jsonschema, and xeipuuv/gojsonschema get exact `json.Number` values. google/jsonschema-go and qri-io/jsonschema get `float64` values: google/jsonschema-go gives `json.Number` the string type, and qri-io/jsonschema cannot read it.
- **JSON Schema results:** before each benchmark, each library must give the same acceptance as Velo for each body. In the "all issues" mode, each library must also give the same sorted issue list. The conversion and the sort are in the timed loop. kaptinlin/jsonschema also validates null for a missing required property. The conversion drops that second result, so each library gives one `required` issue.
- **Struct fixtures:** the models in `examples/rules/models.go` and `examples/consumer/models.go`, with go-playground/validator v10.30.5. The go-playground/validator instance is warmed before the timed loop. Both libraries reuse one issue slice. The conversion of go-playground/validator errors to Velo issues is in the timed loop.

## Limits

- The fixtures are small synthetic requests. They are not production traffic. The results do not include HTTP handling, parallel throughput, or tail latency.
- One machine and one core give these results. Another CPU, Go version, or load can change them. Measure the requests of your application before you choose a library for its speed.
- The libraries have different features. For example, go-playground/validator supports custom validators at runtime, and the JSON Schema libraries accept custom format checks. Velo does not. See the [compliance comparison](json-schema-compliance.md) for the correctness of the JSON Schema libraries.
- Velo's JSON Schema times are 3% to 7% higher than in the [comparison of 25 September 2026](consumer-validation.md#measured-schema-results), and the santhosh-tekuri/jsonschema times are within 2%. Several schema features were added after that run. A profile can find the cause.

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
| santhosh-tekuri/jsonschema | v6.0.3 | 3.61× | 2.81× to 4.51× | 2.94× | 2.72× to 3.59× |
| kaptinlin/jsonschema | v0.9.9 | 7.73× | 6.04× to 10.23× | 7.33× | 6.01× to 7.73× |
| google/jsonschema-go | v0.4.3 | 3.98× | 2.93× to 4.59× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 3.48× | 2.24× to 7.71× | 3.09× | 2.21× to 5.69× |
| qri-io/jsonschema | v0.2.1 | 4.95× | 3.52× to 8.64× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
|---|---|---:|---:|---:|---:|---:|---:|
| SignupSubset | valid | 906 / 19 | 2,720 / 66 | 6,244 / 154 | 2,906 / 103 | 3,453 / 107 | 4,481 / 132 |
| SignupSubset | invalid | 736 / 15 | 2,779 / 70 | 7,530 / 184 | 2,154 / 65 | 4,970 / 139 | 5,704 / 170 |
| SignupSubset | mixed | 855 / 18 | 2,740 / 67 | 6,682 / 162 | 2,783 / 93 | 3,908 / 115 | 4,903 / 143 |
| NestedPayloadSubset | valid | 3,091 / 46 | 9,130 / 172 | 21,211 / 461 | 13,051 / 376 | 9,126 / 218 | 19,291 / 522 |
| NestedPayloadSubset | invalid | 2,282 / 36 | 9,375 / 183 | 23,253 / 512 | 7,364 / 194 | 10,369 / 243 | 19,716 / 544 |
| NestedPayloadSubset | mixed | 2,904 / 43 | 9,155 / 174 | 21,714 / 473 | 11,630 / 330 | 9,544 / 224 | 19,450 / 528 |
| ConfigSubset | valid | 1,933 / 35 | 6,983 / 198 | 14,507 / 417 | 7,795 / 272 | 5,758 / 208 | 6,824 / 186 |
| ConfigSubset | invalid | 1,571 / 28 | 7,046 / 197 | 15,782 / 441 | 5,685 / 175 | 8,701 / 248 | 7,283 / 195 |
| ConfigSubset | mixed | 1,876 / 33 | 7,040 / 197 | 14,899 / 423 | 7,462 / 247 | 6,523 / 218 | 6,984 / 188 |
| Checkout | valid | 2,833 / 40 | 10,206 / 223 | 20,901 / 524 | 13,001 / 370 | 7,639 / 217 | 13,619 / 333 |
| Checkout | invalid | 2,318 / 35 | 10,444 / 237 | 22,103 / 554 | 7,226 / 193 | 9,255 / 244 | 13,697 / 339 |
| Checkout | mixed | 2,747 / 39 | 10,289 / 226 | 21,228 / 531 | 11,891 / 332 | 8,055 / 224 | 13,781 / 335 |
| Patch | valid | 605 / 12 | 1,700 / 37 | 3,652 / 95 | 2,464 / 63 | 1,352 / 36 | 2,129 / 60 |
| Patch | invalid | 405 / 9 | 1,516 / 46 | 3,657 / 108 | 1,490 / 39 | 3,120 / 72 | 1,985 / 54 |
| Patch | mixed | 540 / 11 | 1,541 / 35 | 3,357 / 87 | 2,180 / 56 | 1,561 / 37 | 2,025 / 55 |

### JSON Schema: all issues

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 943 / 19 | 2,689 / 66 | 6,294 / 154 | 3,450 / 107 |
| SignupSubset | invalid | 1,018 / 21 | 2,923 / 75 | 7,706 / 185 | 5,092 / 142 |
| SignupSubset | mixed | 927 / 19 | 2,797 / 68 | 6,792 / 162 | 3,948 / 115 |
| NestedPayloadSubset | valid | 3,087 / 46 | 9,070 / 172 | 21,320 / 461 | 9,101 / 218 |
| NestedPayloadSubset | invalid | 3,302 / 50 | 9,534 / 189 | 23,715 / 517 | 10,466 / 245 |
| NestedPayloadSubset | mixed | 3,157 / 47 | 9,196 / 176 | 22,045 / 475 | 9,611 / 224 |
| ConfigSubset | valid | 1,950 / 35 | 7,008 / 198 | 14,480 / 417 | 5,806 / 208 |
| ConfigSubset | invalid | 2,083 / 37 | 7,100 / 202 | 15,979 / 443 | 8,703 / 250 |
| ConfigSubset | mixed | 1,972 / 35 | 7,003 / 199 | 15,239 / 423 | 6,603 / 218 |
| Checkout | valid | 2,837 / 40 | 10,152 / 223 | 21,292 / 530 | 7,640 / 217 |
| Checkout | invalid | 3,024 / 44 | 10,702 / 241 | 22,682 / 561 | 9,349 / 246 |
| Checkout | mixed | 2,887 / 40 | 10,296 / 227 | 21,589 / 538 | 8,119 / 224 |
| Patch | valid | 612 / 12 | 1,698 / 37 | 3,720 / 95 | 1,355 / 36 |
| Patch | invalid | 559 / 14 | 1,599 / 50 | 3,787 / 108 | 3,176 / 73 |
| Patch | mixed | 569 / 12 | 1,549 / 35 | 3,419 / 87 | 1,571 / 38 |

### Struct validation: complete JSON requests

Each cell gives ns/op and allocations per request. The ratios divide the go-playground time by each Velo time.

| Fixture | State | Velo, `DecodeJSON` | Velo, `encoding/json/v2` | go-playground | Ratio to `DecodeJSON` | Ratio to `encoding/json/v2` |
|---|---|---:|---:|---:|---:|---:|
| Text | valid | 505 / 2 | 810 / 1 | 2,094 / 13 | 4.15× | 2.58× |
| Text | invalid | 549 / 2 | 848 / 2 | 2,386 / 24 | 4.34× | 2.81× |
| Text | mixed | 520 / 2 | 836 / 1 | 2,188 / 15 | 4.21× | 2.62× |
| Bounds | valid | 403 / 2 | 709 / 1 | 1,760 / 22 | 4.36× | 2.48× |
| Bounds | invalid | 441 / 2 | 744 / 1 | 2,003 / 32 | 4.54× | 2.69× |
| Bounds | mixed | 417 / 2 | 737 / 1 | 1,832 / 24 | 4.40× | 2.49× |
| Batch | valid | 1,856 / 4 | 1,861 / 4 | 3,347 / 40 | 1.80× | 1.80× |
| Batch | invalid | 1,940 / 5 | 1,933 / 5 | 3,734 / 51 | 1.92× | 1.93× |
| Batch | mixed | 1,949 / 4 | 1,946 / 4 | 3,528 / 42 | 1.81× | 1.81× |
| Checkout | valid | 1,244 / 6 | 1,239 / 6 | 2,782 / 34 | 2.24× | 2.25× |
| Checkout | invalid | 1,229 / 6 | 1,215 / 6 | 3,044 / 43 | 2.48× | 2.51× |
| Checkout | mixed | 1,240 / 6 | 1,223 / 6 | 2,815 / 36 | 2.27× | 2.30× |
| Patch | valid | 220 / 7 | 460 / 6 | 928 / 15 | 4.22× | 2.02× |
| Patch | invalid | 161 / 4 | 220 / 2 | 687 / 15 | 4.27× | 3.12× |
| Patch | mixed | 201 / 6 | 395 / 5 | 840 / 14 | 4.18× | 2.13× |

### Struct validation: values that are already decoded

These cases do not decode JSON. `Struct` is the go-playground call without conversion of its errors to Velo issues.

| Fixture | State | Velo `AppendIssues` | go-playground, all issues | go-playground `Struct` | Ratio |
|---|---|---:|---:|---:|---:|
| Text | valid | 94.7 / 0 | 1,356 / 12 | 1,333 / 12 | 14.32× |
| Text | invalid | 94.1 / 0 | 1,606 / 22 | 1,552 / 20 | 17.06× |
| Text | mixed | 92.2 / 0 | 1,396 / 14 | 1,386 / 14 | 15.15× |
| Bounds | valid | 5.2 / 0 | 1,000 / 21 | 990 / 21 | 191.64× |
| Bounds | invalid | 6.7 / 0 | 1,232 / 31 | 1,199 / 29 | 184.71× |
| Bounds | mixed | 5.7 / 0 | 1,063 / 23 | 1,057 / 23 | 184.97× |
| Batch | valid | 108 / 0 | 1,556 / 36 | 1,558 / 36 | 14.35× |
| Batch | invalid | 138 / 1 | 1,920 / 47 | 1,795 / 44 | 13.95× |
| Batch | mixed | 112 / 0 | 1,644 / 38 | 1,625 / 38 | 14.69× |
| Checkout | valid | 37.0 / 0 | 1,559 / 28 | 1,570 / 28 | 42.15× |
| Checkout | invalid | 47.3 / 0 | 1,786 / 37 | 1,716 / 35 | 37.74× |
| Checkout | mixed | 37.1 / 0 | 1,613 / 30 | 1,591 / 29 | 43.45× |
| Patch | valid | 6.5 / 0 | 445 / 9 | 447 / 9 | 68.30× |
| Patch | invalid | 6.7 / 0 | 455 / 13 | 408 / 11 | 67.79× |
| Patch | mixed | 6.7 / 0 | 430 / 9 | 420 / 8 | 64.08× |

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
