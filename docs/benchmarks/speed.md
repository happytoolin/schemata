# Speed comparison — 28 October 2026

This report compares the speed of Velo with five other Go JSON Schema libraries and with go-playground/validator. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 8.0× to 17.1× the time of Velo, as medians of 15 request cases. No case was below 4.9×.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 6.2×, 6.3×, and 14.6× the time of Velo.
- **Struct validation, complete JSON requests:** go-playground/validator took 5.0× the time of Velo with generated `DecodeJSON`, and 2.4× the time of Velo with `encoding/json/v2`. `Batch` had the smallest difference, 2.8×.
- **Struct rules:** for the median of 176 rules, go-playground/validator took 8.6× the time of Velo. No rule was below 1×. The lowest was `timezone`, at 1.02×.
- **Allocations:** Velo used no allocation for a valid JSON Schema request and up to 7 to collect the issues of an invalid one. The other libraries used 35 to 561. For struct requests, Velo used 1 to 7, and go-playground/validator used 13 to 51.

## JSON Schema

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of each library, and its lowest and highest ratio, over 15 cases: five workloads, each with valid, invalid, and mixed input. The second chart gives the time of each valid request. The charts use plain names for the workloads. In the tables, the sign-up form is `SignupSubset`, the nested payload is `NestedPayloadSubset`, the configuration is `ConfigSubset`, the checkout order is `Checkout`, and the partial update is `Patch`.

In the "accept or reject" mode, each library does the least work that its API permits. Velo calls `IsValid` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues, and the test converts them to the same sorted list. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Velo validates while it parses, so it does not build a tree of the value first. This is the largest difference between Velo and the other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid. The [performance log](performance-log.md) records the changes of 27 October 2026 that cut the time of Velo for these requests by 38% to 55%.

## Struct validation

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

Each request decodes strict JSON into the struct and collects all issues. Both libraries use the same tags and must return the same issues. Velo has two decoders. Generated `DecodeJSON` reads a body of up to 4 KiB with its own scanner, also with nested structs, pointers to structs, and slices. It uses `encoding/json/v2` for a larger body. All five fixture bodies are under 4 KiB. The largest is the 1,029-byte `Batch` body. The "Velo, standard decoder" row and go-playground/validator use `encoding/json/v2`. The chart uses plain names for the fixtures. In the tables, the text fields are `Text`, the number limits are `Bounds`, the batch of records is `Batch`, the checkout order is `Checkout`, and the partial update is `Patch`.

For Velo, most of the time of a complete request is decoding. For values that are already decoded, go-playground/validator took 11× to 191× the time of Velo, with a median of 25×. For an invalid value, Velo `ValidateAll` allocates the slice that it returns, and go-playground/validator reuses one slice. See the tables below.

