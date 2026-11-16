# Tests of Ajv

`ajv-tests.tar.gz` holds files of [ajv-validator/ajv](https://github.com/ajv-validator/ajv) at commit `f177fe323420ccb23e1a79445fd470cbf80aee7c` (24 April 2026): the tests in `spec/tests`, four files of `spec/extras`, and the 10 remote documents in `spec/remotes`. The 50 test files have 99 groups. Some groups have more than one schema, so the test compiles 108 schemas and runs 303 tests. The archive leaves out `spec/extras/$data`, because `$data` is an Ajv extension. The license is in LICENSE, a copy of the MIT License of Ajv.

`TestForeignSuites` runs each schema with draft 7 as `DefaultDialect`, `IgnoreUnknown`, and `AssertFormat`. A schema that is a string names a remote document, so the test checks `{"$ref": <string>}`. The loader serves each remote document at its `$id`, or at `http://localhost:1234/<file>` when it has no `$id`. `foreignDifferences` lists each group where Schemata gives another result, with the reason.

To write the archive again, run this in a clone of ajv-validator/ajv:

```sh
git archive --format=tar f177fe323420ccb23e1a79445fd470cbf80aee7c -- spec/tests spec/extras/const.json spec/extras/contains.json spec/extras/exclusiveMaximum.json spec/extras/exclusiveMinimum.json spec/remotes | gzip -9 -n > ajv-tests.tar.gz
```

The SHA-256 of the archive is `89268e1f9df94d046950c2909fc148634c6179ed4ec473f648c19a045d486faa`.
