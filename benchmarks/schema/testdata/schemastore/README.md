# Schemas and tests of SchemaStore

`schemastore.tar.gz` holds files of [SchemaStore/schemastore](https://github.com/SchemaStore/schemastore) at commit `ec65ccfaf73865c3da2f6285db020034531daaf2` (27 October 2026). It has 36 schemas of tools in wide use from `src/schemas/json`, their test files in `src/test` and `src/negative_test`, and 7 schemas that they refer to. Of the 611 test files, 367 must be valid and 244 must be invalid. The license is in LICENSE, a copy of the Apache License 2.0 of SchemaStore, and NOTICE.

The 36 schemas are `package`, `tsconfig`, `jsconfig`, `eslintrc`, `prettierrc`, `babelrc`, `stylelintrc`, `commitlintrc`, `jest`, `nodemon`, `nest-cli`, `github-action`, `github-funding`, `dependabot-2.0`, `chrome-manifest`, `web-manifest`, `webextension`, `appsettings`, `launchsettings`, `global`, `tslint`, `travis`, `kustomization`, `codecov`, `chart`, `helmfile`, `bower`, `claude-code-settings`, `pre-commit-config`, `now`, `netlify`, `size-limit`, `ava`, `jshintrc`, `huskyrc`, and `semantic-release`. All of them use draft 7.

SchemaStore checks its tests with Ajv and `ajv-formats`. Ajv makes the unknown keywords and formats of each schema annotations. `TestSchemaStore` gives Schemata the same behavior with `IgnoreUnknown` and `AssertFormat`. The `$schema` of each schema selects its dialect. The loader serves each schema at `https://json.schemastore.org/<name>`, at `https://www.schemastore.org/<name>`, and at its `$id`. `schemaStoreDifferences` lists each file where Schemata gives another result, with the reason.

To write the archive again, run this in a clone of SchemaStore/schemastore:

```sh
c=ec65ccfaf73865c3da2f6285db020034531daaf2
names='package|tsconfig|jsconfig|eslintrc|prettierrc|babelrc|stylelintrc|commitlintrc|jest|nodemon|nest-cli|github-action|github-funding|dependabot-2\.0|chrome-manifest|web-manifest|webextension|appsettings|launchsettings|global|tslint|travis|kustomization|codecov|chart|helmfile|bower|claude-code-settings|pre-commit-config|now|netlify|size-limit|ava|jshintrc|huskyrc|semantic-release'
deps='base|jscpd|madge|npm-badges|partial-eslint-plugins|pre-commit-hooks|quikrun'
git ls-tree -r --name-only $c src | grep -E "^src/(test|negative_test)/($names)/.*\.json\$|^src/schemas/json/($names|$deps)\.json\$" | tr '\n' '\0' | xargs -0 git archive --format=tar $c -- | gzip -9 -n > schemastore.tar.gz
```

The SHA-256 of the archive is `81282e1af11d90246f8043bd5454483f5e7520546c0de3ca3d7f5045618068da`.
