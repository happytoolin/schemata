# Speed comparison

This report compares the speed of Schemata with five other Go JSON Schema libraries. The [compliance comparison](json-schema-compliance.md) uses the same JSON Schema libraries. The results are for the fixtures in this repository on one machine. They are not a general speed guarantee.

## Summary

- **JSON Schema, accept or reject:** the five other libraries took 7.43× to 16.46× the time of Schemata, as medians of 18 request cases. The lowest case was 2.94×, for santhosh-tekuri/jsonschema on the payment workload.
- **JSON Schema, all issues:** santhosh-tekuri/jsonschema, xeipuuv/gojsonschema, and kaptinlin/jsonschema took 6.19×, 6.26×, and 14.40× the time of Schemata, as medians of 15 request cases.
- **Allocations:** for a valid JSON Schema request, Schemata used no allocation in five workloads and 9 in the payment workload. The other libraries used 36 to 788. To collect the issues of an invalid request, Schemata used 4 to 7, and the other libraries used 46 to 554.

## JSON Schema

![JSON Schema: time per request compared with Schemata](../images/json-schema-speed.svg)

![JSON Schema: time per valid request by workload](../images/json-schema-speed-requests.svg)

Each request decodes strict JSON and validates it with a compiled schema. The first chart gives the median time ratio of each library, and its lowest and highest ratio. The "accept or reject" mode has 18 cases: six workloads, each with valid, invalid, and mixed input. The "all issues" mode has 15 cases. The second chart gives the time of each valid request. The charts use plain names for the workloads. In the tables, the sign-up form is `SignupSubset`, the nested payload is `NestedPayloadSubset`, the configuration is `ConfigSubset`, the checkout order is `Checkout`, the partial update is `Patch`, and the payment is `Payment`.

The payment workload uses `oneOf`, `anyOf`, and `allOf`. The libraries report the failures of `oneOf` and `anyOf` subschemas in different ways, so only the "accept or reject" mode uses this workload.

In the "accept or reject" mode, each library does the least work that its API permits. Schemata calls `IsValid` on the bytes. The other libraries decode the bytes into a Go value and validate that value. In the "all issues" mode, each library also collects all issues and returns them in its own result type. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error, so these two libraries are not in that mode.

Schemata validates while it parses, so it does not build a tree of the value first. This is the largest difference between Schemata and the other libraries. For `oneOf` and `anyOf`, Schemata must check one value against more than one subschema. It keeps the bytes of the value and reads them again for each subschema. So the payment workload uses up to 9 allocations, and it gives the lowest ratio for all five other libraries. kaptinlin/jsonschema also makes a result with formatted paths for each property and each item, also when the value is valid.

## Method

- **Machine:** Apple M4, darwin/arm64, Go 1.27.1. The request cases ran from 23:08 UTC on 28 October to 00:02 UTC on 29 October 2026. Each request case has five serial 200 ms samples with `GOMAXPROCS=1` and `-cpu=1`. The tables give the median of the samples. The machine was not CPU pinned, and other jobs ran on it. Each script started when the 1-minute load average was under 2.5 and no other benchmark ran, and it ran again when its samples spread too much.
- **JSON Schema fixtures:** the six workloads of `testdata/schema-requests.json` and `testdata/consumer-requests.json`. Each case cycles through 16 prepared bodies. In a mixed case, one body in four is invalid. The schemas use only assertions that all six libraries support. Compilation occurs before the timed loop.
- **JSON Schema decoding:** the other libraries get the value from the same strict `encoding/json/v2` decoder, which rejects duplicate names and invalid UTF-8. santhosh-tekuri/jsonschema, kaptinlin/jsonschema, and xeipuuv/gojsonschema get exact `json.Number` values. google/jsonschema-go and qri-io/jsonschema get `float64` values: google/jsonschema-go gives `json.Number` the string type, and qri-io/jsonschema cannot read it.
- **JSON Schema results:** before each benchmark, each library must give the same acceptance as Schemata for each body. In the "all issues" mode, the test also converts the result of each library to a sorted list of Schemata issues, and the lists must be equal. The timed loop does not include the conversion and the sort. kaptinlin/jsonschema also validates null for a missing required property. The conversion drops that second result, so each library gives one `required` issue.
## Limits

- The fixtures are small synthetic requests. They are not production traffic. The results do not include HTTP handling, parallel throughput, or tail latency.
- One machine and one core give these results. Another CPU, Go version, or load can change them. Measure the requests of your application before you choose a library for its speed.
- The libraries have different features. For example, the other libraries accept custom format checks. Schemata does not. See the [compliance comparison](json-schema-compliance.md) for the correctness of the JSON Schema libraries.
- Only the payment workload uses `oneOf` and `anyOf`. Schemata is closest to the other libraries on that workload. If your schemas use many of these keywords, measure them.
- The JSON Schema request bodies are indented JSON. A compact body has less white space to skip, so each library can take less time for it.

## Run the comparison

Run the correctness checks first. Then run each timing script alone, and write the medians:

```sh
sh scripts/check.sh benchmarks/schema
sh scripts/bench-schema-libraries.sh /tmp/schemata-speed-schema.txt
python3 scripts/bench-summary.py /tmp/schemata-speed-schema.txt
python3 scripts/speed-charts.py /tmp/schemata-speed-schema.json
python3 scripts/share-images.py /tmp/schemata-speed-schema.json
```

`speed-charts.py` writes the two charts in `docs/images` and the tables below. Keep the log and the median file out of git.

`share-images.py` writes a card to share, in a light and a dark version, in `docs/images/share`. The card uses the same numbers. The script docstring gives the browser command that makes a PNG at twice the size.

## Results

<!-- speed tables start -->

### JSON Schema: time compared with Schemata

The ratio is the library time divided by the Schemata time. An accept-or-reject value is the median of 18 cases in six workloads. An all-issues value is the median of 15 cases in five workloads: the libraries report the failures of `oneOf` and `anyOf` subschemas in different ways, so that mode leaves out Payment.

| Library | Version | Accept or reject | Range | All issues | Range |
|---|---|---:|---:|---:|---:|
| Schemata | this repository | 1.00× | 1.00× to 1.00× | 1.00× | 1.00× to 1.00× |
| santhosh-tekuri/jsonschema | v6.0.3 | 7.43× | 2.94× to 10.37× | 6.19× | 4.31× to 7.96× |
| kaptinlin/jsonschema | v0.9.9 | 16.46× | 10.52× to 23.20× | 14.40× | 10.36× to 16.55× |
| google/jsonschema-go | v0.4.3 | 8.47× | 4.04× to 10.01× | not measured |  |
| xeipuuv/gojsonschema | v1.2.0 | 7.50× | 4.94× to 17.90× | 6.26× | 4.92× to 8.97× |
| qri-io/jsonschema | v0.2.1 | 10.86× | 5.96× to 18.67× | not measured |  |

### JSON Schema: accept or reject

Each cell gives ns/op and allocations per request.

| Workload | State | Schemata | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | google/jsonschema-go | xeipuuv/gojsonschema | qri-io/jsonschema |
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

| Workload | State | Schemata | santhosh-tekuri/jsonschema | kaptinlin/jsonschema | xeipuuv/gojsonschema |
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

<!-- speed tables end -->