The rule chart uses the per-rule results of the [upstream matrix](upstream-matrix.md#rule-matrix). The matrix ran again on the same day as the request cases. Its inputs come from the go-playground test suite.

![Struct rules: go-playground time compared with Velo](../images/validator-rule-speed.svg)

The 14 rules under 2× include the rules for network addresses, URLs, time zones, ISO 3166-2 subdivision codes, and postal codes. Since 28 October 2026, Velo finds a country or currency code in a bit set with one bit for each possible code. The country and currency rules changed from 1.5×–4.1× to 7.4×–14.7×. `eth_addr_checksum` computes a Keccak-256 hash. In the run of 26 October 2026, Velo used a compact loop for the hash and took 4.2× the time of go-playground/validator, which uses the unrolled code of `golang.org/x/crypto/sha3`. Velo now uses unrolled code too, and go-playground/validator takes 2.2× the time of Velo. A new Base58 decoder changed `btc_addr` from 2.5× to 10.8×.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The runs started at 12:32 UTC on 28 October 2026. The JSON Schema cases ran again at 13:09 UTC, because the first run started when the load from the fuzz tests was still high. The tables use the second run. The median ratios of the two runs differ by 0.1× or less. Each case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The tables give the median of the samples. The machine was not CPU pinned. The code indexer ran at background priority, and the load average was about 2. In 223 of 240 cases, the highest and the lowest sample differed by 15% or less. In the other cases, the highest sample was up to 3.62× the lowest one.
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
python3 scripts/share-images.py /tmp/velo-speed-schema.json /tmp/velo-speed-validator.json /tmp/velo-speed-consumer.json
```

`speed-charts.py` writes the four charts in `docs/images` and the tables below. It reads the rule ratios from the [upstream matrix](upstream-matrix.md). Keep the logs and the median files out of git.

`share-images.py` writes four cards to share, in a light and a dark version, in `docs/images/share`. The cards use the same numbers in plain words. The script docstring gives the browser command that makes a PNG at twice the size.

## Results

<!-- speed tables start -->

### JSON Schema: time compared with Velo

The ratio is the library time divided by the Velo time. Each value is the median of the 15 cases.

| Library | Version | Accept or reject | Range | All issues | Range |
|---|---|---:|---:|---:|---:|
| Velo | this repository | 1.00× | 1.00× to 1.00× | 1.00× | 1.00× to 1.00× |
| santhosh-tekuri/jsonschema | v6.0.3 | 8.10× | 6.29× to 10.40× | 6.20× | 4.52× to 7.92× |
| kaptinlin/jsonschema | v0.9.9 | 17.08× | 13.62× to 23.26× | 14.63× | 10.66× to 16.49× |
| google/jsonschema-go | v0.4.3 | 8.89× | 6.61× to 10.16× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 7.96× | 4.98× to 17.71× | 6.30× | 4.89× to 8.88× |
| qri-io/jsonschema | v0.2.1 | 11.09× | 7.93× to 18.53× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
|---|---|---:|---:|---:|---:|---:|---:|
| SignupSubset | valid | 419 / 0 | 2,773 / 66 | 6,396 / 154 | 2,990 / 103 | 3,491 / 107 | 4,519 / 132 |
| SignupSubset | invalid | 332 / 0 | 2,833 / 70 | 7,627 / 184 | 2,194 / 65 | 5,073 / 139 | 5,824 / 170 |
| SignupSubset | mixed | 396 / 0 | 2,762 / 67 | 6,773 / 162 | 2,818 / 93 | 3,917 / 115 | 4,948 / 143 |
| NestedPayloadSubset | valid | 1,458 / 0 | 9,165 / 172 | 21,657 / 461 | 13,588 / 376 | 9,198 / 218 | 19,579 / 522 |
| NestedPayloadSubset | invalid | 1,085 / 0 | 9,447 / 183 | 23,630 / 512 | 7,431 / 193 | 10,423 / 243 | 20,102 / 544 |
| NestedPayloadSubset | mixed | 1,351 / 0 | 9,292 / 174 | 22,222 / 473 | 12,013 / 330 | 9,549 / 224 | 19,802 / 528 |
| ConfigSubset | valid | 876 / 0 | 7,091 / 198 | 14,697 / 417 | 8,083 / 272 | 5,808 / 208 | 6,942 / 186 |
| ConfigSubset | invalid | 683 / 0 | 7,102 / 197 | 15,891 / 441 | 5,780 / 175 | 8,706 / 248 | 7,356 / 195 |
| ConfigSubset | mixed | 828 / 0 | 7,251 / 197 | 15,043 / 423 | 7,585 / 247 | 6,587 / 218 | 7,114 / 188 |
| Checkout | valid | 1,303 / 0 | 10,242 / 223 | 21,113 / 524 | 13,240 / 370 | 7,621 / 217 | 13,847 / 333 |
| Checkout | invalid | 1,040 / 0 | 10,585 / 237 | 22,392 / 554 | 7,330 / 193 | 9,262 / 244 | 13,985 / 339 |
| Checkout | mixed | 1,256 / 0 | 10,388 / 226 | 21,479 / 531 | 12,001 / 332 | 8,074 / 224 | 13,925 / 335 |
| Patch | valid | 272 / 0 | 1,721 / 37 | 3,704 / 95 | 2,485 / 63 | 1,355 / 36 | 2,158 / 60 |
| Patch | invalid | 177 / 0 | 1,544 / 46 | 3,713 / 108 | 1,500 / 39 | 3,135 / 72 | 2,010 / 54 |
| Patch | mixed | 240 / 0 | 1,554 / 35 | 3,401 / 87 | 2,210 / 56 | 1,576 / 37 | 2,049 / 55 |

### JSON Schema: all issues

Each cell gives ns/op and allocations per request.

| Workload | State | Velo | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 440 / 0 | 2,730 / 66 | 6,443 / 154 | 3,492 / 107 |
| SignupSubset | invalid | 647 / 5 | 2,954 / 75 | 7,859 / 185 | 5,190 / 142 |
| SignupSubset | mixed | 486 / 1 | 2,795 / 68 | 6,883 / 162 | 3,953 / 115 |
| NestedPayloadSubset | valid | 1,469 / 0 | 9,164 / 172 | 21,697 / 461 | 9,199 / 218 |
| NestedPayloadSubset | invalid | 1,760 / 7 | 9,650 / 189 | 24,107 / 517 | 10,575 / 245 |
| NestedPayloadSubset | mixed | 1,526 / 1 | 9,294 / 176 | 22,364 / 475 | 9,618 / 224 |
| ConfigSubset | valid | 892 / 0 | 7,067 / 198 | 14,717 / 417 | 5,794 / 208 |
| ConfigSubset | invalid | 1,113 / 6 | 7,244 / 202 | 16,285 / 443 | 8,821 / 250 |
| ConfigSubset | mixed | 947 / 1 | 7,175 / 199 | 15,183 / 423 | 6,658 / 218 |
| Checkout | valid | 1,310 / 0 | 10,263 / 223 | 21,581 / 530 | 7,648 / 217 |
| Checkout | invalid | 1,553 / 6 | 10,734 / 241 | 23,117 / 561 | 9,362 / 246 |
| Checkout | mixed | 1,370 / 1 | 10,392 / 227 | 21,948 / 538 | 8,109 / 224 |
| Patch | valid | 278 / 0 | 1,721 / 37 | 3,776 / 95 | 1,358 / 36 |
| Patch | invalid | 361 / 4 | 1,632 / 50 | 3,851 / 108 | 3,208 / 73 |
| Patch | mixed | 280 / 0 | 1,558 / 35 | 3,456 / 87 | 1,583 / 38 |

### Struct validation: complete JSON requests

Each cell gives ns/op and allocations per request. The ratios divide the go-playground time by each Velo time.

| Fixture | State | Velo, `DecodeJSON` | Velo, `encoding/json/v2` | go-playground | Ratio to `DecodeJSON` | Ratio to `encoding/json/v2` |
|---|---|---:|---:|---:|---:|---:|
| Text | valid | 410 / 2 | 806 / 1 | 2,080 / 13 | 5.08× | 2.58× |
| Text | invalid | 478 / 3 | 889 / 3 | 2,387 / 24 | 4.99× | 2.69× |
| Text | mixed | 430 / 2 | 845 / 1 | 2,200 / 15 | 5.12× | 2.60× |
| Bounds | valid | 285 / 2 | 722 / 1 | 1,755 / 22 | 6.15× | 2.43× |
| Bounds | invalid | 352 / 3 | 776 / 2 | 2,035 / 32 | 5.78× | 2.62× |
| Bounds | mixed | 305 / 2 | 748 / 1 | 1,859 / 24 | 6.10× | 2.48× |
| Batch | valid | 1,205 / 5 | 1,872 / 4 | 3,365 / 40 | 2.79× | 1.80× |
| Batch | invalid | 1,314 / 7 | 2,000 / 7 | 3,781 / 51 | 2.88× | 1.89× |
| Batch | mixed | 1,235 / 5 | 1,980 / 4 | 3,516 / 42 | 2.85× | 1.78× |
| Checkout | valid | 626 / 6 | 1,235 / 6 | 2,828 / 34 | 4.52× | 2.29× |
| Checkout | invalid | 667 / 7 | 1,257 / 7 | 3,047 / 43 | 4.57× | 2.42× |
| Checkout | mixed | 638 / 6 | 1,242 / 6 | 2,887 / 36 | 4.53× | 2.32× |
| Patch | valid | 162 / 3 | 458 / 6 | 940 / 15 | 5.79× | 2.05× |
| Patch | invalid | 156 / 4 | 245 / 3 | 680 / 15 | 4.35× | 2.78× |
| Patch | mixed | 155 / 3 | 400 / 5 | 835 / 14 | 5.39× | 2.08× |

### Struct validation: values that are already decoded

These cases do not decode JSON. `Struct` is the go-playground call without conversion of its errors to Velo issues.

| Fixture | State | Velo `ValidateAll` | go-playground, all issues | go-playground `Struct` | Ratio |
|---|---|---:|---:|---:|---:|
| Text | valid | 95.9 / 0 | 1,367 / 12 | 1,357 / 12 | 14.25× |
| Text | invalid | 125 / 1 | 1,604 / 22 | 1,547 / 20 | 12.84× |
| Text | mixed | 100 / 0 | 1,425 / 14 | 1,401 / 14 | 14.21× |
| Bounds | valid | 5.2 / 0 | 1,002 / 21 | 999 / 21 | 190.86× |
| Bounds | invalid | 35.9 / 1 | 1,250 / 31 | 1,210 / 29 | 34.78× |
| Bounds | mixed | 13.0 / 0 | 1,073 / 23 | 1,057 / 23 | 82.54× |
| Batch | valid | 102 / 0 | 1,550 / 36 | 1,558 / 36 | 15.15× |
| Batch | invalid | 166 / 2 | 1,904 / 47 | 1,801 / 44 | 11.45× |
| Batch | mixed | 119 / 0 | 1,646 / 38 | 1,613 / 38 | 13.80× |
| Checkout | valid | 35.8 / 0 | 1,552 / 28 | 1,542 / 28 | 43.35× |
| Checkout | invalid | 70.9 / 1 | 1,797 / 37 | 1,719 / 35 | 25.35× |
| Checkout | mixed | 42.6 / 0 | 1,620 / 30 | 1,591 / 29 | 38.05× |
| Patch | valid | 6.0 / 0 | 455 / 9 | 459 / 9 | 75.90× |
| Patch | invalid | 32.7 / 1 | 452 / 13 | 408 / 11 | 13.80× |
| Patch | mixed | 10.6 / 0 | 435 / 9 | 425 / 8 | 41.15× |

### Struct rules: time ratio of each rule

The benchmark of each rule cycles through its valid inputs from the go-playground test suite. The ratios come from the `AllIssues` column of the [upstream matrix](upstream-matrix.md#rule-matrix).

| go-playground time ÷ Velo time | Rules | Rules in the group |
|---|---:|---|
| 1× to 2× | 14 | `ip4_addr`, `ip6_addr`, `ip_addr`, `iso3166_2`, `postcode_iso3166_alpha2`, `tcp4_addr`, `tcp6_addr`, `tcp_addr`, `timezone`, `udp4_addr`, `udp6_addr`, `udp_addr`, `uri`, `url` |
| 2× to 5× | 25 | `-`, `alphaunicode`, `bcp47_language_tag`, `btc_addr_bech32`, `cidr`, `cidrv4`, `cidrv6`, `cmyk`, `containsany`, `datetime`, `eth_addr_checksum`, `excludesall`, `hsl`, `hsla`, `https_url`, `ip`, `ipv4`, `ipv6`, `json`, `min`, `omitnil`, `origin`, `rgb`, `rgba`, `urn_rfc8141` |
| 5× to 10× | 63 | `alphanumunicode`, `bcp47_strict_language_tag`, `boolean`, `contains`, `containsrune`, `credit_card`, `cron`, `endsnotwith`, `endswith`, `eq_ignore_case`, `excludes`, `excludesrune`, `fieldcontains`, `fieldexcludes`, `gt`, `gtefield`, `gtfield`, `hostname_port`, `html`, `html_encoded`, `isbn`, `isbn10`, `isbn13`, `isdefault`, `iso3166_1_alpha2`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu`, `iso4217`, `iso4217_numeric`, `len`, `lowercase`, `lt`, `ltefield`, `ltfield`, `mac`, `max`, `mongodb_connection_string`, `ne`, `ne_ignore_case`, `necsfield`, `noneofci`, `omitempty`, `omitzero`, `oneofci`, `port`, `semver`, `startsnotwith`, `startswith`, `ulid`, `unix_addr`, `uppercase`, `urn_rfc2141`, `uuid`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid4_rfc4122`, `uuid5`, `uuid5_rfc4122`, `uuid_rfc4122` |
| 10× to 20× | 52 | `alpha`, `alphanum`, `alphanumspace`, `alphaspace`, `base64`, `bic`, `bic_iso_9362_2014`, `btc_addr`, `country_code`, `cve`, `datauri`, `e164`, `ein`, `email`, `eq`, `eqcsfield`, `eqfield`, `eth_addr`, `eu_country_code`, `gte`, `hexadecimal`, `hexcolor`, `hostname`, `hostname_rfc1123`, `http_url`, `issn`, `jwt`, `latitude`, `longitude`, `lte`, `luhn_checksum`, `md4`, `md5`, `mongodb`, `multibyte`, `nefield`, `noneof`, `number`, `numeric`, `oneof`, `printascii`, `ripemd128`, `ripemd160`, `sha256`, `sha384`, `sha512`, `ssn`, `tiger128`, `tiger160`, `tiger192`, `unique`, `url_encoded` |
| 20× to 50× | 21 | `ascii`, `base32`, `base64rawurl`, `base64url`, `dive`, `dns_rfc1035_label`, `excluded_if`, `excluded_unless`, `excluded_with`, `excluded_without`, `excluded_without_all`, `fqdn`, `required`, `required_if`, `required_unless`, `required_with`, `required_with_all`, `required_without`, `required_without_all`, `skip_unless`, `spicedb` |
| 50× or more | 1 | `excluded_with_all` |

<!-- speed tables end -->
