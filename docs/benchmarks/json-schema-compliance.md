# JSON Schema library compliance

Recorded 2026-10-26. This page compares Schemata with five Go JSON Schema libraries on the [official JSON Schema Test Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests) at commit `89e83a7`, with Go 1.27.1. The raw results are in [`json-schema-compliance.json`](json-schema-compliance.json).

![Official JSON Schema Test Suite: tests passed by library and draft](../images/json-schema-compliance-drafts.svg)

![Draft 2020-12: tests passed in each part of the official suite](../images/json-schema-compliance-2020-12.svg)

## Summary

- Schemata passes all 9,495 tests of drafts 2020-12, 2019-09, 7, 6, 4, and 3. This includes the optional and format tests.
- Schemata is the only library of the six that supports draft 3 and the v1 preview.
- Schemata and santhosh-tekuri/jsonschema pass all required tests of drafts 2020-12, 2019-09, 7, 6, and 4. kaptinlin/jsonschema passes all required tests of drafts 7, 6, and 4.
- The optional and format tests show most differences. In draft 2020-12, Schemata passes 2,360 of 2,360 tests. santhosh-tekuri/jsonschema passes 2,211, kaptinlin/jsonschema passes 2,183, and google/jsonschema-go passes 1,832.

## Libraries

| Library | Version | Release date | Drafts in this comparison |
|---|---|---|---|
| Schemata | This repository | Not released | 2020-12, 2019-09, 7, 6, 4, 3, v1 preview |
| [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) | v6.0.3 | 2026-08-06 | 2020-12, 2019-09, 7, 6, 4 |
| [kaptinlin/jsonschema](https://github.com/kaptinlin/jsonschema) | v0.9.9 | 2026-08-27 | 2020-12, 2019-09, 7, 6, 4 |
| [google/jsonschema-go](https://github.com/google/jsonschema-go) | v0.4.3 | 2026-04-27 | 2020-12, 7 |
| [xeipuuv/gojsonschema](https://github.com/xeipuuv/gojsonschema) | v1.2.0 | 2019-10-15 | 7, 6, 4 |
| [qri-io/jsonschema](https://github.com/qri-io/jsonschema) | v0.2.1 | 2021-03-29 | 2019-09 |

Each library runs only the drafts that its documentation names. The versions are pinned in [`benchmarks/schema/go.mod`](../../benchmarks/schema/go.mod).

## Method

`TestCompliance` in [`benchmarks/schema`](../../benchmarks/schema/compliance_test.go) runs each file of the [suite copy](../../testdata/json-schema-suite) for each draft of each library. These are the files of the Schemata suite tests. The `unsupported.json` files of Schemata are not suite files, so the comparison does not read them.

Each test has one of these results:

| Result | Meaning |
|---|---|
| Passed | The library compiles the schema and gives the expected result. |
| Failed | The library compiles the schema and gives the other result. |
| Rejected | The library returns an error for the schema or the instance. |
| Crashed | The library panics, stops the process, or gives no result in 30 seconds. |
| Unstable | The result changes between runs. An unstable test also counts as failed. |

- Each library, draft, and part of the suite runs in worker processes. When a worker stops, the test starts a new worker at the next schema group. Thus one crash stops only one group.
- Each job runs in 3 separate rounds of worker processes, and each worker runs each schema group 20 times. A test passes only when all 60 runs pass. Five full runs of the comparison gave the same results file.
- Each library uses the options that give its best result for each part of the suite. The settings table below lists them. A schema without `$schema` uses the draft of its directory.
- The libraries load the remote documents of the suite and the official meta-schemas from memory, through their loader or through an HTTP transport of the test. No request goes to the network.
- Schemata and kaptinlin/jsonschema get the instance bytes. santhosh-tekuri/jsonschema gets the instance from its own decoder, which keeps exact numbers. google/jsonschema-go and qri-io/jsonschema get the instance from `encoding/json`, as their documentation shows. xeipuuv/gojsonschema reads the bytes with `NewBytesLoader`.

## Main differences

These examples come from the results. The tables below list each file with a test that did not pass.

- santhosh-tekuri/jsonschema uses Go regular expressions. It rejects `\c` control escapes, and its `\s` does not match all ECMA-262 white space, such as U+00A0 and U+FEFF. It gives 134 wrong format results in draft 2020-12. For example, it accepts `P1Y2D` as a `duration`.
- kaptinlin/jsonschema checks `contentEncoding` and `contentMediaType` by default, but draft 2020-12 makes them annotations. It accepts every value for `"enum": []`. It gives 124 wrong format results in draft 2020-12.
- google/jsonschema-go does not check `format`, as its documentation says. Thus it fails 483 of the 896 format tests of draft 2020-12.
- xeipuuv/gojsonschema applies string formats to numbers. For example, it rejects `12` for `"format": "email"`. It rejects a decimal bound such as `"maxItems": 2.0`, which drafts 6 and 7 allow.
- qri-io/jsonschema panics for `"enum": []`. It fails tests of `unevaluatedProperties`, `unevaluatedItems`, `uniqueItems`, and `$ref`.
- Some results of xeipuuv/gojsonschema and qri-io/jsonschema change between runs. In drafts 7 and 6, the 3 tests of "$id inside an unknown keyword is not a real identifier" are unstable in xeipuuv/gojsonschema. In qri-io/jsonschema, one test of "order of evaluation: $id and $anchor and $ref" is unstable.
- In the v1 preview, Schemata rejects 49 optional tests that use unknown keywords. The v1 specification tells a validator to refuse unknown keywords. See [Other JSON Schema drafts](../json-schema-drafts.md#v1-preview).

## Limits

- The suite tests the rules of the specification. It does not test speed, issue messages, or output formats. For speed, see [the speed comparison](speed.md).
- The results apply to the pinned versions. Another version can give other results.
- The settings come from the documentation of each library. Another setting can change a result.
- [Bowtie](https://bowtie.report) runs the same suite with a harness from each project. This page uses one harness for all libraries.

## Run

Run the comparison from `benchmarks/schema`, and then write the charts and tables from the repository root:

```sh
(cd benchmarks/schema && go test -run '^TestCompliance$' -compliance="$PWD/../../docs/benchmarks/json-schema-compliance.json" .)
python3 scripts/json-schema-compliance.py
```

## Results

<!-- compliance tables start -->

### All tests by draft

Each cell gives the tests passed of all required, optional, and format tests of the draft.

| Library | Version | 2020-12 | 2019-09 | Draft 7 | Draft 6 | Draft 4 | Draft 3 | v1 preview |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| Schemata | this repository | 2,360 of 2,360 (100%) | 2,315 of 2,315 (100%) | 1,862 of 1,862 (100%) | 1,364 of 1,364 (100%) | 1,012 of 1,012 (100%) | 582 of 582 (100%) | 2,146 of 2,195 (97.7%) |
| santhosh-tekuri/jsonschema | v6.0.3 | 2,211 of 2,360 (93.6%) | 2,167 of 2,315 (93.6%) | 1,716 of 1,862 (92.1%) | 1,316 of 1,364 (96.4%) | 979 of 1,012 (96.7%) | not supported | not supported |
| kaptinlin/jsonschema | v0.9.9 | 2,183 of 2,360 (92.5%) | 2,155 of 2,315 (93.0%) | 1,724 of 1,862 (92.5%) | 1,317 of 1,364 (96.5%) | 980 of 1,012 (96.8%) | not supported | not supported |
| google/jsonschema-go | v0.4.3 | 1,832 of 2,360 (77.6%) | not supported | 1,398 of 1,862 (75.0%) | not supported | not supported | not supported | not supported |
| xeipuuv/gojsonschema | v1.2.0 | not supported | not supported | 1,614 of 1,862 (86.6%) | 1,254 of 1,364 (91.9%) | 945 of 1,012 (93.3%) | not supported | not supported |
| qri-io/jsonschema | v0.2.1 | not supported | 2,016 of 2,315 (87.0%) | not supported | not supported | not supported | not supported | not supported |

### Required tests

Failed includes the unstable tests.

| Library | Draft | Tests | Passed | Failed | Rejected | Crashed | Unstable |
|---|---|---:|---:|---:|---:|---:|---:|
| Schemata | 2020-12 | 1,302 | 1,302 | 0 | 0 | 0 | 0 |
| Schemata | 2019-09 | 1,261 | 1,261 | 0 | 0 | 0 | 0 |
| Schemata | Draft 7 | 929 | 929 | 0 | 0 | 0 | 0 |
| Schemata | Draft 6 | 841 | 841 | 0 | 0 | 0 | 0 |
| Schemata | Draft 4 | 618 | 618 | 0 | 0 | 0 | 0 |
| Schemata | Draft 3 | 437 | 437 | 0 | 0 | 0 | 0 |
| Schemata | v1 preview | 1,135 | 1,135 | 0 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | 2020-12 | 1,302 | 1,302 | 0 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | 2019-09 | 1,261 | 1,261 | 0 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 7 | 929 | 929 | 0 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 6 | 841 | 841 | 0 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 4 | 618 | 618 | 0 | 0 | 0 | 0 |
| kaptinlin/jsonschema | 2020-12 | 1,302 | 1,285 | 17 | 0 | 0 | 0 |
| kaptinlin/jsonschema | 2019-09 | 1,261 | 1,245 | 16 | 0 | 0 | 0 |
| kaptinlin/jsonschema | Draft 7 | 929 | 929 | 0 | 0 | 0 | 0 |
| kaptinlin/jsonschema | Draft 6 | 841 | 841 | 0 | 0 | 0 | 0 |
| kaptinlin/jsonschema | Draft 4 | 618 | 618 | 0 | 0 | 0 | 0 |
| google/jsonschema-go | 2020-12 | 1,302 | 1,299 | 3 | 0 | 0 | 0 |
| google/jsonschema-go | Draft 7 | 929 | 929 | 0 | 0 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 7 | 929 | 883 | 34 | 12 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 6 | 841 | 809 | 20 | 12 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 4 | 618 | 604 | 14 | 0 | 0 | 0 |
| qri-io/jsonschema | 2019-09 | 1,261 | 1,180 | 59 | 16 | 6 | 1 |

### Optional tests

| Library | Draft | Tests | Passed | Failed | Rejected | Crashed | Unstable |
|---|---|---:|---:|---:|---:|---:|---:|
| Schemata | 2020-12 | 162 | 162 | 0 | 0 | 0 | 0 |
| Schemata | 2019-09 | 158 | 158 | 0 | 0 | 0 | 0 |
| Schemata | Draft 7 | 118 | 118 | 0 | 0 | 0 | 0 |
| Schemata | Draft 6 | 106 | 106 | 0 | 0 | 0 | 0 |
| Schemata | Draft 4 | 100 | 100 | 0 | 0 | 0 | 0 |
| Schemata | Draft 3 | 22 | 22 | 0 | 0 | 0 | 0 |
| Schemata | v1 preview | 154 | 105 | 0 | 49 | 0 | 0 |
| santhosh-tekuri/jsonschema | 2020-12 | 162 | 147 | 11 | 4 | 0 | 0 |
| santhosh-tekuri/jsonschema | 2019-09 | 158 | 144 | 10 | 4 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 7 | 118 | 104 | 10 | 4 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 6 | 106 | 92 | 10 | 4 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 4 | 100 | 85 | 11 | 4 | 0 | 0 |
| kaptinlin/jsonschema | 2020-12 | 162 | 126 | 32 | 4 | 0 | 0 |
| kaptinlin/jsonschema | 2019-09 | 158 | 138 | 16 | 4 | 0 | 0 |
| kaptinlin/jsonschema | Draft 7 | 118 | 104 | 10 | 4 | 0 | 0 |
| kaptinlin/jsonschema | Draft 6 | 106 | 92 | 10 | 4 | 0 | 0 |
| kaptinlin/jsonschema | Draft 4 | 100 | 85 | 11 | 4 | 0 | 0 |
| google/jsonschema-go | 2020-12 | 162 | 120 | 28 | 14 | 0 | 0 |
| google/jsonschema-go | Draft 7 | 118 | 98 | 16 | 4 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 7 | 118 | 96 | 18 | 4 | 0 | 3 |
| xeipuuv/gojsonschema | Draft 6 | 106 | 89 | 13 | 4 | 0 | 3 |
| xeipuuv/gojsonschema | Draft 4 | 100 | 85 | 11 | 4 | 0 | 0 |
| qri-io/jsonschema | 2019-09 | 158 | 119 | 35 | 4 | 0 | 0 |

### Format tests

| Library | Draft | Tests | Passed | Failed | Rejected | Crashed | Unstable |
|---|---|---:|---:|---:|---:|---:|---:|
| Schemata | 2020-12 | 896 | 896 | 0 | 0 | 0 | 0 |
| Schemata | 2019-09 | 896 | 896 | 0 | 0 | 0 | 0 |
| Schemata | Draft 7 | 815 | 815 | 0 | 0 | 0 | 0 |
| Schemata | Draft 6 | 417 | 417 | 0 | 0 | 0 | 0 |
| Schemata | Draft 4 | 294 | 294 | 0 | 0 | 0 | 0 |
| Schemata | Draft 3 | 123 | 123 | 0 | 0 | 0 | 0 |
| Schemata | v1 preview | 906 | 906 | 0 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | 2020-12 | 896 | 762 | 134 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | 2019-09 | 896 | 762 | 134 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 7 | 815 | 683 | 132 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 6 | 417 | 383 | 34 | 0 | 0 | 0 |
| santhosh-tekuri/jsonschema | Draft 4 | 294 | 276 | 18 | 0 | 0 | 0 |
| kaptinlin/jsonschema | 2020-12 | 896 | 772 | 124 | 0 | 0 | 0 |
| kaptinlin/jsonschema | 2019-09 | 896 | 772 | 124 | 0 | 0 | 0 |
| kaptinlin/jsonschema | Draft 7 | 815 | 691 | 124 | 0 | 0 | 0 |
| kaptinlin/jsonschema | Draft 6 | 417 | 384 | 33 | 0 | 0 | 0 |
| kaptinlin/jsonschema | Draft 4 | 294 | 277 | 17 | 0 | 0 | 0 |
| google/jsonschema-go | 2020-12 | 896 | 413 | 483 | 0 | 0 | 0 |
| google/jsonschema-go | Draft 7 | 815 | 371 | 444 | 0 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 7 | 815 | 635 | 180 | 0 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 6 | 417 | 356 | 61 | 0 | 0 | 0 |
| xeipuuv/gojsonschema | Draft 4 | 294 | 256 | 38 | 0 | 0 | 0 |
| qri-io/jsonschema | 2019-09 | 896 | 717 | 179 | 0 | 0 | 0 |

### Files with a test that did not pass

| Library | Draft | Part | Files |
|---|---|---|---|
| Schemata | v1 preview | optional | `dependencies-compatibility.json` (36), `refOfUnknownKeyword.json` (10), `unknownKeyword.json` (3) |
| santhosh-tekuri/jsonschema | 2020-12 | optional | `ecmascript-regex.json` (14), `format-assertion.json` (1) |
| santhosh-tekuri/jsonschema | 2020-12 | format | `duration.json` (2), `ecmascript-regex.json` (9), `email.json` (6), `hostname.json` (24), `idn-email.json` (8), `idn-hostname.json` (58), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| santhosh-tekuri/jsonschema | 2019-09 | optional | `ecmascript-regex.json` (14) |
| santhosh-tekuri/jsonschema | 2019-09 | format | `duration.json` (2), `ecmascript-regex.json` (9), `email.json` (6), `hostname.json` (24), `idn-email.json` (8), `idn-hostname.json` (58), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| santhosh-tekuri/jsonschema | Draft 7 | optional | `ecmascript-regex.json` (14) |
| santhosh-tekuri/jsonschema | Draft 7 | format | `ecmascript-regex.json` (9), `email.json` (6), `hostname.json` (24), `idn-email.json` (8), `idn-hostname.json` (58), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| santhosh-tekuri/jsonschema | Draft 6 | optional | `ecmascript-regex.json` (14) |
| santhosh-tekuri/jsonschema | Draft 6 | format | `email.json` (6), `hostname.json` (1), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| santhosh-tekuri/jsonschema | Draft 4 | optional | `ecmascript-regex.json` (14), `zeroTerminatedFloats.json` (1) |
| santhosh-tekuri/jsonschema | Draft 4 | format | `email.json` (6), `hostname.json` (1), `ipv4.json` (1), `uri.json` (10) |
| kaptinlin/jsonschema | 2020-12 | required | `content.json` (9), `dynamicRef.json` (1), `enum.json` (6), `vocabulary.json` (1) |
| kaptinlin/jsonschema | 2020-12 | optional | `cross-draft.json` (1), `dependencies-compatibility.json` (14), `ecmascript-regex.json` (14), `format-assertion.json` (2), `refOfUnknownKeyword.json` (5) |
| kaptinlin/jsonschema | 2020-12 | format | `ecmascript-regex.json` (9), `email.json` (5), `hostname.json` (24), `idn-email.json` (16), `idn-hostname.json` (43), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| kaptinlin/jsonschema | 2019-09 | required | `content.json` (9), `enum.json` (6), `vocabulary.json` (1) |
| kaptinlin/jsonschema | 2019-09 | optional | `cross-draft.json` (1), `ecmascript-regex.json` (14), `refOfUnknownKeyword.json` (5) |
| kaptinlin/jsonschema | 2019-09 | format | `ecmascript-regex.json` (9), `email.json` (5), `hostname.json` (24), `idn-email.json` (16), `idn-hostname.json` (43), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| kaptinlin/jsonschema | Draft 7 | optional | `ecmascript-regex.json` (14) |
| kaptinlin/jsonschema | Draft 7 | format | `ecmascript-regex.json` (9), `email.json` (5), `hostname.json` (24), `idn-email.json` (16), `idn-hostname.json` (43), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| kaptinlin/jsonschema | Draft 6 | optional | `ecmascript-regex.json` (14) |
| kaptinlin/jsonschema | Draft 6 | format | `email.json` (5), `hostname.json` (1), `ipv4.json` (1), `uri-reference.json` (4), `uri-template.json` (12), `uri.json` (10) |
| kaptinlin/jsonschema | Draft 4 | optional | `ecmascript-regex.json` (14), `zeroTerminatedFloats.json` (1) |
| kaptinlin/jsonschema | Draft 4 | format | `email.json` (5), `hostname.json` (1), `ipv4.json` (1), `uri.json` (10) |
| google/jsonschema-go | 2020-12 | required | `vocabulary.json` (3) |
| google/jsonschema-go | 2020-12 | optional | `cross-draft.json` (1), `dependencies-compatibility.json` (14), `ecmascript-regex.json` (14), `float-overflow.json` (1), `format-assertion.json` (2), `refOfUnknownKeyword.json` (10) |
| google/jsonschema-go | 2020-12 | format | `date-time.json` (30), `date.json` (58), `duration.json` (25), `ecmascript-regex.json` (6), `email.json` (44), `hostname.json` (37), `idn-email.json` (8), `idn-hostname.json` (58), `ipv4.json` (30), `ipv6.json` (28), `iri-reference.json` (7), `iri.json` (9), `json-pointer.json` (12), `regex.json` (6), `relative-json-pointer.json` (13), `time.json` (36), `uri-reference.json` (14), `uri-template.json` (21), `uri.json` (27), `uuid.json` (14) |
| google/jsonschema-go | Draft 7 | optional | `content.json` (4), `cross-draft.json` (1), `ecmascript-regex.json` (14), `float-overflow.json` (1) |
| google/jsonschema-go | Draft 7 | format | `date-time.json` (30), `date.json` (58), `ecmascript-regex.json` (6), `email.json` (44), `hostname.json` (37), `idn-email.json` (8), `idn-hostname.json` (58), `ipv4.json` (30), `ipv6.json` (28), `iri-reference.json` (7), `iri.json` (9), `json-pointer.json` (12), `regex.json` (6), `relative-json-pointer.json` (13), `time.json` (36), `uri-reference.json` (14), `uri-template.json` (21), `uri.json` (27) |
| xeipuuv/gojsonschema | Draft 7 | required | `format.json` (32), `maxItems.json` (2), `maxLength.json` (2), `maxProperties.json` (2), `minItems.json` (2), `minLength.json` (2), `minProperties.json` (2), `ref.json` (2) |
| xeipuuv/gojsonschema | Draft 7 | optional | `content.json` (4), `cross-draft.json` (1), `ecmascript-regex.json` (14), `unknownKeyword.json` (3) |
| xeipuuv/gojsonschema | Draft 7 | format | `date-time.json` (8), `date.json` (2), `ecmascript-regex.json` (9), `email.json` (13), `hostname.json` (25), `idn-email.json` (4), `idn-hostname.json` (58), `ipv4.json` (3), `ipv6.json` (2), `iri-reference.json` (2), `iri.json` (2), `json-pointer.json` (2), `regex.json` (2), `relative-json-pointer.json` (2), `time.json` (15), `uri-reference.json` (6), `uri-template.json` (14), `uri.json` (11) |
| xeipuuv/gojsonschema | Draft 6 | required | `format.json` (18), `maxItems.json` (2), `maxLength.json` (2), `maxProperties.json` (2), `minItems.json` (2), `minLength.json` (2), `minProperties.json` (2), `ref.json` (2) |
| xeipuuv/gojsonschema | Draft 6 | optional | `ecmascript-regex.json` (14), `unknownKeyword.json` (3) |
| xeipuuv/gojsonschema | Draft 6 | format | `date-time.json` (8), `email.json` (13), `hostname.json` (2), `ipv4.json` (3), `ipv6.json` (2), `json-pointer.json` (2), `uri-reference.json` (6), `uri-template.json` (14), `uri.json` (11) |
| xeipuuv/gojsonschema | Draft 4 | required | `format.json` (12), `ref.json` (2) |
| xeipuuv/gojsonschema | Draft 4 | optional | `ecmascript-regex.json` (14), `zeroTerminatedFloats.json` (1) |
| xeipuuv/gojsonschema | Draft 4 | format | `date-time.json` (7), `email.json` (13), `hostname.json` (2), `ipv4.json` (3), `ipv6.json` (2), `uri.json` (11) |
| qri-io/jsonschema | 2019-09 | required | `additionalItems.json` (1), `additionalProperties.json` (2), `anchor.json` (1), `enum.json` (6), `maxContains.json` (3), `maxItems.json` (2), `maxLength.json` (2), `maxProperties.json` (2), `minContains.json` (5), `minItems.json` (2), `minLength.json` (2), `minProperties.json` (2), `not.json` (1), `recursiveRef.json` (4), `ref.json` (7), `refRemote.json` (5), `unevaluatedItems.json` (6), `unevaluatedProperties.json` (15), `uniqueItems.json` (12), `vocabulary.json` (1) |
| qri-io/jsonschema | 2019-09 | optional | `anchor.json` (1), `bignum.json` (2), `cross-draft.json` (2), `dependencies-compatibility.json` (14), `ecmascript-regex.json` (14), `float-overflow.json` (1), `refOfUnknownKeyword.json` (5) |
| qri-io/jsonschema | 2019-09 | format | `date-time.json` (5), `duration.json` (25), `ecmascript-regex.json` (9), `email.json` (11), `hostname.json` (23), `idn-email.json` (2), `idn-hostname.json` (47), `ipv4.json` (1), `relative-json-pointer.json` (4), `time.json` (9), `uri-reference.json` (4), `uri-template.json` (15), `uri.json` (10), `uuid.json` (14) |

### Settings

| Library | Required | Optional | Format |
|---|---|---|---|
| Schemata | DefaultDialect and Loader. v1 adds PreviewV1. | Adds AssertContent and IgnoreUnknown. v1 adds only AssertContent. | Adds AssertFormat and IgnoreUnknown. v1 asserts format without options. |
| santhosh-tekuri/jsonschema | DefaultDraft and UseLoader. | Adds AssertContent. | Adds AssertFormat. |
| kaptinlin/jsonschema | SetDefaultDialect and RegisterLoader. ValidateJSON gets the instance bytes. | The same options. | Adds SetAssertFormat(true). |
| google/jsonschema-go | The draft URI as $schema when the schema has none, and ResolveOptions.Loader. encoding/json decodes the schema and the instance. | The same options. | The same options. The library has no format assertion. |
| xeipuuv/gojsonschema | SchemaLoader.Draft. It loads remote documents over HTTP, which the test serves from memory. | The same options. | The same options. The library always asserts format. |
| qri-io/jsonschema | Default options. It loads remote documents over HTTP, which the test serves from memory. encoding/json decodes the schema and the instance. | The same options. | The same options. The library always asserts format. |

<!-- compliance tables end -->
