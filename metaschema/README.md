# JSON Schema meta-schemas

`schemata.Compile` embeds these files. It reads one only when a schema refers to its URI, and never calls a Loader for these URIs.

## 2020-12

Unmodified copies of the 2020-12 meta-schema and its vocabulary meta-schemas from [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/add836e705c9a07434c467b6b90946ba45258a73), tag `draft-bhutton-json-schema-01`, commit `add836e705c9a07434c467b6b90946ba45258a73`. That tag is the 2020-12 patch release.

| File | URI |
|---|---|
| `schema.json` | `https://json-schema.org/draft/2020-12/schema` |
| `meta/<name>.json` | `https://json-schema.org/draft/2020-12/meta/<name>` |

The files at json-schema.org differ in one detail: their vocabulary meta-schemas, such as `meta/core`, have no `$vocabulary`. This matters only when a schema names a vocabulary meta-schema in `$schema`.

## 2019-09

Unmodified copies of the 2019-09 meta-schema and its vocabulary meta-schemas from the `2019-09` branch of [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/8a6c59017791b90253873dedce9d878087f4f49a), commit `8a6c59017791b90253873dedce9d878087f4f49a`. The tag of the 2019-09 release, `draft-handrews-json-schema-02`, has errors in these files, such as the `$id` pattern `^[^#]#?$`. That commit has the last fix. A later commit only removes `$vocabulary` from the vocabulary meta-schemas, as for the 2020-12 files at json-schema.org.

| File | URI |
|---|---|
| `2019-09/schema.json` | `https://json-schema.org/draft/2019-09/schema` |
| `2019-09/meta/<name>.json` | `https://json-schema.org/draft/2019-09/meta/<name>` |

## Draft 7

An unmodified copy of the draft 7 meta-schema from the `draft-07` branch of [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/6e2b42516dc7e8845c980d284c61bd44c9f95cd2), commit `6e2b42516dc7e8845c980d284c61bd44c9f95cd2`. It is the same document as the copy in Tekuri `jsonschema/v6`.

| File | URI |
|---|---|
| `draft-07/schema.json` | `http://json-schema.org/draft-07/schema` |

## Draft 6

An unmodified copy of the draft 6 meta-schema from the `draft-06` branch of [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/c97da08127aa0d391f73b98b3655a35fe027b572), commit `c97da08127aa0d391f73b98b3655a35fe027b572`. That commit is the last change to the file. It adds the `regex` format to the names of `patternProperties`.

| File | URI |
|---|---|
| `draft-06/schema.json` | `http://json-schema.org/draft-06/schema` |

## Draft 4

An unmodified copy of the draft 4 meta-schema from the `draft-04` branch of [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/4be0cbff74081e4b9f8ab4a177e75d36ab789c2c), commit `4be0cbff74081e4b9f8ab4a177e75d36ab789c2c`. That commit is the last change to the file.

| File | URI |
|---|---|
| `draft-04/schema.json` | `http://json-schema.org/draft-04/schema` |

## Draft 3

An unmodified copy of the draft 3 meta-schema from the `draft-03` branch of [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/d6eadbd4fb6c8a4cee0ed8a4b707d5685af5e572), commit `d6eadbd4fb6c8a4cee0ed8a4b707d5685af5e572`. That commit is the last change to the file.

| File | URI |
|---|---|
| `draft-03/schema.json` | `http://json-schema.org/draft-03/schema` |

## v1

An unmodified copy of `specs/meta/meta.schema.json` from [json-schema-spec](https://github.com/json-schema-org/json-schema-spec/tree/ce9738c9064662ec791fcb13f56b5cab5b3bc450/specs/meta), commit `ce9738c9064662ec791fcb13f56b5cab5b3bc450`. The last change to the file is commit `279b1f3`. v1 is not released, so the file can still change. Schemata serves the file at two URIs, because `https://json-schema.org/v1` identifies the latest release of v1.

| File | URI |
|---|---|
| `v1/schema.json` | `https://json-schema.org/v1/2026` and `https://json-schema.org/v1` |

## License

The repository README at the 2020-12 tag says that the material is licensed under the AFL or the BSD license. [LICENSE](LICENSE) is the license file of the same repository at commit `51326f80900357fe3069beb4f5f575db24c1b9a7`, the first commit that has one. It holds the BSD 3-Clause license and the Academic Free License 3.0. The files of the earlier drafts come from the same repository.
