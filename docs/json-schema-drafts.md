# Other JSON Schema drafts

`schemata.Compile` also accepts schemas of drafts 2019-09, 7, 6, 4, and 3, and of the unreleased v1 as a preview. This page lists the differences from the 2020-12 rules in [JSON Schema](json-schema.md). Each draft compiles to the same internal schema nodes. Validation therefore uses the same code, the same result modes, and the same issue order for each draft. An issue uses the keyword of the schema as its rule, such as `additionalItems`. Drafts 2, 1, and 0 cause a compile error.

## Select the draft

`$schema` at the root of a document selects its dialect:

| Draft | `$schema` |
|---|---|
| 2020-12 | `https://json-schema.org/draft/2020-12/schema` |
| 2019-09 | `https://json-schema.org/draft/2019-09/schema` |
| 7 | `http://json-schema.org/draft-07/schema` |
| 6 | `http://json-schema.org/draft-06/schema` |
| 4 | `http://json-schema.org/draft-04/schema` |
| 3 | `http://json-schema.org/draft-03/schema` |
| v1, a preview | `https://json-schema.org/v1` or `https://json-schema.org/v1/2026` |

An empty fragment, as in `https://json-schema.org/draft/2019-09/schema#`, is allowed, except for v1. For drafts 7, 6, 4, and 3, the `https` form of the URI is also allowed, because many schemas use it. Another URI names a custom meta-schema. See [Meta-schemas and vocabularies](json-schema.md#meta-schemas-and-vocabularies).

A document without `$schema` uses `CompileOptions.DefaultDialect`. The empty string means 2020-12. The option applies to the root, to each document that the Loader returns, and to each custom meta-schema without `$schema`. Another URI than the URIs in the table causes a compile error.

```go
schema, err := schemata.CompileOptions{
	DefaultDialect: "https://json-schema.org/draft/2019-09/schema",
}.Compile([]byte(`{"items": [{"type": "integer"}], "additionalItems": false}`))
```

Each document keeps its own draft. A `$ref` from a 2020-12 document can refer to a 2019-09 document, and the reverse. Each keyword then has the meaning of the draft of its own document. In one document, an embedded resource must use the dialect of the document root, as in 2020-12.

A custom meta-schema has the draft of its own `$schema`. Its `$vocabulary` can name the vocabularies of that draft. Other vocabularies are unknown.

## v1 preview

v1 is the next JSON Schema release after 2020-12. Its specification is not released yet, and its rules can still change. Schemata follows the specification text at [json-schema-spec commit `ce9738c`](https://github.com/json-schema-org/json-schema-spec/tree/ce9738c9064662ec791fcb13f56b5cab5b3bc450/specs) and the v1 files of the test suite at commit `89e83a7`. v1 therefore needs `CompileOptions.PreviewV1`:

```go
schema, err := schemata.CompileOptions{PreviewV1: true}.Compile([]byte(`{
	"$schema": "https://json-schema.org/v1",
	"format": "email"
}`))
```

Without the option, a v1 `$schema`, a v1 `DefaultDialect`, or a reference to the v1 meta-schema causes a compile error. Until the v1 release, the v1 results of Schemata can change in any version.

v1 has the 2020-12 keywords, with these differences:

| Keyword | Behavior |
|---|---|
| `x-` keywords | A keyword that starts with `x-` is an annotation. Its value can be any JSON value. |
| Unknown keywords | A compile error, as v1 requires. `IgnoreUnknown` still ignores them, but not a keyword that starts with `$`, because v1 reserves these keywords. |
| `$vocabulary`, `definitions`, `dependencies` | Unknown keywords. v1 has no vocabularies. |
| `format` | An assertion, also without `AssertFormat`. An unknown format name causes a compile error, also with `IgnoreUnknown`. The format names are the names of 2020-12. |
| `format: "date-time"` | An RFC 9557 date-time: an RFC 3339 date-time, then an optional time zone and suffix tags in brackets, as in `2022-07-08T00:14:07Z[Europe/London][u-ca=chinese]`. A part of a time zone name has at most 14 characters, as the time zone database and the v1 tests require. A leap second must be at 23:59:60 UTC. Schemata does not compare the date with the published leap seconds. |
| `format: "time"` | A leap second is not allowed, because a time without a date cannot identify one. |
| `$dynamicRef` | The name of a `$dynamicAnchor`, such as `"item"`. Schemata also accepts `"#item"`, which the v1 tests use. It refers to the `$dynamicAnchor` of that name in the outermost resource of the dynamic scope. It needs no matching `$dynamicAnchor` in its own resource. When no resource of the dynamic scope has the anchor, it causes a compile error. |
| `$dynamicAnchor` | Not a URI fragment. A `$ref` cannot refer to it, and an `$anchor` can have the same name. |
| Anchor names | XML NCNames, so they can have non-ASCII letters, as in `größe`. |
| `$id`, `$ref` | IRI references. Schemata changes a non-ASCII character to its percent-encoded UTF-8 form. `$id` cannot have a fragment, also not an empty one. |
| `$schema` | It cannot have a fragment, also not an empty one. It is allowed only at the root of a resource. |
| `minContains`, `maxContains` | They change the `contains` result. A count outside the range reports `contains` one time, at the array path. |
| `contentEncoding`, `contentMediaType`, `contentSchema` | Annotations. With `AssertContent`, `ValidateContent` gives their result, as for 2019-09 and 2020-12. |

Schemata embeds the v1 meta-schema. A reference to `https://json-schema.org/v1` or `https://json-schema.org/v1/2026` works without a Loader. Both URIs identify the same meta-schema, because `https://json-schema.org/v1` identifies the latest release of v1. A custom meta-schema can use the v1 dialect.

The specification and the v1 tests are different in some places:

- The v1 tests write `$dynamicRef` with `#`, but the specification writes only the name. Schemata accepts the two forms.
- `optional/format-annotation.json` expects `format` as an annotation. The specification says that a validator should assert `format`, so Schemata asserts it and leaves out this file.
- `optional/unknownKeyword.json`, `optional/refOfUnknownKeyword.json`, and `optional/dependencies-compatibility.json` use unknown keywords, which the specification tells a validator to refuse. The v1 optional run therefore has no `IgnoreUnknown`, and Schemata rejects these groups.
- RFC 9557 does not limit a part of a time zone name. The v1 tests limit it to 14 characters, and Schemata follows the tests.

## Draft 2019-09

Draft 2019-09 has the 2020-12 keywords, with these differences:

| Keyword | Behavior |
|---|---|
| `$recursiveRef` | The value must be `"#"`. The specification defines no other value. It works as `"$ref": "#"`. When the root of the target resource has `"$recursiveAnchor": true`, the target is the outermost resource in the dynamic scope that has `"$recursiveAnchor": true`. `$recursiveRef` and `$ref` in the same schema cause a compile error. |
| `$recursiveAnchor` | A boolean. `true` is allowed only at the root of a resource: a document root or a schema with `$id`. `false` has no effect. |
| `items` | A schema applies to every item. A nonempty array of schemas applies to the items by position, as `prefixItems` does in 2020-12. |
| `additionalItems` | One schema for each item after the array form of `items`. When `items` is absent or is a schema, `additionalItems` has no effect, but it must be a supported schema. `false` reports `additionalItems` at the item path. |
| `contains` | It evaluates no items for `unevaluatedItems`. The 2019-09 specification gives `unevaluatedItems` only the results of `items`, `additionalItems`, `unevaluatedItems`, and the schemas that apply to the same value. |
| `$anchor` | The name starts with a letter. The other characters are letters, digits, `-`, `_`, `:`, and `.`. |
| `prefixItems`, `$dynamicRef`, `$dynamicAnchor` | Unknown keywords. They cause a compile error, unless `IgnoreUnknown` is true. |
| `definitions`, `dependencies` | The 2019-09 meta-schema keeps them from draft 7, as the 2020-12 meta-schema does. They work as in 2020-12. |
| `format` | The same 19 format names as in 2020-12. |

The 2019-09 vocabularies are `https://json-schema.org/draft/2019-09/vocab/` followed by `core`, `applicator`, `validation`, `meta-data`, `format`, or `content`. The applicator vocabulary also has `unevaluatedItems` and `unevaluatedProperties`. The format vocabulary works by its value, as the 2019-09 specification says. With `true`, `format` is an assertion. With `false`, `format` is an annotation, unless `AssertFormat` is true. The 2019-09 meta-schema has the format vocabulary with `false`.

Schemata embeds the 2019-09 meta-schema and its six vocabulary meta-schemas. A reference to `https://json-schema.org/draft/2019-09/schema` or to `https://json-schema.org/draft/2019-09/meta/<name>` works without a Loader. See [metaschema/README.md](../metaschema/README.md) for the origin of the copies.

## Draft 7

Draft 7 has no vocabularies. All of its keywords apply, and `$vocabulary` is an unknown keyword. The keywords have the 2020-12 meaning, with these differences:

| Keyword | Behavior |
|---|---|
| `$ref` | It ignores its sibling keywords, as draft 7 says. Schemata still compiles the sibling keywords, so an invalid sibling causes a compile error. A subschema below a sibling, such as in `definitions`, can still be the target of a reference. |
| `$id` | A URI reference without a fragment changes the base URI, as in 2020-12. A `$id` with only a fragment, as in `"#foo"`, names an anchor in the current resource, as `$anchor` does in 2020-12. The name starts with a letter. The other characters are letters, digits, `-`, `_`, `:`, and `.`. A `$id` next to `$ref` does not change the base URI. It must be a URI reference. |
| `definitions` | It works as `$defs`. |
| `dependencies` | An array of property names works as `dependentRequired`, with the rule `dependencies`. A schema works as `dependentSchemas`. |
| `items`, `additionalItems` | They work as in 2019-09. |
| `enum` | A nonempty array of unique values, as the draft 7 meta-schema requires. Another value causes a compile error. |
| `contentMediaType`, `contentEncoding` | Annotations. Draft 7 lets an implementation assert them, so with `AssertContent`, Schemata asserts them. A failure reports the keyword as its rule. The checks are those of [Content results](json-schema.md#content-results). `ValidateContent` gives no issues for them. |
| `format` | 17 format names: `date-time`, `date`, `time`, `email`, `idn-email`, `hostname`, `idn-hostname`, `ipv4`, `ipv6`, `uri`, `uri-reference`, `iri`, `iri-reference`, `uri-template`, `json-pointer`, `relative-json-pointer`, and `regex`. `duration` and `uuid` are unknown format names. |
| `$defs`, `$anchor`, `$dynamicRef`, `$dynamicAnchor`, `$recursiveRef`, `$recursiveAnchor`, `$vocabulary`, `prefixItems`, `dependentRequired`, `dependentSchemas`, `unevaluatedItems`, `unevaluatedProperties`, `minContains`, `maxContains`, `contentSchema`, `deprecated` | Unknown keywords. They cause a compile error, unless `IgnoreUnknown` is true. |

Schemata embeds the draft 7 meta-schema. A reference to `http://json-schema.org/draft-07/schema` works without a Loader. See [metaschema/README.md](../metaschema/README.md) for the origin of the copy.

## Draft 6

Draft 6 has the draft 7 rules, with these differences:

| Keyword | Behavior |
|---|---|
| `readOnly`, `writeOnly`, `contentMediaType`, `contentEncoding`, `if`, `then`, `else` | Unknown keywords. Draft 7 adds them. They cause a compile error, unless `IgnoreUnknown` is true. |
| `$comment` | An annotation, as in draft 7. Draft 7 adds it, but Schemata also accepts it in drafts 6 and 4, because it adds no assertion and many schemas of these drafts use it. |
| `format` | 10 format names: `date-time`, `email`, `hostname`, `ipv4`, `ipv6`, `uri`, `uri-reference`, `uri-template`, `json-pointer`, and `regex`. The draft 6 specification does not define `regex`, but the draft 6 meta-schema uses it for `pattern`. Schemata checks `regex` as in draft 7. |

Schemata embeds the draft 6 meta-schema. A reference to `http://json-schema.org/draft-06/schema` works without a Loader.

## Draft 4

Draft 4 has the draft 6 rules, with these differences:

| Keyword | Behavior |
|---|---|
| `id` | It works as `$id` in draft 6. `$id` is an unknown keyword. |
| `exclusiveMaximum`, `exclusiveMinimum` | A boolean. `true` makes `maximum` or `minimum` in the same schema exclusive. `maximum` or `minimum` must be in the same schema, as the draft 4 meta-schema requires. An issue uses the rule `maximum` or `minimum`. |
| `type` | `integer` accepts only a number without a fraction or exponent part, as the draft 4 core specification says. `1.0` and `1e2` are not integers. |
| `maxLength`, `minLength`, `maxItems`, `minItems`, `maxProperties`, `minProperties` | A number without a fraction or exponent part, as the draft 4 meta-schema requires. |
| `required`, the arrays of `dependencies` | Nonempty arrays, as the draft 4 meta-schema requires. |
| Boolean schemas | Only `additionalItems` and `additionalProperties` accept `true` or `false`. Each other schema must be an object, also the root. |
| `const`, `contains`, `propertyNames`, `examples` | Unknown keywords. Draft 6 adds them. They cause a compile error, unless `IgnoreUnknown` is true. |
| `format` | 7 format names: `date-time`, `email`, `hostname`, `ipv4`, `ipv6`, `uri`, and `regex`. The draft 4 meta-schema uses `regex` for `pattern`. |

Schemata embeds the draft 4 meta-schema. A reference to `http://json-schema.org/draft-04/schema` works without a Loader. The draft 4 meta-schema has no `$ref` property. `$ref` comes from JSON Reference, and it works as in draft 6.

## Draft 3

Draft 3 has the draft 4 rules, with these differences:

| Keyword | Behavior |
|---|---|
| `type` | A type name, or a nonempty array of unique type names and schemas. `"any"` is the name of each type. A value passes when it has one of the type names or satisfies one of the schemas. A schema in `type` evaluates properties and items for `unevaluatedProperties` and `unevaluatedItems` of a later draft only when it passes, as an `anyOf` branch does. |
| `disallow` | The opposite of `type`, with the same values. A value fails when it has one of the type names or satisfies one of the schemas. The schemas evaluate no properties or items, as `not` does. |
| `extends` | A schema or an array of schemas. It works as `allOf`. |
| `divisibleBy` | It works as `multipleOf`, with the rule `divisibleBy`. |
| `required` | A boolean. `true` in a schema of `properties` makes that property name required, with the rule `required`. Schemata reads it in the `properties` schema itself, also next to `$ref`, as the Python `jsonschema` library does. Elsewhere, such as at the root, in a `$ref` target, or in `additionalProperties`, `required` has no effect. |
| `dependencies` | A value can also be one property name. An empty array is allowed. |
| `items` | An empty array is allowed. `additionalItems` then applies to each item. |
| `definitions`, `$comment` | The draft 3 meta-schema does not define them. Schemata accepts them as in draft 4, because the test suite and many schemas use `definitions`. |
| `multipleOf`, `minProperties`, `maxProperties`, `allOf`, `anyOf`, `oneOf`, `not` | Unknown keywords. Draft 4 adds them. They cause a compile error, unless `IgnoreUnknown` is true. |
| `format` | 13 format names: `date-time`, `date`, `time`, `utc-millisec`, `regex`, `color`, `style`, `phone`, `uri`, `email`, `ip-address`, `ipv6`, and `host-name`. See the next table. |

The draft 3 formats have these checks:

| Format | Check |
|---|---|
| `time` | `hh:mm:ss`, with hours 00 to 23, minutes 00 to 59, and seconds 00 to 60. |
| `utc-millisec` | Each string passes. A format check applies only to strings, and the draft 3 specification defines `utc-millisec` for numbers. |
| `color` | A CSS 2.1 color: one of the 17 color keywords or the 28 system color keywords in any letter case, `#rgb`, `#rrggbb`, or `rgb()` with three integers or three percentages. |
| `ip-address`, `host-name` | The checks of `ipv4` and `hostname` in draft 4. |
| `date-time`, `date`, `regex`, `uri`, `email`, `ipv6` | The checks of the same names in 2020-12. |
| `style`, `phone` | No check. The draft 3 specification gives no exact grammar for them. With `AssertFormat`, they cause a compile error, unless `IgnoreUnknown` is true. Otherwise, they are annotations. |

Schemata embeds the draft 3 meta-schema. A reference to `http://json-schema.org/draft-03/schema` works without a Loader.

## Issue order

The [issue order](json-schema.md#issues-and-order) of 2020-12 applies, with these additions:

- Step 1 applies `$recursiveRef` as `$dynamicRef`.
- Step 3 gives an item its schema in the array form of `items`, or else the `additionalItems` schema. When `additionalItems` is `false`, each extra item reports `additionalItems` at the item path.
- In drafts 7, 6, 4, and 3, a schema with `$ref` applies only the `$ref` target.
- In v1, step 5 reports `contains` one time when the count of matching items is outside the range of `minContains` and `maxContains`.
- In draft 3, a `type` with schemas reports `type` when the value has none of its type names and satisfies none of its schemas. When the value has none of the type names, validation reads it again for each schema, until one passes.
- In draft 3, step 4 reports the properties with `"required": true` in name order, before the missing properties of `dependencies`. A string in `dependencies` works as an array with one name.
- In draft 3, step 6 applies the `extends` schemas as `allOf` schemas.
- In draft 3, step 9 checks `disallow` at the end. It reports `disallow` at the value path when the value has one of its type names or satisfies one of its schemas. Its schemas add no issues of their own.
- In draft 7 with `AssertContent`, step 2 checks `contentEncoding` and then `contentMediaType`, after `enum` and before `format`. A failed `contentEncoding` stops `contentMediaType`.

## Deliberate rejections

Schemata never compiles a schema and then gives a wrong result. When the specification is unclear, Schemata rejects the schema at compile time:

- A `$recursiveRef` with another value than `"#"`. The specification defines only `"#"`.
- `"$recursiveAnchor": true` outside the root of a resource. Only the root can be the target of `"$recursiveRef": "#"`, and the specification does not say how such an anchor changes the dynamic scope.
- `$recursiveRef` together with `$ref` in one schema, as for `$dynamicRef`.
- In one document, an embedded resource with another dialect than the document root.
- In drafts 7, 6, 4, and 3, a `$id` or `id` with a fragment that is not a plain name, such as `"#/definitions/a"`, or a `$id` with a fragment and other URI parts, such as `"other.json#foo"`. These drafts define only the plain-name form.

## Official test suite results

Schemata runs the required, optional, and format files of each draft of the [JSON Schema Test Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests) at commit `89e83a7`. Each run gives the draft URI as `DefaultDialect`. The optional runs add `AssertContent` and `IgnoreUnknown`, and the format runs add `AssertFormat` and `IgnoreUnknown`. The v1 runs add `PreviewV1`. v1 asserts `format`, so its format files are in `v1/format` and run without more options. Its optional run adds only `AssertContent`. A test passes when Schemata compiles its schema and gives the expected result in all result modes. A test is rejected when Schemata does not compile its schema. The `unsupported.json` files in each draft directory of [the suite copy](../testdata/json-schema-suite) record the compile error of each rejected group. A compiled schema with a wrong result fails the tests.

### Draft 2019-09

| draft2019-09 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalItems.json` | 19 | 19 | 0 |
| `additionalProperties.json` | 21 | 21 | 0 |
| `allOf.json` | 30 | 30 | 0 |
| `anchor.json` | 8 | 8 | 0 |
| `anyOf.json` | 18 | 18 | 0 |
| `boolean_schema.json` | 18 | 18 | 0 |
| `const.json` | 54 | 54 | 0 |
| `contains.json` | 21 | 21 | 0 |
| `content.json` | 18 | 18 | 0 |
| `default.json` | 7 | 7 | 0 |
| `defs.json` | 2 | 2 | 0 |
| `dependentRequired.json` | 20 | 20 | 0 |
| `dependentSchemas.json` | 20 | 20 | 0 |
| `enum.json` | 53 | 53 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `format.json` | 114 | 114 | 0 |
| `if-then-else.json` | 30 | 30 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 28 | 28 | 0 |
| `maxContains.json` | 14 | 14 | 0 |
| `maxItems.json` | 6 | 6 | 0 |
| `maxLength.json` | 7 | 7 | 0 |
| `maxProperties.json` | 10 | 10 | 0 |
| `maximum.json` | 8 | 8 | 0 |
| `minContains.json` | 28 | 28 | 0 |
| `minItems.json` | 6 | 6 | 0 |
| `minLength.json` | 7 | 7 | 0 |
| `minProperties.json` | 10 | 10 | 0 |
| `minimum.json` | 11 | 11 | 0 |
| `multipleOf.json` | 11 | 11 | 0 |
| `not.json` | 40 | 40 | 0 |
| `oneOf.json` | 27 | 27 | 0 |
| `pattern.json` | 9 | 9 | 0 |
| `patternProperties.json` | 23 | 23 | 0 |
| `properties.json` | 28 | 28 | 0 |
| `propertyNames.json` | 22 | 22 | 0 |
| `recursiveRef.json` | 34 | 34 | 0 |
| `ref.json` | 81 | 81 | 0 |
| `refRemote.json` | 31 | 31 | 0 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `unevaluatedItems.json` | 56 | 56 | 0 |
| `unevaluatedProperties.json` | 129 | 129 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| `vocabulary.json` | 5 | 5 | 0 |
| **Total** | 1261 | 1261 | 0 |

| draft2019-09 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `anchor.json` | 4 | 4 | 0 |
| `bignum.json` | 9 | 9 | 0 |
| `cross-draft.json` | 3 | 3 | 0 |
| `dependencies-compatibility.json` | 36 | 36 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `id.json` | 3 | 3 | 0 |
| `no-schema.json` | 3 | 3 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `refOfUnknownKeyword.json` | 10 | 10 | 0 |
| `unknownKeyword.json` | 3 | 3 | 0 |
| **Total** | 158 | 158 | 0 |

| draft2019-09 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `date-time.json` | 47 | 47 | 0 |
| `date.json` | 81 | 81 | 0 |
| `duration.json` | 52 | 52 | 0 |
| `ecmascript-regex.json` | 12 | 12 | 0 |
| `email.json` | 71 | 71 | 0 |
| `hostname.json` | 66 | 66 | 0 |
| `idn-email.json` | 24 | 24 | 0 |
| `idn-hostname.json` | 101 | 101 | 0 |
| `ipv4.json` | 41 | 41 | 0 |
| `ipv6.json` | 51 | 51 | 0 |
| `iri-reference.json` | 21 | 21 | 0 |
| `iri.json` | 26 | 26 | 0 |
| `json-pointer.json` | 40 | 40 | 0 |
| `regex.json` | 18 | 18 | 0 |
| `relative-json-pointer.json` | 26 | 26 | 0 |
| `time.json` | 56 | 56 | 0 |
| `unknown.json` | 7 | 7 | 0 |
| `uri-reference.json` | 31 | 31 | 0 |
| `uri-template.json` | 48 | 48 | 0 |
| `uri.json` | 48 | 48 | 0 |
| `uuid.json` | 29 | 29 | 0 |
| **Total** | 896 | 896 | 0 |

### Draft 7

| draft7 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalItems.json` | 19 | 19 | 0 |
| `additionalProperties.json` | 16 | 16 | 0 |
| `allOf.json` | 30 | 30 | 0 |
| `anyOf.json` | 18 | 18 | 0 |
| `boolean_schema.json` | 18 | 18 | 0 |
| `const.json` | 54 | 54 | 0 |
| `contains.json` | 21 | 21 | 0 |
| `default.json` | 7 | 7 | 0 |
| `definitions.json` | 2 | 2 | 0 |
| `dependencies.json` | 36 | 36 | 0 |
| `enum.json` | 47 | 47 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `format.json` | 102 | 102 | 0 |
| `if-then-else.json` | 30 | 30 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 28 | 28 | 0 |
| `maxItems.json` | 6 | 6 | 0 |
| `maxLength.json` | 7 | 7 | 0 |
| `maxProperties.json` | 10 | 10 | 0 |
| `maximum.json` | 8 | 8 | 0 |
| `minItems.json` | 6 | 6 | 0 |
| `minLength.json` | 7 | 7 | 0 |
| `minProperties.json` | 10 | 10 | 0 |
| `minimum.json` | 11 | 11 | 0 |
| `multipleOf.json` | 11 | 11 | 0 |
| `not.json` | 38 | 38 | 0 |
| `oneOf.json` | 27 | 27 | 0 |
| `pattern.json` | 9 | 9 | 0 |
| `patternProperties.json` | 23 | 23 | 0 |
| `properties.json` | 28 | 28 | 0 |
| `propertyNames.json` | 22 | 22 | 0 |
| `ref.json` | 78 | 78 | 0 |
| `refRemote.json` | 23 | 23 | 0 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| **Total** | 929 | 929 | 0 |

| draft7 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `bignum.json` | 9 | 9 | 0 |
| `content.json` | 10 | 10 | 0 |
| `cross-draft.json` | 2 | 2 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `id.json` | 7 | 7 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `unknownKeyword.json` | 3 | 3 | 0 |
| **Total** | 118 | 118 | 0 |

| draft7 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `date-time.json` | 47 | 47 | 0 |
| `date.json` | 81 | 81 | 0 |
| `ecmascript-regex.json` | 12 | 12 | 0 |
| `email.json` | 71 | 71 | 0 |
| `hostname.json` | 66 | 66 | 0 |
| `idn-email.json` | 24 | 24 | 0 |
| `idn-hostname.json` | 101 | 101 | 0 |
| `ipv4.json` | 41 | 41 | 0 |
| `ipv6.json` | 51 | 51 | 0 |
| `iri-reference.json` | 21 | 21 | 0 |
| `iri.json` | 26 | 26 | 0 |
| `json-pointer.json` | 40 | 40 | 0 |
| `regex.json` | 18 | 18 | 0 |
| `relative-json-pointer.json` | 26 | 26 | 0 |
| `time.json` | 56 | 56 | 0 |
| `unknown.json` | 7 | 7 | 0 |
| `uri-reference.json` | 31 | 31 | 0 |
| `uri-template.json` | 48 | 48 | 0 |
| `uri.json` | 48 | 48 | 0 |
| **Total** | 815 | 815 | 0 |

### Draft 6

| draft6 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalItems.json` | 19 | 19 | 0 |
| `additionalProperties.json` | 16 | 16 | 0 |
| `allOf.json` | 30 | 30 | 0 |
| `anyOf.json` | 18 | 18 | 0 |
| `boolean_schema.json` | 18 | 18 | 0 |
| `const.json` | 54 | 54 | 0 |
| `contains.json` | 19 | 19 | 0 |
| `default.json` | 7 | 7 | 0 |
| `definitions.json` | 2 | 2 | 0 |
| `dependencies.json` | 36 | 36 | 0 |
| `enum.json` | 47 | 47 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `format.json` | 54 | 54 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 28 | 28 | 0 |
| `maxItems.json` | 6 | 6 | 0 |
| `maxLength.json` | 7 | 7 | 0 |
| `maxProperties.json` | 10 | 10 | 0 |
| `maximum.json` | 8 | 8 | 0 |
| `minItems.json` | 6 | 6 | 0 |
| `minLength.json` | 7 | 7 | 0 |
| `minProperties.json` | 10 | 10 | 0 |
| `minimum.json` | 11 | 11 | 0 |
| `multipleOf.json` | 11 | 11 | 0 |
| `not.json` | 38 | 38 | 0 |
| `oneOf.json` | 27 | 27 | 0 |
| `pattern.json` | 9 | 9 | 0 |
| `patternProperties.json` | 23 | 23 | 0 |
| `properties.json` | 28 | 28 | 0 |
| `propertyNames.json` | 22 | 22 | 0 |
| `ref.json` | 70 | 70 | 0 |
| `refRemote.json` | 23 | 23 | 0 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| **Total** | 841 | 841 | 0 |

| draft6 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `bignum.json` | 9 | 9 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `id.json` | 7 | 7 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `unknownKeyword.json` | 3 | 3 | 0 |
| **Total** | 106 | 106 | 0 |

| draft6 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `date-time.json` | 47 | 47 | 0 |
| `email.json` | 71 | 71 | 0 |
| `hostname.json` | 33 | 33 | 0 |
| `ipv4.json` | 41 | 41 | 0 |
| `ipv6.json` | 51 | 51 | 0 |
| `json-pointer.json` | 40 | 40 | 0 |
| `unknown.json` | 7 | 7 | 0 |
| `uri-reference.json` | 31 | 31 | 0 |
| `uri-template.json` | 48 | 48 | 0 |
| `uri.json` | 48 | 48 | 0 |
| **Total** | 417 | 417 | 0 |

### Draft 4

| draft4 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalItems.json` | 17 | 17 | 0 |
| `additionalProperties.json` | 16 | 16 | 0 |
| `allOf.json` | 27 | 27 | 0 |
| `anyOf.json` | 15 | 15 | 0 |
| `default.json` | 7 | 7 | 0 |
| `definitions.json` | 2 | 2 | 0 |
| `dependencies.json` | 29 | 29 | 0 |
| `enum.json` | 49 | 49 | 0 |
| `format.json` | 36 | 36 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 21 | 21 | 0 |
| `maxItems.json` | 4 | 4 | 0 |
| `maxLength.json` | 5 | 5 | 0 |
| `maxProperties.json` | 8 | 8 | 0 |
| `maximum.json` | 14 | 14 | 0 |
| `minItems.json` | 4 | 4 | 0 |
| `minLength.json` | 5 | 5 | 0 |
| `minProperties.json` | 8 | 8 | 0 |
| `minimum.json` | 17 | 17 | 0 |
| `multipleOf.json` | 11 | 11 | 0 |
| `not.json` | 20 | 20 | 0 |
| `oneOf.json` | 23 | 23 | 0 |
| `pattern.json` | 9 | 9 | 0 |
| `patternProperties.json` | 18 | 18 | 0 |
| `properties.json` | 24 | 24 | 0 |
| `ref.json` | 45 | 45 | 0 |
| `refRemote.json` | 17 | 17 | 0 |
| `required.json` | 17 | 17 | 0 |
| `type.json` | 79 | 79 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| **Total** | 618 | 618 | 0 |

| draft4 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `bignum.json` | 9 | 9 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `id.json` | 3 | 3 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `zeroTerminatedFloats.json` | 1 | 1 | 0 |
| **Total** | 100 | 100 | 0 |

| draft4 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `date-time.json` | 43 | 43 | 0 |
| `email.json` | 71 | 71 | 0 |
| `hostname.json` | 33 | 33 | 0 |
| `ipv4.json` | 41 | 41 | 0 |
| `ipv6.json` | 51 | 51 | 0 |
| `unknown.json` | 7 | 7 | 0 |
| `uri.json` | 48 | 48 | 0 |
| **Total** | 294 | 294 | 0 |

### Draft 3

| draft3 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalItems.json` | 14 | 14 | 0 |
| `additionalProperties.json` | 16 | 16 | 0 |
| `default.json` | 7 | 7 | 0 |
| `dependencies.json` | 18 | 18 | 0 |
| `disallow.json` | 9 | 9 | 0 |
| `divisibleBy.json` | 9 | 9 | 0 |
| `enum.json` | 18 | 18 | 0 |
| `extends.json` | 10 | 10 | 0 |
| `format.json` | 60 | 60 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 7 | 7 | 0 |
| `maxItems.json` | 4 | 4 | 0 |
| `maxLength.json` | 5 | 5 | 0 |
| `maximum.json` | 14 | 14 | 0 |
| `minItems.json` | 4 | 4 | 0 |
| `minLength.json` | 5 | 5 | 0 |
| `minimum.json` | 13 | 13 | 0 |
| `pattern.json` | 9 | 9 | 0 |
| `patternProperties.json` | 17 | 17 | 0 |
| `properties.json` | 15 | 15 | 0 |
| `ref.json` | 27 | 27 | 0 |
| `refRemote.json` | 8 | 8 | 0 |
| `required.json` | 4 | 4 | 0 |
| `type.json` | 80 | 80 | 0 |
| `uniqueItems.json` | 62 | 62 | 0 |
| **Total** | 437 | 437 | 0 |

| draft3 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `bignum.json` | 9 | 9 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `zeroTerminatedFloats.json` | 1 | 1 | 0 |
| **Total** | 22 | 22 | 0 |

| draft3 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `color.json` | 6 | 6 | 0 |
| `date-time.json` | 21 | 21 | 0 |
| `date.json` | 33 | 33 | 0 |
| `ecmascript-regex.json` | 3 | 3 | 0 |
| `email.json` | 11 | 11 | 0 |
| `host-name.json` | 15 | 15 | 0 |
| `ip-address.json` | 3 | 3 | 0 |
| `ipv6.json` | 12 | 12 | 0 |
| `regex.json` | 12 | 12 | 0 |
| `time.json` | 3 | 3 | 0 |
| `uri.json` | 4 | 4 | 0 |
| **Total** | 123 | 123 | 0 |

### v1 preview

| v1 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalProperties.json` | 21 | 21 | 0 |
| `allOf.json` | 30 | 30 | 0 |
| `anchor.json` | 8 | 8 | 0 |
| `anyOf.json` | 18 | 18 | 0 |
| `boolean_schema.json` | 18 | 18 | 0 |
| `const.json` | 54 | 54 | 0 |
| `contains.json` | 25 | 25 | 0 |
| `content.json` | 18 | 18 | 0 |
| `default.json` | 7 | 7 | 0 |
| `dependentRequired.json` | 20 | 20 | 0 |
| `dependentSchemas.json` | 20 | 20 | 0 |
| `dynamicRef.json` | 27 | 27 | 0 |
| `enum.json` | 53 | 53 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `if-then-else.json` | 26 | 26 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 29 | 29 | 0 |
| `maxContains.json` | 14 | 14 | 0 |
| `maxItems.json` | 6 | 6 | 0 |
| `maxLength.json` | 7 | 7 | 0 |
| `maxProperties.json` | 10 | 10 | 0 |
| `maximum.json` | 8 | 8 | 0 |
| `minContains.json` | 28 | 28 | 0 |
| `minItems.json` | 6 | 6 | 0 |
| `minLength.json` | 7 | 7 | 0 |
| `minProperties.json` | 10 | 10 | 0 |
| `minimum.json` | 11 | 11 | 0 |
| `multipleOf.json` | 11 | 11 | 0 |
| `not.json` | 40 | 40 | 0 |
| `oneOf.json` | 27 | 27 | 0 |
| `pattern.json` | 12 | 12 | 0 |
| `patternProperties.json` | 26 | 26 | 0 |
| `prefixItems.json` | 11 | 11 | 0 |
| `properties.json` | 28 | 28 | 0 |
| `propertyNames.json` | 12 | 12 | 0 |
| `ref.json` | 79 | 79 | 0 |
| `refRemote.json` | 31 | 31 | 0 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `unevaluatedItems.json` | 71 | 71 | 0 |
| `unevaluatedProperties.json` | 129 | 129 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| **Total** | 1135 | 1135 | 0 |

| v1 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `anchor.json` | 4 | 4 | 0 |
| `bignum.json` | 9 | 9 | 0 |
| `dependencies-compatibility.json` | 36 | 0 | 36 |
| `dynamicRef.json` | 2 | 2 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `id.json` | 3 | 3 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `refOfUnknownKeyword.json` | 10 | 0 | 10 |
| `unknownKeyword.json` | 3 | 0 | 3 |
| **Total** | 154 | 105 | 49 |

| v1 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `date-time.json` | 63 | 63 | 0 |
| `date.json` | 81 | 81 | 0 |
| `duration.json` | 52 | 52 | 0 |
| `ecmascript-regex.json` | 12 | 12 | 0 |
| `email.json` | 71 | 71 | 0 |
| `hostname.json` | 66 | 66 | 0 |
| `idn-email.json` | 25 | 25 | 0 |
| `idn-hostname.json` | 101 | 101 | 0 |
| `ipv4.json` | 41 | 41 | 0 |
| `ipv6.json` | 51 | 51 | 0 |
| `iri-reference.json` | 21 | 21 | 0 |
| `iri.json` | 26 | 26 | 0 |
| `json-pointer.json` | 40 | 40 | 0 |
| `regex.json` | 18 | 18 | 0 |
| `relative-json-pointer.json` | 26 | 26 | 0 |
| `time.json` | 56 | 56 | 0 |
| `uri-reference.json` | 31 | 31 | 0 |
| `uri-template.json` | 48 | 48 | 0 |
| `uri.json` | 48 | 48 | 0 |
| `uuid.json` | 29 | 29 | 0 |
| **Total** | 906 | 906 | 0 |
