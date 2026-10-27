# API reference

This page lists the generated methods, the compiled schema API, the `Issue` type, and the exported check functions. Run `go doc github.com/happytoolin/velo` and `go doc github.com/happytoolin/velo/jsonschema` for the package documentation.

## Generated methods

The generator adds three validation methods and one strict JSON decoding method to each selected model. `T` below is your model type.

| Method | Result |
|---|---|
| `(*T).IsValid() bool` | `true` when all rules pass. |
| `(*T).Validate() error` | The first failed rule as a `velo.Issue`, or `nil` on success. |
| `(*T).ValidateAll() []velo.Issue` | All failed rules in validation order, or `nil` on success. |
| `(*T).DecodeJSON(body []byte) error` | Decodes strict JSON into the model. Unknown members cause an error. |

The three validation methods use the same acceptance rules and report the same first issue. Diagnostics follow field declaration order, then tag order. `ValidateAll` can report more than one failed rule for a field. A nil model pointer fails with `required` at the root path.

The `velo.Validator` interface holds the three validation methods. Every generated model pointer implements it:

```go
type Validator interface {
    IsValid() bool
    Validate() error
    ValidateAll() []Issue
}
```

`DecodeJSON` replaces the model on success and leaves it unchanged on error. It does not run validation rules. For small models, generated code uses a fast path for ordinary JSON field names, scalar values, nested structs, pointers to structs, and slices of scalars or structs. Other inputs use `encoding/json/v2` with `RejectUnknownMembers(true)`. A model with an `UnmarshalJSON`, `UnmarshalJSONFrom`, or `UnmarshalText` method, or with an embedded field, always uses `encoding/json/v2`, because that decoder calls these methods. The fast path copies up to 1 KiB of input so decoded strings do not depend on the caller's buffer. A stored string can keep that copy alive. Call `Validate` or `ValidateAll` after decoding.

## Compiled schemas

Package `github.com/happytoolin/velo/jsonschema` holds the compiled schema API.

