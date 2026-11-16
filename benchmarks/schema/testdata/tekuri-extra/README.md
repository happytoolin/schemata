# Extra-Test-Suite of santhosh-tekuri/jsonschema

`Extra-Test-Suite.tar.gz` holds the `testdata/Extra-Test-Suite` directory of [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) at commit `953da5c24faa9d5332f0a2b9017d4aece83adcf1` (18 October 2026). It has 29 schema groups with 117 tests, in the layout of the official JSON Schema Test Suite, and its remote documents. The license is in LICENSE, a copy of the Apache License 2.0 of santhosh-tekuri/jsonschema.

`TestForeignSuites` runs each group with the draft of its directory, `IgnoreUnknown`, and `AssertFormat` or `AssertContent` for the files in `optional`. `foreignDifferences` lists each group where Schemata gives another result, with the reason.

To write the archive again, run this in a clone of santhosh-tekuri/jsonschema:

```sh
git archive --format=tar 953da5c24faa9d5332f0a2b9017d4aece83adcf1 testdata/Extra-Test-Suite | gzip -9 -n > Extra-Test-Suite.tar.gz
```

The SHA-256 of the archive is `a4b17aa0d1d176217d857da8e56a272717e35cb95fdeb5fa63dd584446185d97`.
