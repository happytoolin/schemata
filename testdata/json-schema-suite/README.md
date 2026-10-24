# JSON Schema test fixtures

Unmodified required draft 2020-12 files from [JSON-Schema-Test-Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests/draft2020-12), commit `89e83a74014617ffbe79a56d83d14d054cd11417`. The `optional` directory has only the two regex files, `ecmascript-regex.json` and `non-bmp-regex.json`. The MIT license is in LICENSE.

`unsupported.json` is Velo's file. It maps each group that Velo does not compile to the compile error. `TestJSONSchemaSuite` requires these exact errors, and requires every other group to pass all instance tests in all result modes. Run `go test -run TestJSONSchemaSuite -update-suite` to rewrite `unsupported.json` and the results table in `docs/json-schema.md`.

`TestJSONSchemaRegexSuite` requires every group of the two optional regex files to compile and to pass all instance tests.
