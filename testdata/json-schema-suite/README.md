# JSON Schema test fixtures

Unmodified draft 2020-12 files from [JSON-Schema-Test-Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests/draft2020-12), commit `89e83a74014617ffbe79a56d83d14d054cd11417`. This directory has all required files. The `optional` directory has the two regex files, `ecmascript-regex.json` and `non-bmp-regex.json`, and all files of `optional/format`. The MIT license is in LICENSE.

`unsupported.json` and `optional/format-unsupported.json` are Velo's files. Each maps each group that Velo does not compile to the compile error. `TestJSONSchemaSuite` runs the required files, and `TestJSONSchemaFormatSuite` runs the `optional/format` files with `CompileOptions.AssertFormat`. Each test requires the recorded errors exactly, and requires every other group to pass all instance tests in all result modes. Run `go test -run 'TestJSONSchema.*Suite' -update-suite` to rewrite both files and the results tables in `docs/json-schema.md`.

`TestJSONSchemaRegexSuite` requires every group of the two optional regex files to compile and to pass all instance tests.
