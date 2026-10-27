# JSONTestSuite parsing cases

`test_parsing.tar.gz` holds the `test_parsing` directory of [JSONTestSuite](https://github.com/nst/JSONTestSuite) at commit `1ef36fa01286573e846ac449e8683f8833c5b26a` (22 November 2024): 318 JSON texts. The license is in LICENSE, a copy of the MIT license of JSONTestSuite.

The first letter of each file name gives the expected result. A `y_` text must be accepted, an `n_` text must be rejected, and an `i_` text is left to the parser.

- `TestJSONTestSuite` in `benchmarks/schema` reads each text with JSON Schema schemas that read every value. `jsonTestSuiteAccepts` gives the Velo result of each `i_` text and of the two `y_` texts with duplicate names.
- `TestDecodeJSONTestSuite` in `benchmarks/validator` compares generated `DecodeJSON` with `encoding/json/v2` for each text, as a whole body and as a member value.

To write the archive again, run this in a clone of JSONTestSuite:

```sh
git archive --format=tar 1ef36fa01286573e846ac449e8683f8833c5b26a test_parsing | gzip -9 -n > test_parsing.tar.gz
```

The SHA-256 of the archive is `fa33c39243dd5f03b7f6a97e696f8033dfbfdf21ef126365e21cf10ab1afaf42`.
