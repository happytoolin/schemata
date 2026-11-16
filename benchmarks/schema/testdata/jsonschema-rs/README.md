# Canonical suite of jsonschema-rs

`canonical-suite.tar.gz` holds the `crates/jsonschema/tests/canonical-suite` directory of [jsonschema-rs](https://github.com/Stranger6667/jsonschema) at commit `377bc9ae74d8c5b76f41c1df1ce284bf34ad333b` (27 October 2026). The license is in LICENSE, a copy of the MIT license of jsonschema-rs.

Each case has one schema, or several schemas with the same meaning, and the canonical form that jsonschema-rs gives for them. A test is a value with or without an expected result. `TestForeignSuites` makes 1,570 groups with 5,300 tests from the cases with tests, and checks two things for each test value:

- Schemata gives the expected result, when the test has one. 4,671 tests have one.
- Schemata gives the same result for the schema and for its canonical form. When the case has `expected_arbitrary_precision`, that is the canonical form, because Schemata keeps all digits of a number.

The draft comes from the `draft` member of the case, with 2020-12 as the default. Formats are annotations, unless the case sets `validate_formats`. `foreignDifferences` lists each group where Schemata gives another result or rejects a schema, with the reason.

To write the archive again, run this in a clone of jsonschema-rs:

```sh
git archive --format=tar 377bc9ae74d8c5b76f41c1df1ce284bf34ad333b crates/jsonschema/tests/canonical-suite | gzip -9 -n > canonical-suite.tar.gz
```

The SHA-256 of the archive is `4280c6877758e213991c2d7963c109001608738da52e1b5cade94f52c74ecb32`.