| Function or method | Result |
|---|---|
| `jsonschema.Compile(schemaJSON []byte) (*jsonschema.Schema, error)` | Compiles a supported schema, or returns a compile error. |
| `jsonschema.CompileOptions{...}.Compile(schemaJSON []byte) (*jsonschema.Schema, error)` | Compiles with options: `AssertFormat` checks `format` values, `AssertContent` checks the content keywords, `Loader` returns the remote documents that references and `$schema` name, `IgnoreUnknown` ignores unknown keywords and format names, `DefaultDialect` sets the draft of a document without `$schema`, and `PreviewV1` accepts the unreleased v1 dialect. See [JSON Schema](json-schema.md) and [Other JSON Schema drafts](json-schema-drafts.md). |
| `(*Schema).IsValid(body []byte) bool` | `true` when the body is valid JSON and satisfies the schema. |
| `(*Schema).Validate(body []byte) error` | The first `velo.Issue`, or `nil` on success. |
| `(*Schema).ValidateAll(body []byte) []velo.Issue` | All issues in validation order, or `nil` on success. |
| `(*Schema).ValidateContent(body []byte) []jsonschema.ContentIssue` | With `AssertContent`, the failures of the string-encoded documents in a valid body, or `nil`. From 2019-09, this result is apart from the instance result. See [Content results](json-schema.md#content-results). |

Compile once at startup or when the schema changes. Reuse the immutable `Schema` across requests and goroutines. Each call owns its parser state. Compilation does not retain the schema buffer, and validation does not retain the request body. Do not mutate a buffer while a call reads it.

A nil or zero-value `Schema` fails validation. Diagnostic calls report `schema` at the root path. See [schema issue order](json-schema.md#issues-and-order) for traversal and syntax errors.

## Issues

Both APIs return the same issue type:

```go
type Issue struct {
    Path string `json:"path"`
    Rule string `json:"rule"`
}
```

| Method | Result |
|---|---|
| `(Issue).Error() string` | Formats `path: rule`, or just `rule` for a root issue. |

`Path` is a JSON Pointer, such as `/users/1/age`. An empty path refers to the root. Native paths use the field's `json` name, or its Go name when no JSON name is set. Property names escape `~` as `~0` and `/` as `~1`. `Rule` is the tag or schema keyword that failed. Issues contain no rejected values.

`ValidateAll` returns a new slice on each failed call. The caller owns it. A valid value or body returns `nil` and does not allocate. Model values and input bytes must not change during validation.

Read the issue fields instead of parsing error text. You can encode issues directly as JSON:

```json
[{"path":"/age","rule":"minimum"}]
```

`ValidateContent` returns a `ContentIssue` for each failure in a string-encoded document:

```go
type ContentIssue struct {
    Path        string `json:"path"`
    ContentPath string `json:"contentPath"`
    Rule        string `json:"rule"`
}
```

`Path` is the JSON Pointer of the string in the body. `ContentPath` is the JSON Pointer in the decoded document, and `Rule` is the keyword that failed there.

See the [guide](guide.md#choose-the-result-you-need) for typed error handling.

## Helper functions

These exported functions can be called directly, without tags or generation. In the next table, every function has the signature `func(s string) bool`. The tag column shows its equivalent native rule.

| Function | Tag | Accepted input |
|---|---|---|
| `velo.ASCIIAlnum` | `ascii_alnum` | ASCII letters and digits. Empty input passes. |
| `velo.Alpha` | `alpha` | One or more ASCII letters. |
| `velo.Alphanum` | `alphanum` | One or more ASCII letters or digits. |
| `velo.AlphaUnicode` | `alphaunicode` | One or more Unicode letters, category L. |
| `velo.AlphanumUnicode` | `alphanumunicode` | One or more Unicode letters or numbers, categories L and N. Includes non-decimal numerals. |
| `velo.ASCII` | `ascii` | Bytes 0–127, including control characters. Empty input passes. |
| `velo.PrintASCII` | `printascii` | Bytes 32–126, including spaces. Empty input passes. |
| `velo.Hex` | `hex` | Nonempty ASCII hexadecimal text. Either letter case and odd lengths are allowed. |
| `velo.Hexadecimal` | `hexadecimal` | The `hex` text after an optional `0x` or `0X` prefix. |
| `velo.Slug` | `slug` | Nonempty lowercase ASCII letters and digits with single internal hyphens. No leading, trailing, or repeated hyphens. |
| `velo.Number` | `number` | One or more ASCII digits. No sign or decimal point. As in go-playground, the tag also accepts every integer and float. |
| `velo.Numeric` | `numeric` | ASCII digits with an optional sign and an optional decimal point followed by more digits. As in go-playground, the tag also accepts every integer and float. |
| `velo.Boolean` | `boolean` | `1`, `0`, `t`, `f`, `T`, `F`, `true`, `false`, `TRUE`, `FALSE`, `True`, or `False`. As in go-playground, the tag also accepts every bool. |
| `velo.Lowercase` | `lowercase` | Nonempty text unchanged by `strings.ToLower`. Digits, punctuation, and uncased characters are allowed. |
| `velo.Uppercase` | `uppercase` | Nonempty text unchanged by `strings.ToUpper`. Digits, punctuation, and uncased characters are allowed. |
| `velo.Email` | `email` | `net/mail.ParseAddress` input with no display name and a parsed address equal to the input. Local domains and some international addresses pass. |
| `velo.HTTPURL` | `http_url` | A `net/url` URL with `http` or `https`, a nonempty hostname, and no user credentials. |
| `velo.IPv4` | `ipv4` | Dotted decimal IPv4. No leading zeros or IPv4-mapped IPv6. |
| `velo.IPv6` | `ipv6` | IPv6 without scoped zones or IPv4-mapped addresses. |
| `velo.Date` | `date` | Gregorian `YYYY-MM-DD`, with years 0000–9999. |
| `velo.DateTime` | `datetime` | Input accepted by `time.Parse(time.RFC3339, s)`, including its alternate spellings. |
| `velo.DateTimeLayout` | `datetime=layout` | Input accepted by `time.Parse(layout, s)`. It allocates when the input fails. |
| `velo.URL` | `url` | A URL with a scheme, as `net/url.Parse` reads its lowercase form. A `file` URL needs a path. Another URL needs a host, a fragment, or opaque data, such as `mailto:a@b.c`. |
| `velo.HTTPSURL` | `https_url` | A URL that `url` accepts, with the `https` scheme and a host. |
| `velo.URI` | `uri` | Nonempty text before the first `#` that `net/url.ParseRequestURI` accepts. |
| `velo.JSON` | `json` | Text that `encoding/json.Valid` accepts. Converts the string to bytes, so it can allocate. |
| `velo.JSONBytes` | `json` | Bytes that `encoding/json.Valid` accepts. The tag applies to a slice of `byte` or `uint8`, also through a named slice type, as go-playground converts it to `[]byte`. A slice of a named element type is a generation error, because go-playground panics on it. |
| `velo.UUID` | `uuid`, `uuid_rfc4122` | Canonical 36-character, hyphenated UUIDs of any version or variant. Either hex letter case is allowed. |
| `velo.UUID3`, `velo.UUID4`, `velo.UUID5` | `uuid3`, `uuid4`, `uuid5` | Lowercase version 3, 4, or 5 UUIDs. Versions 4 and 5 also need the RFC variant. |
| `velo.UUID3RFC4122`, `velo.UUID4RFC4122`, `velo.UUID5RFC4122` | `uuid3_rfc4122`, `uuid4_rfc4122`, `uuid5_rfc4122` | Same as `uuid3`, `uuid4`, and `uuid5`, with either hex letter case. |
| `velo.ULID` | `ulid` | 26 Crockford base32 characters in either case. As in go-playground, the Kelvin sign and the long s also match, through Unicode case folding. |
| `velo.E164` | `e164` | An optional `+` and 8–15 digits, with no leading zero. No separators. |
| `velo.Semver` | `semver` | A Semantic Versioning 2.0.0 version, such as `1.2.3-rc.1+build.5`. No `v` prefix. |
| `velo.Hostname` | `hostname` | RFC 952 host names: dot-separated labels of 1–63 ASCII letters, digits, or hyphens, with no hyphen at either end. The first label starts with a letter. No trailing dot or length limit. |
| `velo.HostnameRFC1123` | `hostname_rfc1123` | Same as `hostname`, but the first label can start with a digit. |
| `velo.FQDN` | `fqdn` | Two or more labels and at most 253 characters, with one optional trailing dot. Labels start with a letter or digit and can end with a hyphen. The last label starts with a letter. |
| `velo.IP` | `ip` | IPv4 or IPv6 without a zone, as `net.ParseIP` accepts. IPv4-mapped IPv6 is allowed. |
| `velo.CIDR` | `cidr` | An IP address and prefix length, as `net.ParseCIDR` accepts. |
| `velo.CIDRv4` | `cidrv4` | An IPv4 network address and prefix length, such as `10.0.0.0/8`, with no host bits. IPv4-mapped IPv6 prefixes also pass. |
| `velo.CIDRv6` | `cidrv6` | An IPv6 address and prefix length that is not IPv4-mapped. Host bits are allowed. |
| `velo.Latitude`, `velo.Longitude` | `latitude`, `longitude` | Decimal degrees from -90 to 90, or -180 to 180, with an optional sign and fraction. No leading zeros or exponents. |
| `velo.Base64`, `velo.Base64URL` | `base64`, `base64url` | Padded base64 with the standard or the URL-safe alphabet. The length is a nonzero multiple of 4. |
| `velo.Base64RawURL` | `base64rawurl` | URL-safe base64 without padding and with at least 2 characters. A length of 4n+1 fails. |
| `velo.Base32` | `base32` | Padded uppercase base32. The length is a nonzero multiple of 8. |
| `velo.HTML` | `html` | Text that contains a tag: `<`, an optional `/`, an ASCII letter, and a later `>` before the next line feed. |
| `velo.HTMLEncoded` | `html_encoded` | Text that contains `&lt`, `&gt`, `&quot`, `&amp`, or `&#` with two hex digits, or `&#x` with two hex digits. The semicolon is optional. |
| `velo.URLEncoded` | `url_encoded` | Text in which each `%` starts an escape with two hex digits. Other characters are not checked. Empty input passes. |
| `velo.DataURI` | `datauri` | Text that starts with `data:` and has a comma, followed by padded standard base64. The media type is not checked. |
| `velo.Multibyte` | `multibyte` | Text with at least one byte above 127. Empty input passes. |
| `velo.JWT` | `jwt` | Three dot-separated parts of URL-safe base64 characters without padding. The first two parts are nonempty. The token is not decoded or verified. |
| `velo.LowerHex` | `md4`, `md5`, `ripemd128`, `tiger128`, `ripemd160`, `tiger160`, `tiger192`, `sha256`, `sha384`, `sha512`, `mongodb` | Exactly n lowercase hex digits: 32 for the 128-bit digests, 40 for the 160-bit digests, 48 for `tiger192`, 64, 96, or 128 for SHA-2, and 24 for a MongoDB ObjectID. |
| `velo.AlphaSpace`, `velo.AlphanumSpace` | `alphaspace`, `alphanumspace` | One or more ASCII letters and spaces, or ASCII letters, digits, and spaces. |
| `velo.HexColor` | `hexcolor` | `#` and 3, 4, 6, or 8 hex digits. |
| `velo.RGB`, `velo.RGBA` | `rgb`, `rgba` | `rgb()` with three numbers from 0 to 255, or three percentages from 0% to 255%. `rgba()` adds an alpha value: 0, 1, or 0 followed by any one character and digits 1–9, such as `0.5`. Spaces are allowed around the values. |
| `velo.HSL`, `velo.HSLA` | `hsl`, `hsla` | `hsl()` with a hue from 0 to 360 and two percentages from 0% to 100%. `hsla()` adds the `rgba` alpha value. |
| `velo.CMYK` | `cmyk` | `cmyk()` with four percentages from 0% to 100%. Spaces are allowed only around the commas. |
| `velo.Color` | `iscolor` | A value that `hexcolor`, `rgb`, `rgba`, `hsl`, `hsla`, or `cmyk` accepts. |
| `velo.MAC` | `mac` | Input that `net.ParseMAC` accepts in Go 1.27: 6, 8, or 20 bytes as hex pairs separated by colons or hyphens, as four-digit groups separated by dots, or as hex digits with no separator. |
| `velo.LuhnChecksum`, `velo.LuhnChecksumUint` | `luhn_checksum` | Two or more ASCII digits with a valid Luhn check digit. The tag also applies to integers; negative integers fail. |
| `velo.CreditCard` | `credit_card` | 12–19 ASCII digits with a valid Luhn check digit. Single spaces can separate groups of three or more digits. Card networks are not checked. |
| `velo.ISBN`, `velo.ISBN10`, `velo.ISBN13` | `isbn`, `isbn10`, `isbn13` | ISBN-10 or ISBN-13 with a valid check character. As in go-playground, the first three hyphens and spaces (four for ISBN-13) are removed before the check. ISBN-13 starts with 978 or 979. |
| `velo.ISSN` | `issn` | `NNNN-NNNC` with a valid check character. C is a digit or `X`. |
| `velo.SSN` | `ssn` | A US Social Security number such as `123-45-6789`. Each separator is a hyphen or a space. Group `00` and serial `0000` fail. The area number is not checked. |
| `velo.EIN` | `ein` | A US Employer Identification Number such as `12-3456789`. |
| `velo.CVE` | `cve` | `CVE-YYYY-NNNN` with year 1999 or 2000–2999. As go-playground's pattern allows, a sequence that starts with 0 can contain one character that is not a digit, such as `CVE-2020-0a12`. |
| `velo.URNRFC2141` | `urn_rfc2141` | A URN in go-urn v1.5.0's default RFC 2141 mode: `urn:` in any case, a namespace identifier of 1–32 ASCII letters, digits, and hyphens that starts with a letter or digit, a colon, and a nonempty string of letters, digits, `()+,-.:=@;$_!*'`, and percent escapes. As in go-urn, a percent escape is `%` and any two letters or digits, and an identifier that starts with `u` fails when the third character after the `u` is a colon, as in `urn:uab:x`. |
| `velo.URNRFC8141` | `urn_rfc8141` | A URN in go-urn v1.5.0's RFC 8141 mode. The identifier has 2–32 characters, ends with a letter or digit, and cannot be `urn-` followed by a letter or `0`. The specific string also allows `~` and `&`, and `/` after its first character. An r-component (`?+`), a q-component (`?=`), and a fragment (`#`) can follow. As in go-urn, a second `?+` or `?=` passes only before `/`. |
| `velo.Cron` | `cron` | A macro such as `@daily`, `@every` with a duration such as `1h30m`, or 5–7 space-separated fields. Only field characters are checked, not values or ranges. |
| `velo.Origin` | `origin` | A web origin: `http` or `https`, an IP address or RFC 1123 host name, and an optional port from 1 to 65535. A path, query, fragment, or user information fails. |
| `velo.HostnamePort` | `hostname_port` | `host:port`, as `net.SplitHostPort` splits it. The port is 1–65535; `strconv.ParseInt` reads it, so `+80` and `080` pass. The host is empty or an RFC 1123 host name, so IPv6 fails. |
| `velo.DNSRFC1035Label` | `dns_rfc1035_label` | 1–63 lowercase ASCII letters, digits, or hyphens. It starts with a letter and does not end with a hyphen. |
| `velo.MongoDBConnectionString` | `mongodb_connection_string` | `mongodb://` or `mongodb+srv://`, optional `user:password@`, comma-separated lowercase hosts with optional ports, an optional `/database` of letters, `-`, and `_`, and an optional `?key=value&...` query. |
| `velo.BIC`, `velo.BIC2014` | `bic`, `bic_iso_9362_2014` | 8 or 11 characters. ISO 9362:2022 uses uppercase letters and digits, with letters at positions 5–6. ISO 9362:2014 starts with 6 letters, in either case. |
| `velo.EthereumAddress` | `eth_addr` | `0x` and 40 hex digits in either case. The EIP-55 checksum is not checked. |
| `velo.BitcoinAddress` | `btc_addr` | A Base58Check address that starts with `1` or `3`, with a valid double SHA-256 checksum. |
| `velo.BitcoinBech32Address` | `btc_addr_bech32` | A `bc1` segwit address in one letter case, with a valid bech32 checksum and a 2–40 byte program. As in go-playground, every version uses the bech32 constant, not bech32m. |
| `velo.SpiceDBID`, `velo.SpiceDBPermission`, `velo.SpiceDBType` | `spicedb`, `spicedb=id`, `spicedb=permission`, `spicedb=type` | SpiceDB object IDs, permission names, and object type names, with go-playground's character and length rules. A permission can be empty. |
| `velo.CountryAlpha2`, `velo.CountryAlpha3`, `velo.EUCountryAlpha2`, `velo.EUCountryAlpha3` | `iso3166_1_alpha2`, `iso3166_1_alpha3`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3_eu` | An uppercase ISO 3166-1 country code, such as `NO` or `NOR`. The `_eu` rules accept the European Union members. |
| `velo.CountryNumeric`, `velo.EUCountryNumeric`, `velo.CountryNumericUint`, `velo.EUCountryNumericUint` | `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu` | Decimal text that `strconv.Atoi` reads, or an integer, where the value modulo 1000 is an ISO 3166-1 numeric code. A sign and leading zeros pass, and `1578` passes as `578`. Negative values fail. |
| `velo.CountryCode`, `velo.EUCountryCode` | `country_code`, `eu_country_code` | Text that the alpha-2, alpha-3, or numeric check accepts. An integer uses the numeric check. |
| `velo.CountrySubdivision` | `iso3166_2` | An uppercase ISO 3166-2 subdivision code, such as `US-CA`. |
| `velo.Currency`, `velo.CurrencyNumericUint` | `iso4217`, `iso4217_numeric` | An uppercase ISO 4217 currency code, such as `EUR`, or its numeric code, such as `978`. `iso4217_numeric` applies only to integers. |
| `velo.Postcode`, `velo.PostcodeCountry` | `postcode_iso3166_alpha2=CC`, `postcode_iso3166_alpha2_field=Field` | A match for go-playground's postcode regular expression for the country. Some of these expressions are not anchored at both ends. The field form reads the country from a string field, and a country without a pattern fails. A fixed country without a pattern is a generation error. |
| `velo.EthereumAddressChecksum` | `eth_addr_checksum` | `0x` and 40 hex digits with a valid EIP-55 checksum. Each letter is uppercase exactly when the matching digit of the Keccak-256 hash is 8 or more. An address in one letter case also needs the checksum. |
| `velo.BCP47LanguageTag` | `bcp47_language_tag` | A BCP 47 tag that `golang.org/x/text/language.Parse` accepts, such as `en-US` or `zh_Hant`. Letter case does not matter, `_` separates subtags like `-`, and each subtag that x/text reads must be known. The check follows the x/text parser step by step, so x/text quirks also hold: `en-t-en-us-ab-!` passes because x/text stops reading after `ab`. A tag longer than 64 bytes uses a heap copy. |
| `velo.BCP47StrictLanguageTag` | `bcp47_strict_language_tag` | A BCP 47 tag in RFC 5646 syntax after `strings.ToLower`. The language must be the canonical x/text code, so `deu` fails. Extended languages, three-digit regions, and variants must be in the IANA registry copy of go-playground, and `x/text` must accept the script, region, variants, and extensions. Irregular tags such as `i-klingon` and a private use tag of one subtag such as `x-a` pass. |
| `velo.TimeZone` | `timezone` | A name that `time.LoadLocation` loads, such as `Europe/Oslo` or `UTC`. Empty text and `Local` in any case fail. The result depends on the system time zone database and file system, and each call can read files. |
| `velo.IPAddr`, `velo.IP4Addr`, `velo.IP6Addr` | `ip_addr`, `ip4_addr`, `ip6_addr` | An IP address that `net.ParseIP` parses and `net.ResolveIPAddr` resolves. Unlike `ipv4`, `ip4_addr` accepts IPv4-mapped IPv6, as go-playground does. |
| `velo.TCPAddr`, `velo.TCP4Addr`, `velo.TCP6Addr`, `velo.UDPAddr`, `velo.UDP4Addr`, `velo.UDP6Addr` | `tcp_addr`, `tcp4_addr`, `tcp6_addr`, `udp_addr`, `udp4_addr`, `udp6_addr` | `host:port` that `net.ResolveTCPAddr` or `net.ResolveUDPAddr` resolves. The host is an IP address of the rule's version; an IPv6 host is in brackets. The port is a number or a service name, such as `http`, from the system services database. Text that starts with `]:` and has no other colon fails; go-playground panics on it. |
| `velo.UnixAddr` | `unix_addr` | Text that `net.ResolveUnixAddr` accepts. In Go 1.27 this is all text, including empty text. |
| `velo.File` | `file` | A path that `os.Stat` finds and that is not a directory. A socket or device passes. |
| `velo.Dir` | `dir` | A path that `os.Stat` finds and that is a directory. |
| `velo.FilePath` | `filepath` | A path to an entry that is not a directory, or text that could name a file: it is not blank, does not end with the path separator, and `os.Stat` does not reject it as an invalid argument, as it rejects a NUL byte. A missing parent directory passes. |
| `velo.DirPath` | `dirpath` | A path to a directory, or text that ends with the path separator and could name a directory: it is not blank, and `os.Stat` does not reject it as an invalid argument. |
| `velo.Image` | `image` | A path to a file whose first 4096 bytes `velo.ImageType` names as BMP, GIF, JPEG, JPEG 2000 (`jp2`, `jpx`, `jpm`), PNG, SVG, TIFF, WebP, ICO, PBM, PGM, PPM, or XPM. These are the types of go-playground's list that mimetype detects. Animated PNG, AVIF, HEIC, and the other image types fail. |
| `velo.UnixSocketExists` | `uds_exists` | A path to an existing Unix domain socket. On Linux, text that starts with `@` names an abstract socket, which must appear in `/proc/net/unix`. It always fails on Windows. |

Unicode character checks reject combining marks and invalid UTF-8. They do not normalize text. `Numeric` checks syntax without limiting magnitude; it rejects whitespace, exponents, `.5`, `1.`, NaN, and infinity. `Slug` has no implicit length limit. Email and URL checks do not verify a mailbox or make network requests. These helpers do not implement JSON Schema's `format` vocabulary.

The remaining helpers have these signatures:

| Function | Behavior |
|---|---|
| `velo.RuneLength(s string) int` | Counts Unicode code points. Returns `-1` for invalid UTF-8. Does not normalize text or count grapheme clusters. |
| `velo.EscapePointerToken(token string) string` | Escapes one JSON Pointer token. Replaces `~` with `~0` and `/` with `~1`. Preserves all other bytes. |
| `velo.PointerIndexPair(prefix, suffix string, first, second int) string` | Formats `first/second` in decimal between prefix and suffix. The escaped prefix includes the separator before first. The escaped suffix follows second. |
| `velo.ImageType(data []byte) string` | Returns the image MIME type, such as `image/png`, that gabriel-vasile/mimetype v1.4.15 detects in the first 4096 bytes of `data`, or empty text for a type that is not an image. It names the 35 image types of mimetype. mimetype tests about 110 formats in a fixed order, and a format that comes first hides an image signature. `ImageType` tests the same formats in the same order. A differential fuzz test compares it with mimetype. |
| `velo.FileImageType(path string) string` | Reads the first 4096 bytes of the file and returns their `ImageType`. Returns empty text when the path is missing, names a directory, or cannot be read. Used by the `mimetype` tag. |
| `velo.ValuerPresent(value any, err error) bool` | Takes the two results of a `driver.Valuer` `Value` method. Reports false for an error, nil, the zero value of a basic type, `time.Time{}`, and a nil `[]byte`, and true for other results. Used by [valuer types](rules.md#valuer-types). |
| `velo.Finite(value float64) bool` | Rejects NaN and positive or negative infinity. Used by the `finite` tag. |
| `velo.Unique[T comparable](values []T) bool` | Checks uniqueness using Go equality without changing the slice. Small slices use pairwise comparisons; larger slices use a temporary map. |
| `velo.UniquePointers[T comparable](values []*T) bool` | Checks uniqueness of pointed-to values in the same way as `Unique`. Duplicate nil pointers fail; nil is distinct from a zero value. go-playground panics on a nil element. Does not change the input. |
| `velo.UniqueMapValues[K, V comparable](values map[K]V) bool` | Checks uniqueness of values using Go equality. Zero or one entry passes directly. Maps of up to eight entries use the slice uniqueness helper. Larger maps use a temporary map. Does not change the input. |
| `velo.UniqueAny(values []any) bool` | Checks uniqueness of dynamic values with Go `==`, as `Unique` does. Returns false when a value has a type that Go cannot compare, such as a slice. go-playground panics on such a value. Does not change the input. |
| `velo.UniqueMapAny[K comparable](values map[K]any) bool` | Checks uniqueness of dynamic map values in the same way as `UniqueAny`. Does not change the input. |
| `velo.UniqueBy[K comparable](n int, key func(int) (K, bool)) bool` | Checks that the keys of `n` values are distinct. `key` returns false for a missing key, such as a nil pointer. Missing keys equal each other and differ from every present key. Generated code uses it for `unique=Field`. |
| `velo.UniqueMapPointers[K, V comparable](values map[K]*V) bool` | Checks uniqueness of pointed-to values. Zero or one entry passes directly. Small maps use a stack buffer and the slice uniqueness helper. Larger maps use a temporary map. Duplicate nil pointers fail; nil is distinct from a zero value. Does not change the input. |
| `velo.OrderedMapEntries[K interface{ ~string \| ~int \| ~int8 \| … \| ~uint64 \| ~uintptr }, V any](m map[K]V) iter.Seq2[K, V]` | Visits entries in ascending Go key order. The underlying type of `K` is `string` or an integer type of any size. Stops when the caller stops. The map must remain unchanged during iteration. Copies values. Generated code uses it only for layouts with a known small bound. |
| `velo.BoolMapEntries[K ~bool, V any](m map[K]V) iter.Seq2[K, V]` | Visits `false` before `true`. Stops when the caller stops. The map must remain unchanged during iteration. Copies values. Generated code uses it only for layouts with a known small bound. |

The uniqueness helpers accept comparable value types. The generated `unique` rule supports slices and arrays of strings, numbers, durations, bools, or structs, and of pointers to them. Maps support scalar or scalar-pointer values, including floats. NaN values do not compare equal.

