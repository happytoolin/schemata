# JSON Schema

`schemata.Compile` accepts JSON Schema 2020-12. This page lists the keywords, references, number handling, and issue order. Schemata passes every required test of the [official test suite](#official-test-suite). By default, compilation rejects unknown keywords. Schemata also accepts schemas of drafts 2019-09, 7, 6, 4, and 3, and of the unreleased v1 as a preview. See [Other JSON Schema drafts](json-schema-drafts.md) for the differences.

## Keywords

Schemata supports these keywords of JSON Schema 2020-12. Another keyword causes a compile error, unless `IgnoreUnknown` is true. See [Unknown keywords](#unknown-keywords).

| Keyword | Supported behavior |
|---|---|
| `$defs` | Named schemas for reuse. Every definition is checked at compile time, including unused definitions. |
| `$ref` | A URI reference to a schema, such as `#/$defs/address`, `#name`, or `item.json`. The target can be in another document that a Loader returns. See [Remote documents](#remote-documents). JSON Pointer fragments can use percent escapes. References can target any schema location, such as the root, a `$defs` entry, or an `allOf` entry. Sibling assertions also apply. |
| `$schema` | The dialect of the document: the 2020-12 meta-schema, the meta-schema of an [earlier draft](json-schema-drafts.md), or a custom meta-schema. See [Meta-schemas and vocabularies](#meta-schemas-and-vocabularies). |
| `$vocabulary` | An object of vocabulary URIs and booleans, at the root of a resource. It has an effect only in a meta-schema. |
| `$id` | A URI reference without a fragment. It makes the schema a resource with that base URI. An empty fragment, as in `item.json#`, is allowed. |
| `$anchor` | A name that starts with a letter or underscore, followed by letters, digits, `-`, `.`, or `_`. `#name` refers to the schema in the same resource. |
| `$dynamicAnchor` | A name, as for `$anchor`. `#name` also refers to the schema. A `$dynamicRef` can rebind to it. See [Dynamic references](#dynamic-references). |
| `$dynamicRef` | A URI reference, as for `$ref`. It can rebind to a `$dynamicAnchor` in the dynamic scope. A schema cannot have both `$ref` and `$dynamicRef`. |
| Boolean schemas | `true` accepts any strict JSON value. `false` rejects every value. |
| `type` | `object`, `array`, `string`, `number`, `integer`, `boolean`, `null`; or a nonempty array of distinct type names. |
| `properties` | Named child schemas. Names compare after JSON decoding, with case preserved. |
| `patternProperties` | Child schemas keyed by regular expressions. A member whose name contains a match must satisfy the schema. One member can match more than one pattern and also a `properties` name. |
| `propertyNames` | One schema. Each member name, as a JSON string, must satisfy it. |
| `required` | Unique property names. Tests presence, including properties with null, false, zero, or empty values. |
| `dependentRequired` | An object of unique property name arrays. When a member with the key name is present, each name in its array must be present. |
| `additionalProperties` | One schema for each member with no `properties` name and no matching `patternProperties` pattern. `false` closes the object and reports `additionalProperties`. Defaults to `true`. |
| `prefixItems` | A nonempty array of schemas. The item at index i must satisfy schema i. |
| `items` | One schema for every array item after the `prefixItems` schemas, or for every item when `prefixItems` is absent. Boolean schemas are allowed. `false` with `prefixItems` limits the array length. |
| `contains` | One schema. At least one item must satisfy it. `minContains` and `maxContains` change the required count. |
| `minContains`, `maxContains` | Bounds on the number of items that satisfy `contains`. They have no effect without `contains`. `minContains: 0` accepts an array with no matching item. |
| `minimum`, `maximum` | Inclusive exact numeric bounds. |
| `exclusiveMinimum`, `exclusiveMaximum` | Exclusive exact numeric bounds. Values must be numbers. |
| `multipleOf` | A positive number. A number must be an integer multiple of it. The division is exact, so `0.0075` is a multiple of `0.0001`, and `1e308` is not a multiple of `0.123456789`. |
| `minLength`, `maxLength` | Unicode code-point counts after decoding escapes. |
| `pattern` | A regular expression. The string must contain a match. See [Regular expressions](#regular-expressions). |
| `minItems`, `maxItems` | Array lengths. |
| `uniqueItems` | Boolean. `true` rejects an array with two equal items. Equality is as described under `enum`. `false` has no effect. |
| `minProperties`, `maxProperties` | Object member counts. |
| `const` | One JSON value of any type. Equality as described under `enum`. |
| `enum` | An array of JSON values of any type. An empty enum rejects everything. Numbers are equal when their values are equal, so `1` equals `1.0`. Strings compare after decoding escapes. Arrays compare element by element. Objects compare by member names and values, in any member order. `true` never equals `1`. |
| `allOf` | A nonempty array of schemas. The value must satisfy each schema. |
| `anyOf` | A nonempty array of schemas. The value must satisfy at least one schema. |
| `oneOf` | A nonempty array of schemas. The value must satisfy exactly one schema. |
| `not` | One schema. The value must not satisfy it. |
| `if`, `then`, `else` | One schema each. A value that satisfies `if` must satisfy `then`. Another value must satisfy `else`. Without `if`, `then` and `else` have no effect. |
| `dependentSchemas` | An object of schemas. When an object has a member with the key name, the whole object must satisfy the schema. |
| `unevaluatedProperties` | One schema for each object member that no other keyword evaluates. See [Unevaluated members](#unevaluated-members). `false` reports `unevaluatedProperties`. |
| `unevaluatedItems` | One schema for each array item that no other keyword evaluates. See [Unevaluated members](#unevaluated-members). `false` reports `unevaluatedItems`. |
| `definitions` | The draft 7 name of `$defs`, with the same meaning. |
| `dependencies` | The draft 7 keyword. An object whose values are unique property name arrays or schemas. An array works as in `dependentRequired` and reports `dependencies`. A schema works as in `dependentSchemas`. |

The 2020-12 meta-schema keeps `definitions` and `dependencies` from draft 7 for compatibility, and no vocabulary defines them. Schemata gives them their draft 7 meaning, as other validators do. A custom meta-schema turns `definitions` off without the core vocabulary, and `dependencies` off without the applicator vocabulary.

Length and count bounds must be nonnegative mathematical integers. Decimal spellings such as `2.0` are allowed. Keywords apply only to their matching instance type. For example, `minimum` alone does not reject a string; add `type` to require a number. There is no coercion, default insertion, string normalization, or implicit nonempty constraint. Contradictory bounds compile and reject values of the affected type.

The compiler accepts these annotations: `$comment`, `title`, `description`, `default`, `examples`, `deprecated`, `readOnly`, `writeOnly`, `format`, `contentEncoding`, `contentMediaType`, and `contentSchema`. They do not change acceptance, except an asserted `format`.

By default, `format` is an annotation, as in the default 2020-12 format-annotation vocabulary. **`Compile` does not check the value against the format.** For example, `{"format": "email"}` accepts `"not an email"`. To check formats, use `schemata.CompileOptions{AssertFormat: true}.Compile`. See [Format assertion](#format-assertion). The name must be one of the 19 formats that the specification defines, such as `date-time`, `email`, `ipv4`, `uri`, or `uuid`. Another name, such as a misspelling or a custom format, causes a compile error, unless `IgnoreUnknown` is true. See [Unknown keywords](#unknown-keywords).

`contentEncoding` and `contentMediaType` must be strings. `contentSchema` must be a supported schema. By default, Schemata does not decode the content or apply `contentSchema`. To check the content, use `schemata.CompileOptions{AssertContent: true}.Compile` and `ValidateContent`. The content result stays apart from the instance result. See [Content results](#content-results).

**By default, every other keyword causes a compile error**, including unknown extension names and misspelled keywords. In a 2020-12 document, this includes the 2019-09 keywords `$recursiveRef`, `$recursiveAnchor`, and `additionalItems`. There are two exceptions: `IgnoreUnknown` ignores unknown keywords, and a custom meta-schema can leave out the vocabulary of a keyword. See [Unknown keywords](#unknown-keywords) and [Meta-schemas and vocabularies](#meta-schemas-and-vocabularies). Unsupported assertions are rejected even below `items` or an optional property.

## Unknown keywords

```go
schema, err := schemata.CompileOptions{IgnoreUnknown: true}.Compile(schemaJSON)
```

The specification says that a validator ignores the keywords that it does not know. Schemata does not do this by default, because a misspelled keyword then has no effect: `{"maxLenght": 2}` accepts every string. With `IgnoreUnknown`, Schemata follows the specification:

- An unknown keyword adds no assertion and no issue. Schemata does not check its value, so the value need not be a schema. The exceptions are `$recursiveAnchor` and `$recursiveRef` in a 2020-12 document. The 2020-12 meta-schema keeps them from 2019-09, and it requires an anchor name and a URI reference. So `{"$recursiveAnchor": true}` causes a compile error, and `{"$recursiveAnchor": "a"}` adds no assertion.
- An unknown format name, such as `int32`, is an annotation, also with `AssertFormat`. A meta-schema with the format-assertion vocabulary still makes it a compile error, because the specification requires an error there.
- An unknown `contentEncoding` or `contentMediaType` value, such as `base32` or `text/plain`, is an annotation, also with `AssertContent`.
- A `$id`, `$anchor`, or `$dynamicAnchor` inside the value of an unknown keyword, `enum`, or `const` defines nothing.

The specification leaves undefined a `$ref` into a value that is not a schema location. The official suite expects it to work, so with `IgnoreUnknown`, Schemata compiles the part that a JSON Pointer names. This applies to the values of unknown keywords, of keywords that a custom meta-schema leaves out, and of `examples`, `default`, `enum`, and `const`. For example, `{"examples": [{"type": "string"}], "$ref": "#/examples/0"}` then accepts only strings. The part gets the base URI and the dialect of the schema that has the keyword, and its own references resolve as usual. Without `IgnoreUnknown`, such a reference causes a compile error.

A known keyword with an invalid value still causes a compile error.

## References

```json
{
  "$defs": {
    "count": {"type": "integer", "minimum": 0}
  },
  "type": "object",
  "properties": {
    "quantity": {"$ref": "#/$defs/count", "maximum": 999}
  }
}
```

A `$ref` resolves against the base URI of its schema, as RFC 3986 describes. A `$id` in the same schema applies first. The root base URI is `https://schemata.invalid/schema.json` unless the root has a `$id`. A JSON Pointer fragment is relative to the resource that the URI names, so `#/$defs/a` inside a schema with `$id` refers to that schema's `$defs`.

These cause a compile error:

- A reference to a URI that no compiled document defines, when no Loader can supply the document. See [Remote documents](#remote-documents).
- A missing target, an unknown anchor, or a target outside supported schema locations. With `IgnoreUnknown`, a target inside the value of an ignored keyword or of `examples`, `default`, `enum`, or `const` is allowed. See [Unknown keywords](#unknown-keywords).
- A `$id`, `$ref`, or `$dynamicRef` that is not an RFC 3986 URI reference, a `$id` with a fragment, and two resources or two anchors in one resource with the same URI. Two documents cannot define the same resource URI.
- A relative path reference against a base URI with no hierarchy, such as a URN.

Recursive data schemas are supported through `properties` and `items`. A cycle of schemas that apply to the same value, through `$ref`, `$dynamicRef`, `allOf`, `anyOf`, `oneOf`, `not`, `if`, `then`, `else`, or `dependentSchemas`, is rejected because it does not advance into a child instance. Such chains are limited to 256 edges.

Reference assertions run before sibling assertions. Each schema keeps its own `additionalProperties` scope. Definitions do not declare properties. When a reference has assertion siblings, or a schema has composition, conditional, or unevaluated keywords, validation reads that value again for each schema; it does not merge their rules. This can add work for large nested values. References with no assertion siblings use the normal streaming path.

### Remote documents

Schemata itself never reads files or uses the network. To refer to a schema in another document, give a Loader:

```go
schemas := os.DirFS("schemas")
schema, err := schemata.CompileOptions{
	Loader: func(uri string) ([]byte, error) {
		name, ok := strings.CutPrefix(uri, "https://example.com/schemas/")
		if !ok {
			return nil, fmt.Errorf("unknown schema %s", uri)
		}
		return fs.ReadFile(schemas, name)
	},
}.Compile(schemaJSON)
```

`Compile` calls the Loader for each reference to a URI that no `$id` in the compiled documents defines, and for each custom `$schema`. The argument is the absolute URI without the fragment. `Compile` calls the Loader at most once for each URI. The result must be a schema document. Its `$id` values, anchors, and references resolve as in the root, and it can refer to more documents. The URI also identifies the document root, when the root has a different `$id`. All documents must satisfy the same rules as the root.

A relative reference in a root without `$id` resolves against `https://schemata.invalid/schema.json`, so the Loader gets a URI such as `https://schemata.invalid/item.json`. Give the root a `$id` to set a different base URI.

`Compile` loads the missing URIs in the order of the schema paths of their references. A loaded document can define a URI that a later reference names. Then `Compile` does not load that URI. A failed Loader call causes a compile error only when no compiled document defines the URI. The error wraps the Loader error. A compile error in a loaded document names the document URI and the JSON Pointer, such as `schema https://example.com/schemas/item.json#/properties/id: unsupported keyword`.

The compiled `Schema` keeps no document bytes. Validation of a loaded schema uses the same code as for a schema in the root document.

## Meta-schemas and vocabularies

Schemata embeds the 2020-12 meta-schema, `https://json-schema.org/draft/2020-12/schema`, and its vocabulary meta-schemas, `https://json-schema.org/draft/2020-12/meta/` followed by `core`, `applicator`, `unevaluated`, `validation`, `meta-data`, `format-annotation`, `format-assertion`, or `content`. A reference to one of these URIs works without a Loader, and `Compile` never calls the Loader for them. For example, `{"$ref": "https://json-schema.org/draft/2020-12/schema"}` accepts only valid schemas. The [copies](../metaschema/README.md) come from the 2020-12 patch release. Schemata also embeds the [2019-09 meta-schemas](json-schema-drafts.md#draft-2019-09) and the meta-schemas of [draft 7](json-schema-drafts.md#draft-7), [draft 6](json-schema-drafts.md#draft-6), and [draft 4](json-schema-drafts.md#draft-4).

`$schema` names the dialect of a document. With the 2020-12 URI, or without `$schema`, the document uses all keywords on this page. `CompileOptions.DefaultDialect` changes the dialect of a document without `$schema`. The URI of an [earlier draft](json-schema-drafts.md) selects that draft. Another URI names a custom meta-schema. `Compile` loads it as it loads a referenced document, and then does these steps:

1. It checks the meta-schema. Its `$schema` must name a standard dialect, such as 2020-12, 2019-09, draft 7, draft 6, or draft 4. Without `$schema`, the meta-schema uses `DefaultDialect`. The draft of the meta-schema is the draft of the custom dialect.
2. It compiles the meta-schema and checks the document against it. A document that does not satisfy its meta-schema causes a compile error.
3. It reads the `$vocabulary` of the meta-schema. These vocabularies apply to the document:
   - The known vocabularies are the vocabularies of the draft of the meta-schema.
   - The core vocabulary must be present with `true`.
   - Each known vocabulary applies, with `true` or with `false`. The value has an effect only on unknown vocabularies, as the specification says. The 2019-09 format vocabulary is an exception. See [Draft 2019-09](json-schema-drafts.md#draft-2019-09).
   - An unknown vocabulary with `true` causes a compile error. An unknown vocabulary with `false` is ignored.
   - A meta-schema without `$vocabulary` gives all vocabularies of the standard meta-schema of its draft, as the specification recommends for a validator.
4. It ignores each keyword of a known vocabulary that the meta-schema leaves out, as the specification says for unknown keywords. This happens also without `IgnoreUnknown`. An ignored keyword adds no assertion and no issue. Schemata does not check its value, and its subschemas are not schema locations for `$ref`, unless `IgnoreUnknown` is true.

The vocabularies change `format`:

- When the meta-schema has the format-assertion vocabulary, `format` is an assertion, as with `AssertFormat`.
- When the meta-schema has the format-annotation vocabulary only, `format` is an annotation, unless `AssertFormat` is true.
- When the meta-schema has neither vocabulary, `format` is ignored, also with `AssertFormat`.

These cause a compile error:

- A `$schema` that is not an absolute URI, or that has a fragment. An empty fragment, as in `https://json-schema.org/draft/2020-12/schema#`, is allowed.
- The meta-schema of a draft that Schemata does not support, such as draft 2, or v1 without `CompileOptions.PreviewV1`. See [Other JSON Schema drafts](json-schema-drafts.md).
- In a schema that is not a document root, a `$schema` with another dialect than the document root. The specification allows another dialect in an embedded resource, but Schemata checks a whole document against one meta-schema.
- A meta-schema with a custom `$schema`, because that meta-schema needs its own meta-schema.
- A `$vocabulary` outside the root of a resource. A resource root is a document root or a schema with `$id`. Each member name must be an absolute URI, and each value must be a boolean.

`Compile` calls the Loader at most once for each URI, also when a document is both a meta-schema and a reference target. Schemata does not check a document of a standard dialect against the meta-schema of that dialect, because its own keyword checks reject each such document that the meta-schema rejects.

## Dynamic references

```json
{
  "$id": "https://example.com/strict-tree",
  "$dynamicAnchor": "node",
  "$ref": "tree",
  "unevaluatedProperties": false,
  "$defs": {
    "tree": {
      "$id": "tree",
      "$dynamicAnchor": "node",
      "type": "object",
      "properties": {
        "data": true,
        "children": {"type": "array", "items": {"$dynamicRef": "#node"}}
      }
    }
  }
}
```

A `$dynamicRef` first resolves like a `$ref`. When that target has a `$dynamicAnchor` with the fragment name, the reference rebinds. It then targets the `$dynamicAnchor` of that name in the outermost resource of the dynamic scope. The dynamic scope holds each resource that validation entered on the way to the reference. In the example, each child of `tree` must also satisfy the strict root, so a misspelled member name fails. Otherwise, a `$dynamicRef` is the same as a `$ref`.

The dynamic scope depends only on the schema path, never on the instance. So Schemata binds each `$dynamicRef` at compile time. It copies a schema once for each different set of bindings that reaches it. The walk then follows plain references, and validation cost is the same as for `$ref`. More than 65,536 copies cause a compile error. The cycle check also runs on the bound schemas, so a cycle that exists only after a rebinding causes a compile error.

## Unevaluated members

`unevaluatedProperties` and `unevaluatedItems` apply to the members or items that the other keywords of the same schema do not evaluate. They also see the keywords of the schemas that apply to the same value:

- `$ref`, `$dynamicRef`, `allOf`, and the `dependentSchemas` schema of each present name always count.
- `if` counts when the value satisfies it. Then `then` counts, or else `else` counts.
- An `anyOf` or `oneOf` schema counts only when the value satisfies it.
- `not` never counts.

These keywords evaluate members:

- `properties` evaluates the members it names.
- `patternProperties` evaluates the members with a matching name.
- `additionalProperties` evaluates all members.
- A nested `unevaluatedProperties` evaluates all members.

These keywords evaluate items:

- `prefixItems` evaluates the items at its indexes.
- `items` evaluates all items.
- `contains` evaluates the items that satisfy it.
- A nested `unevaluatedItems` evaluates all items.

`propertyNames`, `dependentRequired`, and bound keywords evaluate nothing.

A schema that always counts, such as an `allOf` entry, also counts when the value fails it. The value then fails in any case, so this changes only the issue list. Other validators report annotations only from schemas that pass.

Each subschema has its own scope. An `unevaluatedProperties` keyword below `properties` sees only the keywords of its own schema and their in-place schemas. To find the unevaluated members, validation reads the value again and tests each `anyOf`, `oneOf`, and `if` schema.

## Format assertion

```go
schema, err := schemata.CompileOptions{AssertFormat: true}.Compile(schemaJSON)
```

With `AssertFormat`, `format` is an assertion. A string that does not match reports rule `format`. A value that is not a string passes, as with other string keywords. Each check follows the grammar that the 2020-12 specification names:

| Format | Grammar | Notes |
|---|---|---|
| `date-time` | RFC 3339 `date-time` | `T` and `Z` can be lowercase. A leap second must be at 23:59:60 UTC after the offset applies. Schemata does not check the leap second table. |
| `date` | RFC 3339 `full-date` | Same check as `schemata.Date`. |
| `time` | RFC 3339 `full-time` | An offset is required. Leap seconds as for `date-time`. |
| `duration` | RFC 3339 Appendix A | Designators are uppercase, as in ISO 8601. `P1Y2D` fails, because the grammar has no year-day form. |
| `email` | RFC 5321 `Mailbox` | ASCII only. Quoted local parts are allowed. A domain literal holds an IPv4 address, or an IPv6 address after `IPv6:`. IANA registers no other address literal tag. The RFC 5321 length limits do not apply, because they are not part of the `Mailbox` rule. |
| `idn-email` | RFC 6531 `Mailbox` | As for `email`, and the local part can have any non-ASCII character, quoted or not. A quoted pair holds only an ASCII character. A domain that is not an address literal must be an `idn-hostname`. |
| `hostname` | RFC 1123 host name | ASCII letters, digits, and hyphens. Each label has 1–63 octets and no hyphen at either end. The name has at most 253 octets and no final dot. A label that starts with `xn--`, in either letter case, must be an IDNA2008 A-label. Other labels can have `--` in the third and fourth positions. See [IDNA2008](#idna2008). |
| `idn-hostname` | RFC 5890 internationalized domain name | The UTS 46 mapping and NFC apply first, as RFC 5891 section 5.2 allows for lookup. Then each label must be a U-label, an A-label, or an ASCII label with letters, digits, and hyphens. No label can have `--` in the third and fourth positions, unless it is an A-label. Length limits and the final dot as for `hostname`. See [IDNA2008](#idna2008). |
| `ipv4` | RFC 2673 dotted quad | Four decimal parts, as `net/netip.ParseAddr` reads them. Leading zeros and IPv4-mapped IPv6 fail. `schemata.IPv4` differs: it accepts IPv4-mapped IPv6. |
| `ipv6` | RFC 4291 text form | IPv4-mapped and embedded IPv4 forms pass. A zone, such as `%eth0`, fails. `schemata.IPv6` differs: it rejects IPv4-mapped addresses. |
| `uri`, `uri-reference` | RFC 3986 | `uri` needs a scheme. IP literals must hold a valid IPv6 address or IPvFuture. |
| `iri`, `iri-reference` | RFC 3987 | As for URIs, and `ucschar` characters are allowed. Private-use characters are allowed only in the query. |
| `uuid` | RFC 4122 string form | Same check as `schemata.UUID`. Any version and either letter case pass. |
| `uri-template` | RFC 6570 | A literal can hold an apostrophe, as in erratum 6937. |
| `json-pointer` | RFC 6901 | |
| `relative-json-pointer` | draft-handrews-relative-json-pointer-01 | The draft that 2020-12 cites. It has no index manipulation, such as `0+1`. |
| `regex` | ECMA-262 2025 `Pattern` with the `u` flag | Only the syntax and its early errors. Lookbehind, backreferences, and group modifiers pass. See [Regular expressions](#regular-expressions). |

Schemata asserts each format that the 2020-12 specification defines. The [official format tests](#official-test-suite) run with `AssertFormat`.

### IDNA2008

`idn-hostname` first applies the nontransitional UTS 46 mapping to the name. The mapping changes upper-case letters and compatibility characters, such as fullwidth forms, to their lookup form, and removes ignored code points, such as U+200B ZERO WIDTH SPACE. It keeps deviation characters, such as `ß`, and code points that UTS 46 disallows; the checks below reject those. U+3002, U+FF0E, and U+FF61 become label separators. Then each label is changed to NFC.

`hostname` and `idn-hostname` check each A-label as RFC 5891 section 5.4 describes. The Punycode part (RFC 3492) must decode to text with a non-ASCII character, and that text must encode back to the same Punycode, with letter case ignored. Each U-label, decoded or given, must pass these checks:

- Each code point is PVALID, or is CONTEXTJ or CONTEXTO and passes its rule in RFC 5892 Appendix A.
- The label is in NFC.
- The label does not start or end with a hyphen, and has no `--` in the third and fourth positions.
- The label does not start with a combining mark.

When a label of a name has a character of Bidi class R, AL, or AN, every label of the name must pass the Bidi rule of RFC 5893 section 2. For example, an ASCII label in such a name must start with a letter.

Schemata computes the RFC 5892 derived property for Unicode 17.0.0. `benchmarks/schema/cmd/idna-tables` writes the tables in `internal/idna/tables.go` from the Unicode data files. The tables have 53,722 bytes: 24,324 for the IDNA2008 properties and NFC, and 29,398 for the UTS 46 mapping. A lookup is a binary search of a range table. On darwin/arm64, `hostname` adds about 48 KB of code and data to a binary, and `hostname` and `idn-hostname` together add about 84 KB. Tests compare the derived property with the IANA table for Unicode 12.0.0 and with Python idna 3.19, and both formats with Python idna and `golang.org/x/net/idna`. These implementations differ from Schemata:

- Python idna applies the Bidi rule only to the labels with an R, AL, or AN character, and it accepts a final dot.
- `golang.org/x/net/idna` follows UTS 46. It accepts some code points that IDNA2008 does not allow, and it does not apply the CONTEXTO rules. It also accepts a ZERO WIDTH NON-JOINER before a non-joining character, and it looks for `--` at byte positions, not code point positions.

## Content results

```go
schema, err := schemata.CompileOptions{AssertContent: true}.Compile(schemaJSON)
// ...
contentIssues := schema.ValidateContent(body)
```

The specification says that the content keywords are not assertions: a string-encoded document that is not valid "MUST NOT cause the containing instance to be considered invalid". A validator can check the content on request, but it "MUST provide the validation result of each string-encoded document separately from the enclosing document". Schemata follows both rules:

- The content keywords never change the result of `IsValid`, `Validate`, or `ValidateAll`, also with `AssertContent`.
- With `AssertContent`, `ValidateContent` gives the content result. Without it, `ValidateContent` returns nil.

Schemata checks each string in this order. A value that is not a string has no content. A failure stops the next content keywords.

1. `contentEncoding` with `base64` decodes the string with the standard alphabet and padding of RFC 4648 section 4. Line breaks (CR and LF) are ignored, as in MIME. A string that does not decode gives rule `contentEncoding`.
2. `contentMediaType` with `application/json` reads the decoded string as one JSON value. The content must be strict JSON, as the body must. For example, duplicate member names fail. Other content gives rule `contentMediaType`.
3. `contentSchema` applies to the JSON value of the content. Its issues appear unchanged. Their paths point into the content.

Without `contentEncoding`, the content is the string itself. Without a checked `contentMediaType`, `contentSchema` has no effect, as the specification says.

Each `schemata.ContentIssue` has the path of the string in the body, the path in the content, and the rule:

```go
type ContentIssue struct {
    Path        string `json:"path"`        // JSON Pointer to the string in the body.
    ContentPath string `json:"contentPath"` // JSON Pointer into the content.
    Rule        string `json:"rule"`        // The failure.
}
```

For example, take the schema `{"properties": {"p": {"contentMediaType": "application/json", "contentSchema": {"properties": {"a": {"type": "integer"}}}}}}`. The body `{"p": "{\"a\": \"x\"}"}` is valid, and `ValidateContent` gives `{Path: "/p", ContentPath: "/a", Rule: "type"}`.

The content keywords are annotations, and the specification says to check the content with the annotations of a complete validation. So Schemata checks a string only when the schema with the content keywords passes, and each schema that applies it passes:

- A body that fails the schema, or that is not JSON, has no content issues. Use `ValidateAll` for its issues.
- An `anyOf` or `oneOf` schema adds its content keywords only when it passes. Schemata tests each of these schemas, also after one passes.
- `if` adds its content keywords when it passes, together with `then`. Otherwise, `else` adds its content keywords.
- A `not` schema keeps no annotations, so its content keywords have no effect.
- `propertyNames` applies to names, which have no path of their own, so its content keywords have no effect.
- Schemata does not check the string-encoded documents in a content. For example, a `contentSchema` of `{"$ref": "#"}` applies the schema to the content, but the content keywords of the schema are annotations there.

Issues come in document order of the strings. For one string, the schemas come in validation order: the schema itself, then `$ref`, `allOf`, `if` with `then` or `else`, `dependentSchemas`, `anyOf`, and `oneOf`. When two schemas give the same issue for one string, the issue appears once.

A pattern match can reach the step or memory limit of the [backtracking engine](#backtracking-engine). In the schema, such a match fails the body, so the body has no content issues. The content check can run a match that the body check did not run, for example in an `anyOf` schema after the first schema that passes. When such a match reaches a limit and decides whether a schema with content keywords applies, Schemata cannot tell whether the keywords apply. The result then has rule `patternLimit` at the path of the value. In `contentSchema`, a match that reaches a limit gives the result that [Backtracking engine](#backtracking-engine) describes.

`ValidateContent` checks the body first, and then reads it again for the content. Schemata reads only the parts of the body where a schema with content keywords can apply. The other methods do not read the content, so they do not get slower. The content check reads each member or item again at each level where a schema with content keywords applies, so it spends the [work budget](#work-limit) of the call, as composition does. When the budget runs out, the result has rule `evaluationLimit` at the path of the value, and the check stops. For example, `{"properties":{"n":{"$ref":"#"}},"contentEncoding":"base64"}` checks bodies nested about 900 levels deep.

The names are case-insensitive, as in MIME. Schemata checks only `base64` and `application/json`. Another encoding or media type causes a compile error, unless `IgnoreUnknown` is true. For example, `application/json; charset=utf-8` causes an error. With `IgnoreUnknown`, an unknown name is an annotation.

Draft 7 lets a validator assert the content keywords. In a draft 7 schema, `AssertContent` makes them assertions. See [Draft 7](json-schema-drafts.md#draft-7).

The required `content.json` tests of 2019-09 and 2020-12 expect valid results for invalid content. `TestSchemaContentSuite` runs them with `AssertContent`, and they pass. The [optional runs](#official-test-suite) also use `AssertContent`, and the draft 7 `optional/content.json` tests pass.

## Regular expressions

`pattern`, the names in `patternProperties`, and the asserted `regex` format use the `Pattern` grammar of ECMA-262 2025, the 16th edition, with the `u` flag, as the 2020-12 specification recommends. One parser reads all three. The early errors of the specification apply:

- `\k<x>` needs a group named `x`, and `\2` needs two groups. The group can come after the reference.
- `{2,1}` and `[b-a]` fail. A class range cannot start or end with a class escape, such as `[\d-z]`.
- Two groups can have the same name only in different alternatives, as in `(?<x>a)|(?<x>b)`.
- A group name starts with an `ID_Start` code point, `$`, or `_`. It continues with `ID_Continue` code points, `$`, ZWNJ, or ZWJ. A name can hold `\u` escapes.
- A modifier group, such as `(?i-m:a)`, needs at least one of `i`, `m`, and `s`, and each can occur once.
- A `\p{...}` name or value must be in the tables of the specification. The values come from `PropertyValueAliases.txt` of Unicode 17.0.0, the Unicode version of the Go 1.27 `unicode` package.

The `regex` format checks only the syntax.

`pattern` and `patternProperties` compile each valid pattern. A pattern that is not valid ECMA-262 causes a compile error. Schemata never runs a pattern with a different meaning. Schemata uses one of two matchers for a pattern:

- Go `regexp` (RE2) runs each pattern that it can express. At compile time, Schemata translates the pattern to an RE2 expression with the same meaning. Matching time is linear in the input length. A small pattern also gets a table of states, which gives the same result. The table has at most 64 states, and its build has at most 8192 + 256 × the pattern length units of work, so that the compile time of a schema is linear in its length. A repeat of a Unicode class, such as `(\p{L}|\d){30}`, passes the work limit and uses only `regexp`.
- A [backtracking engine](#backtracking-engine) runs the other patterns. These patterns have a lookahead or a lookbehind, a backreference, `^` or `$` in a group with the `m` modifier, `\b` or `\B` in a group with the `i` modifier, or a count above 1000. The engine also runs a pattern that is too large for Go `regexp`, such as `(?:a{2}){600}`.

At most 1000 groups can be open at once, as in Go `regexp/syntax`. ECMA-262 sets no limit, but a deeper pattern is a compile error, and a deeper `regex` format value fails. The limit bounds the parser state of a pattern from untrusted input.

Patterns are not anchored. Use `^` and `$` to match the full string. `$` does not match before a final newline.

| Construct | Behavior |
|---|---|
| `.` | Any code point except `\n`, `\r`, U+2028, and U+2029. With the `s` modifier, any code point. |
| `\d`, `\w`, `\b` and their negations | ASCII only, as in ECMA-262. `\d` does not match `٣`, and `\w` does not match `é`. |
| `\s`, `\S` | The ECMA-262 white space and line terminator set, which includes U+00A0 and U+FEFF. Both are valid inside a class. |
| Escapes | `\t`, `\n`, `\v`, `\f`, `\r`, `\0`, `\cA` to `\cZ`, `\xHH`, `\uHHHH`, surrogate pairs such as `\uD83D\uDE00`, `\u{HHHHH}`, and escaped syntax characters. A lone surrogate, such as `\uD83D`, matches nothing, because a valid string has no lone surrogate. |
| `\p{...}`, `\P{...}` | Each property of ECMA-262: a general category by short or long name, such as `L`, `LC`, `Letter`, or `digit`; `Script=` or `sc=`, and `Script_Extensions=` or `scx=`, with a script name or alias, such as `Greek` or `Grek`; and each binary property, such as `White_Space`, `Alphabetic`, `Emoji`, `Any`, `ASCII`, or `Assigned`. `sc=Unknown` holds the code points that have no script. No code point has `sc=Katakana_Or_Hiragana`. Each form is valid inside a class. |
| Groups | Capture groups, named groups, and `(?:...)`, up to 1000 open groups. |
| Lookarounds | `(?=...)`, `(?!...)`, `(?<=...)`, and `(?<!...)`. |
| Backreferences | `\1` and `\k<name>`. |
| Modifiers | `(?i:...)`, `(?m:...)`, `(?s:...)`, `(?-i:...)`, and the other combinations. |
| Quantifiers | `*`, `+`, `?`, `{n}`, `{n,}`, `{n,m}`, and their lazy forms. A count above 2^31-1 counts as 2^31-1. |

The binary properties and Script_Extensions come from tables that [`ecma-property-tables`](../benchmarks/schema/cmd/ecma-property-tables) generates from the Unicode 17.0.0 files. The tables hold 26,260 bytes. The general categories and scripts come from the Go `unicode` package. A test keeps the two at the same Unicode version.

The `i` modifier uses simple case folding, as the `Canonicalize` operation of ECMA-262 does with the `u` flag. A code point matches when its simple case folding is that of a code point of the pattern. So `(?i:k)` matches K (U+212A), `(?i:ſ)` matches `s`, and `(?i:ẞ)` matches `ß`. `(?i:İ)` matches only `İ`, because `İ` has no simple case folding. Inside the modifier, `\w` also matches ſ and K, and `\W` does not. `\P{...}` takes the complement before the fold: `(?i:\P{Lu})` matches `A`, because `a` is not in `Lu`.

### Backtracking engine

The engine follows the pattern semantics of ECMA-262 2025:

- It tries the alternatives from left to right. A greedy quantifier tries the most iterations first, and a lazy quantifier tries the fewest first.
- After the minimum count, an iteration that matches the empty string fails.
- Each iteration starts with the capture groups inside it undefined.
- A lookbehind matches from right to left. A lookaround keeps only its first match. A negative lookaround keeps no captures.
- A backreference to a group without a match matches the empty string. In a group with the `i` modifier, a backreference compares the simple case folding of each code point.
- In a group with the `m` modifier, `^` and `$` also match after or before `\n`, `\r`, U+2028, and U+2029. In a group with the `i` modifier, `\b` and `\B` also count ſ and K as word characters.

The engine reads each character set from its RE2 translation, so the two matchers use the same sets. A match tries each code point index in turn, as `RegExp.prototype.test` does.

A backtracking match can take exponential time. An example is `^(?:a+)+(?=b)` with a long run of `a`. So each match has a limit of 1,000,000 steps, as in the Rust `fancy-regex` crate. Each instruction, each backtrack, each start index, and each code point that a loop or a backreference reads is one step. The backtrack state of a match also has a limit of 8 MiB, as the `max_mem` option of RE2 has. The state counts 40 bytes for each backtrack entry, 16 bytes for each undo entry, and 8 bytes for each open lookaround, as on a 64-bit platform. The two counts do not depend on the computer or on the time, so a value gets the same result in each run and on each platform. Each step also spends one unit of the [work budget](#work-limit) of the call. So many matches that each stay under the step limit stop at the work limit, with `evaluationLimit`.

When a match reaches a limit, its result is not known: the real result is a match or no match. Schemata does not guess. The value fails, and the check stops:

- The result has one `patternLimit` issue at the path of the unfinished match. For `pattern`, this is the string path. For `patternProperties`, this is the member path. For a schema that Schemata tests without issues, such as an `anyOf`, `oneOf`, `not`, `if`, `contains`, or `propertyNames` schema, and for `unevaluatedProperties` and `unevaluatedItems`, this is the path of the value that the keyword tests.
- The issues before the match remain, and `patternLimit` comes after them. The check adds no issue after the match. So `IsValid`, `Validate`, and `ValidateAll` agree on the result and on the first issue.

So an unfinished match never lets a value pass. For example, `{"pattern":"^(?:a+)+(?=b)","maxLength":1}` fails a long run of `a` with `maxLength` and `patternLimit`, and `{"not":{"pattern":"^(?:a+)+(?=b)"}}` fails it with `patternLimit`.

A match runs only when the check needs its result. `anyOf` stops at the first schema that passes, and `contains` stops when enough items pass. So the order of the schemas or items can decide whether an unfinished match occurs. `{"anyOf":[{"type":"string"},{"pattern":"^(?:a+)+(?=b)"}]}` accepts a long run of `a`, because the first schema passes. With the two schemas in the other order, the value fails with `patternLimit`.

### Tests and differences from Node

[`ecma-regex-corpus.json`](../internal/ecmaregex/testdata/ecma-regex-corpus.json) records the results of Node 25.9.0 (V8 14.1, Unicode 17.0). It holds the result of `new RegExp(pattern, "u")` for 634 patterns, and 471 match results of `test` for pairs of a pattern and an input. The pairs come from a list of cases and from each pattern of the test suite with each string of its tests. [`ecma-regex-corpus.mjs`](../scripts/ecma-regex-corpus.mjs) writes the corpus. Schemata agrees with Node, except in these cases. Schemata follows the specification in these cases:

- `a{99999999999999999999,99999999999999999998}` fails, because the first count is larger. V8 caps both counts at 2^31-1 before it compares them.
- `\p{sc=Hrkt}` and `\p{sc=Katakana_Or_Hiragana}` pass the `regex` format, because `PropertyValueAliases.txt` lists the value. V8 rejects the value, because no code point has it.
- V8 accepts `()|(?:x|(?<a>y))(?:z|(?<a>w))`. The two groups named `a` can both participate in a match, so the specification rejects the pattern. V8 14.7, in Deno 2.7.13, rejects the pattern.
- In a group with the `i` modifier, V8 does not match some literals with their simple case folding. `(?i:\u212A)` does not match `k`, and `(?i:\u{1E9E})` does not match `ß`. The `i` flag and a class match them. V8 14.7, in Deno 2.7.13, matches them.
- After a group with the `i` modifier, V8 gives `\w` and `\W` the word characters of the `i` flag. `^(?i:a)\W$` does not match `aſ`.
- V8 also tries a match between the two halves of a surrogate pair. So `\B` matches `a😀a`.
- V8 does not match `(?i:\p{L}é)|\p{L}\Sé` with `😀sÉ`, but it matches `sÉ`.
- In a long run with many patterns, the machine code of V8 can ignore an `i` modifier, and the result changes from run to run. The script uses the V8 bytecode interpreter, which gives stable results.

The Go tests read the corpus and do not need Node. When `node` is on `PATH`, more tests compare Schemata with Node: the syntax of random patterns, the match results of random patterns and inputs, and the code points of each property escape. The random patterns include lookarounds and backreferences. The random match test uses the `i` flag instead of the `i` modifier, and it skips a pattern that only V8 accepts.

`FuzzECMAEngine` runs the engine on random patterns and inputs. The result must not change from run to run or with a larger step limit. For a pattern that RE2 can express, the engine must agree with RE2.

## Exact numbers and strict input

The standard `encoding/json/jsontext` parser checks syntax, duplicate decoded member names, UTF-8, and Unicode escapes. The entire body must contain exactly one JSON value. Unknown property values and the tail after a schema failure still receive strict syntax checks. Unpaired surrogate escapes are rejected.

Numbers never pass through `float64`. Schemata compares normalized decimal digits and exponents. `18`, `18.0`, and `1.8e1` are the same integer. `9007199254740993` stays distinct from `9007199254740992`. Large exponents use `math/big.Int` for the exponent alone; Schemata does not allocate a power of ten. `multipleOf` computes a remainder on the digits with modular powers of ten. Negative zero equals zero. Number precision and exponent magnitude have no fixed numeric limit.

The parser allows at most 10,000 nested containers. Compilation allows 256 nested subschemas below the root. Each subschema and keyword has a JSON Pointer path, which holds all the member names above it. The paths of one compile can use 16 MiB plus 64 bytes for each byte of the schema documents. A long member name above many subschemas causes a compile error at this limit, not quadratic memory use. There is no byte-size limit in this API. Callers must bound request and schema sizes at their input boundary. Memory and CPU use still grow with input size.

## Work limit

Schemata reads the body once as a stream. A schema that applies more schemas to the same value reads the bytes of that value again for each schema: each `allOf`, `anyOf`, `oneOf`, `not`, `if`, `then`, `else`, and `dependentSchemas` subschema, and a `$ref` beside other keywords. Nested composition reads a value once for each level of the composition, and references can apply exponentially many schemas. For example, `{"anyOf":[{"type":"array","items":{"$ref":"#"}},{"type":"null"}]}` reads each array again at each level of depth, and 40 levels of `{"allOf":[{"$ref":"#/$defs/next"},{"$ref":"#/$defs/next"}]}` apply the last schema 2^40 times.

So each call has a work budget of 2^20 + 256 × the body length in bytes. Each read of a value spends its length plus one, and each step of the [backtracking engine](#backtracking-engine) spends one. Each object also spends the number of names whose presence its schema checks (`required`, `dependentRequired`, `dependentSchemas`), so a long list of names and many small objects stop at the budget. The budget bounds the work of one call linearly in the body length, about 256 reads of each byte. When the budget runs out, the result is not known. As at the [pattern limit](#backtracking-engine), the value fails with one `evaluationLimit` issue at the path of the value that the walk reads, the issues before it remain, and the walk stops. `IsValid`, `Validate`, and `ValidateAll` agree on the result and on the first issue.

Usual schemas spend a small part of the budget. The tree schema above passes bodies nested 800 levels deep, and a 1 MB body at 20 levels. A recursive schema with composition reads each level of a body again at each level above it, so its work grows with the square of the nesting depth. A deeper body can then fail with `evaluationLimit` even when it is valid. For example, a schema with `properties`, a `$ref` to itself, and `unevaluatedProperties` passes bodies nested about 560 levels deep. Compile schemas from a trusted source. A schema can still make each call spend its full budget.

## Issues and order

`Validate` returns a `schemata.Issue` or nil. `ValidateAll` returns every issue, or nil. All modes have the same acceptance and first-error order.

Paths are JSON Pointers. Rules use the schema keyword, such as `type`, `minimum`, or `required`. A boolean false schema uses `false`. A pattern match that reaches the step or memory limit fails the value with `patternLimit`. See [Backtracking engine](#backtracking-engine). A call that uses its work budget fails the value with `evaluationLimit`. See [Work limit](#work-limit). Syntax errors produce one `json` issue at the parser's path and replace this call's schema issues. Issues contain no rejected values and remain valid after later calls.

The traversal order is fixed:

1. Apply `$ref` or `$dynamicRef`, if present, then check the sibling boolean schema or `type`. A type failure stops the remaining rules within that schema. Reference siblings remain independent.
2. Check `const`, then `enum`, then an asserted `format`, scalar bounds, `multipleOf`, and `pattern` in keyword name order. A `const` or `enum` failure does not stop the remaining rules. When a `const` or `enum` has an object or array alternative, validation reads an object or array value again for the comparison.
3. Visit object members in input order, or array items in index order. An item gets its `prefixItems` schema, or else the `items` schema. For each member, a name that fails `propertyNames` reports `propertyNames` at the member path. Then a member of a closed object with no `properties` name and no matching pattern reports `additionalProperties` at the member path. Then the member value is checked against its `properties` schema, then against each matching `patternProperties` schema in byte order of the pattern. A member with no `properties` name and no matching pattern is checked against a schema-valued `additionalProperties`. When more than one of these schemas applies, validation reads the member value again for each schema.
4. Report missing properties in `required` array order, at the missing member path. Then report the missing properties of the `dependencies` arrays, then of `dependentRequired`, at the missing member path: for each present name in name order, the missing names in array order.
5. Check container bounds in keyword name order. Then check the `contains` count: `contains` when no item matches and `minContains` is absent, then `maxContains`, then `minContains`. Then check `uniqueItems`. Each reports one issue at the array path. When `contains` is present, validation reads each item again to test it. When `uniqueItems` is true, validation reads an array value again for the comparison.
6. Apply the `allOf` schemas in array order. Their issues appear unchanged.
7. Test `if`. Apply `then` when the value satisfies `if`, or else apply `else`. Their issues appear unchanged. `if` adds no issues of its own.
8. For an object, apply the `dependencies` schema, then the `dependentSchemas` schema, of each present member name, in name order. Their issues appear unchanged.
9. Check `anyOf`, then `not`, then `oneOf`. Each reports one issue with its keyword at the value path: `anyOf` when no schema passes, `not` when its schema passes, and `oneOf` when the number of passing schemas is not one. Their schemas add no issues of their own.
10. Apply `unevaluatedProperties` to each unevaluated member in input order, or `unevaluatedItems` to each unevaluated item in index order. A `false` schema reports its keyword at the member or item path. Other schemas add their issues unchanged.

The other drafts use the same order. See [Other JSON Schema drafts](json-schema-drafts.md#issue-order). A type failure in step 1 also stops steps 2 to 10 for that schema. All failed applicable bounds can produce issues. Reordering object members can change which issue comes first. Reordering schema keyword members cannot. After `Validate` finds its first issue, further schema diagnostics stop, but syntax checking continues.

See the [API tests and example](../schema_test.go) and the [request corpus](../testdata/schema-requests.json). The [speed comparison](benchmarks/speed.md) measures schema validation against five other libraries.

## Official test suite

Schemata runs every required draft 2020-12 file of the [JSON Schema Test Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests/draft2020-12) at commit `89e83a7`. The test gives `Compile` a Loader that serves the [remote documents](../testdata/json-schema-suite/remotes) of the suite. A test passes when Schemata compiles its schema and gives the expected result in all result modes. A test is rejected when Schemata does not compile its schema. [`unsupported.json`](../testdata/json-schema-suite/unsupported.json) records the compile error of each rejected group. A compiled schema with a wrong result fails the tests. The `optional` files and the `optional/format` files have separate tables. The results of the other drafts are in [Other JSON Schema drafts](json-schema-drafts.md#official-test-suite-results). [JSON Schema compliance](benchmarks/json-schema-compliance.md) compares these results with five other Go libraries.

| File | Tests | Passed | Rejected |
|---|---:|---:|---:|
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
| `dynamicRef.json` | 44 | 44 | 0 |
| `enum.json` | 53 | 53 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `format.json` | 133 | 133 | 0 |
| `if-then-else.json` | 30 | 30 | 0 |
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
| `propertyNames.json` | 22 | 22 | 0 |
| `ref.json` | 79 | 79 | 0 |
| `refRemote.json` | 31 | 31 | 0 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `unevaluatedItems.json` | 71 | 71 | 0 |
| `unevaluatedProperties.json` | 129 | 129 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| `vocabulary.json` | 5 | 5 | 0 |
| **Total** | 1302 | 1302 | 0 |

The `optional` files run with `IgnoreUnknown`, because some of them test unknown keywords. They also run with `AssertContent`. [`optional/unsupported.json`](../testdata/json-schema-suite/optional/unsupported.json) records the compile error of each rejected group. `TestJSONSchemaRegexSuite` also runs `ecmascript-regex.json` and `non-bmp-regex.json` without options, and every test in them must pass.

| Optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `anchor.json` | 4 | 4 | 0 |
| `bignum.json` | 9 | 9 | 0 |
| `cross-draft.json` | 1 | 1 | 0 |
| `dependencies-compatibility.json` | 36 | 36 | 0 |
| `dynamicRef.json` | 2 | 2 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `format-assertion.json` | 4 | 4 | 0 |
| `id.json` | 3 | 3 | 0 |
| `no-schema.json` | 3 | 3 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `refOfUnknownKeyword.json` | 10 | 10 | 0 |
| `unknownKeyword.json` | 3 | 3 | 0 |
| **Total** | 162 | 162 | 0 |

The `optional/format` files run with `AssertFormat` and `IgnoreUnknown`. A test is rejected when Schemata does not compile its schema. [`format-unsupported.json`](../testdata/json-schema-suite/optional/format-unsupported.json) records the compile error of each rejected group.

| Format file | Tests | Passed | Rejected |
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
