# Velo

Fast validation for Go structs and JSON documents.

Velo generates validation methods from struct tags and compiles JSON schemas for use at runtime. Both APIs let you check a value, return the first error, or collect a list of issues. The runtime uses safe Go and has no external dependencies.

- **Struct validation:** direct, typed checks generated with `go generate`.
- **JSON validation:** a strict parser and exact decimal comparisons, with no code generation.
- **Consistent errors:** JSON Pointer paths and rule names, without rejected values.
- **Standard Go workflow:** commit generated files and use normal `go build` and `go test` commands.

Requires **Go 1.27.1 or later**. No experimental compiler flags are needed.

[Get started](#install) · [Public API](#public-api) · [Native rules](#native-validation-rules) · [JSON Schema support](#supported-subset) · [Performance](#performance) · [Usage guide](docs/usage.md)

## Install

The repository is currently private. Configure Git credentials with repository access and add `github.com/happytoolin/velo` to `GOPRIVATE`. Keep any existing entries. See the [installation guide](docs/usage.md#install) for setup and CI instructions.

Then install Velo in your Go module:

```sh
go get github.com/happytoolin/velo@latest
```

The import path is `github.com/happytoolin/velo`. The package name is `velo`.

## Generate checks for structs

Add a generation directive and validation tags to a model. For example, in `models.go`:

```go
package main

//go:generate go run github.com/happytoolin/velo/cmd/velogen

type Signup struct {
    Name  string `json:"name" velo:"required,min=3,max=32,ascii_alnum"`
    Age   int    `json:"age" velo:"min=18,max=130"`
    Email string `json:"email" velo:"email"`
}
```

Call the generated methods from your application. In `main.go`:

```go
package main

import "fmt"

func main() {
    request := Signup{Name: "Ada123", Age: 17, Email: "ada@example.com"}
    fmt.Println(request.Validate())
}
```

Generate and run:

```sh
go generate ./...
go run .
```

Output:

```text
/age: min
```

Velo writes `velo.gen.go` beside your models. Run `go generate ./...` after changing models or tags, then commit the generated files with those changes. Normal builds use the committed code. There is no Velo build wrapper, and `go build` does not run generation automatically.

The directive uses the Velo version selected in your module. Put one directive in each package that owns models. Do not edit generated files by hand.

## JSON Schema

Use a compiled schema when your input is JSON bytes or your schema is supplied at runtime. This complete example needs no generated files.

```go
package main

import (
    "fmt"
    "log"

    "github.com/happytoolin/velo"
)

func main() {
    schema, err := velo.Compile([]byte(`{
      "type": "object",
      "properties": {
        "name": {"type": "string", "minLength": 3, "maxLength": 32},
        "age":  {"type": "integer", "minimum": 18, "maximum": 130}
      },
      "required": ["name", "age"],
      "additionalProperties": false
    }`))
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(schema.ValidateJSON([]byte(`{"name":"Ada","age":17}`)))
    fmt.Println(schema.CheckJSON([]byte(`{"name":"Ada","age":18.0}`)))
}
```

Output:

```text
/age: minimum
true
```

Compile once at startup or when the schema changes. Reuse the immutable `Schema` across requests and goroutines. Each call owns its parser state. Compilation does not retain the schema buffer, and validation does not retain the request body. Do not mutate a buffer while a call reads it.

Velo supports a [defined subset of JSON Schema 2020-12](#supported-subset). Compilation rejects unsupported assertions.

## Public API

### Generated methods

The generator adds four validation methods and one strict JSON decoding method to each selected model. `T` below is your model type.

| Method | Result |
|---|---|
| `(*T).Check() bool` | `true` when all rules pass. |
| `(*T).Validate() error` | The first `velo.Issue`, or `nil` on success. |
| `(*T).ValidateAll() []velo.Issue` | All failed rules, or an empty slice on success. |
| `(*T).AppendIssues(dst []velo.Issue, limit int) []velo.Issue` | Appends failed rules to a caller-owned slice. |
| `(*T).DecodeJSON(body []byte) error` | Decodes strict JSON into the model. Unknown members cause an error. |

The four validation methods use the same acceptance rules. Diagnostics follow field declaration order, then tag order. `ValidateAll` and `AppendIssues` can report more than one failed rule for a field. A nil model pointer fails with `required` at the root path.

`DecodeJSON` replaces the model on success and leaves it unchanged on error. It does not run validation rules. For small, flat models, generated code uses a fast path for ordinary JSON field names and scalar values. Other inputs use `encoding/json/v2` with `RejectUnknownMembers(true)`. The fast path copies up to 1 KiB of input so decoded strings do not depend on the caller's buffer. A stored string can keep that copy alive. Call `Validate`, `ValidateAll`, or `AppendIssues` after decoding.

### Compiled schemas

| Function or method | Result |
|---|---|
| `velo.Compile(schemaJSON []byte) (*velo.Schema, error)` | Compiles a supported schema, or returns a compile error. |
| `(*Schema).CheckJSON(body []byte) bool` | `true` when the body is valid JSON and satisfies the schema. |
| `(*Schema).ValidateJSON(body []byte) error` | The first `velo.Issue`, or `nil` on success. |
| `(*Schema).ValidateAllJSON(body []byte) []velo.Issue` | All issues, or an empty slice on success. |
| `(*Schema).AppendIssues(dst []velo.Issue, body []byte, limit int) []velo.Issue` | Appends issues while checking the complete JSON input. |

A nil or zero-value `Schema` fails validation. Diagnostic calls report `schema` at the root path. See [schema issue order](#issues-and-order) for traversal and syntax errors.

### Issues and limits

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

For both `AppendIssues` methods:

- Existing entries in `dst` stay in place.
- A positive limit caps the number of **new** issues.
- Zero means unlimited.
- A negative limit returns `dst` unchanged without validation.
- Reaching the limit does not tell you the total number of failures.

Reuse a slice for sequential calls:

```go
issues := make([]velo.Issue, 0, 8)
issues = schema.AppendIssues(issues[:0], body, 8)
```

Each concurrent call must own its destination slice. Copy results before reusing their backing array if you need to keep them. Model values and input bytes must not change during validation. Use one result mode per call. With an empty destination and a nonnegative limit, an empty result means success.

Read the issue fields instead of parsing error text. You can encode issues directly as JSON:

```json
[{"path":"/age","rule":"minimum"}]
```

See the [usage guide](docs/usage.md#choose-the-result-you-need) for typed error handling.

### Helper functions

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
| `velo.Slug` | `slug` | Nonempty lowercase ASCII letters and digits with single internal hyphens. No leading, trailing, or repeated hyphens. |
| `velo.Number` | `number` | One or more ASCII digits. No sign or decimal point. As in go-playground, the tag also accepts every integer and float. |
| `velo.Numeric` | `numeric` | ASCII digits with an optional sign and an optional decimal point followed by more digits. As in go-playground, the tag also accepts every integer and float. |
| `velo.Boolean` | `boolean` | `1`, `0`, `t`, `f`, `T`, `F`, `true`, `false`, `TRUE`, `FALSE`, `True`, or `False`. As in go-playground, the tag also accepts every bool. |
| `velo.Lowercase` | `lowercase` | Nonempty text unchanged by `strings.ToLower`. Digits, punctuation, and uncased characters are allowed. |
| `velo.Uppercase` | `uppercase` | Nonempty text unchanged by `strings.ToUpper`. Digits, punctuation, and uncased characters are allowed. |
| `velo.UUIDv4` | `uuid4` | Canonical 36-character, hyphenated version 4 UUIDs with the RFC variant. Either hex letter case is allowed. |
| `velo.Email` | `email` | `net/mail.ParseAddress` input with no display name and a parsed address equal to the input. Local domains and some international addresses pass. |
| `velo.HTTPURL` | `http_url` | A `net/url` URL with `http` or `https`, a nonempty hostname, and no user credentials. |
| `velo.IPv4` | `ipv4` | Dotted decimal IPv4. No leading zeros or IPv4-mapped IPv6. |
| `velo.IPv6` | `ipv6` | IPv6 without scoped zones or IPv4-mapped addresses. |
| `velo.Date` | `date` | Gregorian `YYYY-MM-DD`, with years 0000–9999. |
| `velo.DateTime` | `datetime` | Input accepted by `time.Parse(time.RFC3339, s)`, including its alternate spellings. |
| `velo.URL` | `url` | A URL with a scheme, as `net/url.Parse` reads its lowercase form. A `file` URL needs a path. Another URL needs a host, a fragment, or opaque data, such as `mailto:a@b.c`. |
| `velo.HTTPSURL` | `https_url` | A URL that `url` accepts, with the `https` scheme and a host. |
| `velo.URI` | `uri` | Nonempty text before the first `#` that `net/url.ParseRequestURI` accepts. |
| `velo.JSON` | `json` | Text that `encoding/json.Valid` accepts. Converts the string to bytes, so it can allocate. |
| `velo.JSONBytes` | `json` | Bytes that `encoding/json.Valid` accepts. The tag applies to a slice of `byte` or `uint8`, also through a named slice type, as go-playground converts it to `[]byte`. A slice of a named element type is a generation error, because go-playground panics on it. |
| `velo.UUID` | `uuid`, `uuid_rfc4122` | Canonical 36-character, hyphenated UUIDs of any version or variant. Either hex letter case is allowed. |
| `velo.UUID3`, `velo.UUID5` | `uuid3`, `uuid5` | Lowercase version 3 or 5 UUIDs. Version 5 also needs the RFC variant. |
| `velo.UUID3RFC4122`, `velo.UUID5RFC4122` | `uuid3_rfc4122`, `uuid5_rfc4122` | Same as `uuid3` and `uuid5`, with either hex letter case. |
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
| `velo.CountryNumeric`, `velo.EUCountryNumeric`, `velo.CountryNumber`, `velo.EUCountryNumber` | `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu` | Decimal text that `strconv.Atoi` reads, or an integer, where the value modulo 1000 is an ISO 3166-1 numeric code. A sign and leading zeros pass, and `1578` passes as `578`. Negative values fail. |
| `velo.CountryCode`, `velo.EUCountryCode` | `country_code`, `eu_country_code` | Text that the alpha-2, alpha-3, or numeric check accepts. An integer uses the numeric check. |
| `velo.CountrySubdivision` | `iso3166_2` | An uppercase ISO 3166-2 subdivision code, such as `US-CA`. |
| `velo.Currency`, `velo.CurrencyNumber` | `iso4217`, `iso4217_numeric` | An uppercase ISO 4217 currency code, such as `EUR`, or its numeric code, such as `978`. `iso4217_numeric` applies only to integers. |
| `velo.Postcode`, `velo.PostcodeCountry` | `postcode_iso3166_alpha2=CC`, `postcode_iso3166_alpha2_field=Field` | A match for go-playground's postcode regular expression for the country. Some of these expressions are not anchored at both ends. The field form reads the country from a string field, and a country without a pattern fails. A fixed country without a pattern is a generation error. |
| `velo.EthereumAddressChecksum` | `eth_addr_checksum` | `0x` and 40 hex digits with a valid EIP-55 checksum. Each letter is uppercase exactly when the matching digit of the Keccak-256 hash is 8 or more. An address in one letter case also needs the checksum. |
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
| `velo.Finite(value float64) bool` | Rejects NaN and positive or negative infinity. Used by the `finite` tag. |
| `velo.Unique[T comparable](values []T) bool` | Checks uniqueness using Go equality without changing the slice. Small slices use pairwise comparisons; larger slices use a temporary map. |
| `velo.UniquePointers[T comparable](values []*T) bool` | Checks uniqueness of pointed-to values in the same way as `Unique`. Duplicate nil pointers fail; nil is distinct from a zero value. go-playground panics on a nil element. Does not change the input. |
| `velo.UniqueMapValues[K, V comparable](values map[K]V) bool` | Checks uniqueness of values using Go equality. Zero or one entry passes directly. Maps of up to eight entries use the slice uniqueness helper. Larger maps use a temporary map. Does not change the input. |
| `velo.UniqueBy[K comparable](n int, key func(int) (K, bool)) bool` | Checks that the keys of `n` values are distinct. `key` returns false for a missing key, such as a nil pointer. Missing keys equal each other and differ from every present key. Generated code uses it for `unique=Field`. |
| `velo.UniqueMapPointers[K, V comparable](values map[K]*V) bool` | Checks uniqueness of pointed-to values. Zero or one entry passes directly. Small maps use a stack buffer and the slice uniqueness helper. Larger maps use a temporary map. Duplicate nil pointers fail; nil is distinct from a zero value. Does not change the input. |
| `velo.OrderedMapEntries[K interface{ ~string \| ~int \| ~int64 }, V any](values map[K]V) iter.Seq2[K, V]` | Visits entries in ascending Go key order. Stops when the caller stops. The map must remain unchanged during iteration. Copies values. Generated code uses it only for layouts with a known small bound. |
| `velo.BoolMapEntries[V any](values map[bool]V) iter.Seq2[bool, V]` | Visits `false` before `true`. Stops when the caller stops. The map must remain unchanged during iteration. Copies values. Generated code uses it only for layouts with a known small bound. |

The uniqueness helpers accept comparable value types. The generated `unique` rule supports slices and arrays of strings, numbers, durations, bools, or structs, and of pointers to them. Maps support scalar or scalar-pointer values, including floats. NaN values do not compare equal.

## Native validation rules

Use comma-separated rules in a `velo` field tag. Rules before `dive` apply to the slice, array, or map; rules after it apply to each element. Maps can use `keys` and `endkeys` to select key rules.

### Values, bounds, and collections

| Rule | Supported values | Behavior |
|---|---|---|
| `required` | Scalars, times, slices, arrays, maps, scalar pointers, ordinary structs, struct pointers | Requires a nonempty string or slice, a nonzero number or Go time value, `true`, an array with a present element, a non-nil pointer or map, or a value struct with a present field. On a value struct, Velo works as go-playground does with `WithRequiredStructEnabled`, and checks nested values only when the struct is present. |
| `min=N`, `max=N` | Numbers, strings, slices, arrays, maps | Inclusive numeric bounds or length bounds. |
| `len=N` | Numbers, strings, slices, arrays, maps | Exact numeric value or length. |
| `gt=N`, `gte=N`, `lt=N`, `lte=N` | Numbers, strings, slices, arrays, maps | Numeric or length comparison. |
| `eq=value`, `ne=value` | Scalars, slices, arrays, maps | Exact string, boolean, or numeric comparison. Compares length for slices, arrays, and maps. |
| `oneof=a\|b\|c`, `noneof=a\|b\|c` | Strings, integers | Requires a match with one alternative, or with none. An integer alternative is decimal text that the field type can hold, such as `-1` or `404`. Text such as `05`, `+5`, or `red` fails generation, because go-playground compares decimal text and it can never match. |
| `oneofci=a\|b`, `noneofci=a\|b` | Strings | Same as `oneof` and `noneof`, but compares with `strings.EqualFold`. |
| `eqfield=Name`, `nefield=Name` | Scalars, times | Compares values with a sibling field of the same type. Time comparisons use instants. |
| `gtfield=Name`, `gtefield=Name`, `ltfield=Name`, `ltefield=Name` | Numbers, times | Compares numbers or time instants with a compatible sibling field. |
| `eqcsfield=Path`, `necsfield=Path`, `gtcsfield=Path`, `gtecsfield=Path`, `ltcsfield=Path`, `ltecsfield=Path` | Scalars, times, slices, arrays, maps | Compares with a field of the same Go basic type through a typed struct or struct-pointer path. Numbers and strings compare values, times compare instants, and slices, arrays, and maps compare lengths. Bools support only `eqcsfield` and `necsfield`. A nil pointer on the path fails each rule except `necsfield`. |
| `fieldcontains=Path`, `fieldexcludes=Path` | Strings | Requires the value to contain, or not contain, the text of a string field. The path can name a nested field, such as `Owner.Name`. A nil pointer on the path fails `fieldcontains` and passes `fieldexcludes`. |
| `isdefault` | Scalars, times, scalar pointers, slices, arrays, maps, ordinary structs, struct pointers | Requires a value that the conditional rules see as absent: zero, nil, or a struct with no present field. A non-nil pointer fails, even when it points to zero. Nested values are checked only when the value is default. Float `-0` is zero and NaN is a value, as in go-playground. |
| `finite` | Floats | Rejects NaN and infinities. |
| `unique` | Slices or arrays of strings, numbers, durations, bools, or structs, or of pointers to them; maps with scalar or scalar-pointer values | Requires distinct values. Pointers compare their underlying values. Nil is distinct from a zero value. Structs compare with Go equality, so every field must be comparable and no field can be an interface. |
| `unique=Field` | Slices or arrays of structs or struct pointers; scalars | On a slice or array, requires distinct values of the scalar or scalar-pointer field `Field` in each element. As in go-playground, a nil element and a nil field pointer give the same key. On a scalar, requires a value that differs from the sibling `Field`, which must have the same unnamed type. |
| `dive` | Slices, arrays, maps | Applies the following rules to elements or map values. Nested structs use their own tags. |
| `keys`, `endkeys` | Maps after `dive` | Applies the enclosed rules to map keys. Value rules follow `endkeys`. |
| `omitempty` | Scalars, times, scalar pointers, slices, arrays, maps, ordinary structs, struct pointers | Skips later checks for a zero scalar, array, or value struct, or a nil pointer/slice/map. A non-nil scalar pointer is present, even when it points to zero. |
| `omitzero` | Scalars, times, scalar pointers, slices, arrays, maps, ordinary structs | Skips later checks for a zero scalar, array, or value struct, a nil pointer, a pointer to a zero scalar, or an empty slice/map. |
| `validateFn`, `validateFn=Method` | Values of a declared named type, and pointers to them | Calls the method, by default `Validate`, as go-playground does. The method takes no arguments and returns one `bool` or `error`. `true` or a nil error passes. Velo does not keep the error text. A nil pointer skips the call, as it skips nested checks. |
| `structonly`, `nostructlevel` | Ordinary structs, struct pointers | Must be the last rule. Skips the nested fields, as go-playground does. Velo has no struct-level rules, so the two tags are the same. As in go-playground, a nil pointer fails the tag when no earlier rule checks it, such as `required`, or skips it, such as `omitempty`. |
| `omitnil` | Supported values | Skips later checks for a nil pointer, slice, or map. Has no effect on value scalars, arrays, or value structs. |
| `-` | Fields | Skips the field, including nested checks. Use as the complete tag. |

Here, scalars are strings, integers, floats, `time.Duration`, and `bool`. Integers are `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, and `uintptr`, including `byte` and `rune`. Floats are `float32` and `float64`. Numbers are integers, floats, and `time.Duration`. Scalar pointers use the same value rules when non-nil.

A named type uses the rules of its underlying type. For example, `type Role string` uses the string rules, `type Roles []Role` uses the slice rules, and `type Pair [2]string` uses the array rules. A named struct type, such as `type Admin User`, uses the tags of `User`. A named `time.Duration` type, such as `type Timeout time.Duration`, uses integer nanosecond bounds. go-playground also parses duration text only for `time.Duration`. Named `time.Time` types are not supported. The [field type examples](examples/rules/types.go) show these types.

Generated code converts named and sized values to `string`, `bool`, `int`, `int64`, `uint64`, or `float64` before each comparison. Thus a bound outside the field range is valid: `max=300` always passes for a `uint8`. Unsigned bounds must be nonnegative. A `float32` bound is rounded to `float32` precision, as in go-playground, so `max=0.1` accepts `float32(0.1)`.

Times are `time.Time` and `*time.Time`. They support presence and omission controls, conditional presence, sibling comparisons, typed nested paths, and slice/map traversal. Presence uses comparison with Go's `time.Time{}` zero value. A zero instant with a non-UTC location can still be a nonzero Go value. A non-nil pointer is present even when it points to zero; `omitzero` also checks the pointed-to value.

Time comparisons use `time.Time.Compare`. Equal instants compare equal across time zones. They preserve Go's monotonic-clock comparison behavior when both values contain monotonic readings. The rules `gt`, `gte`, `lt`, and `lte` without arguments compare against the current UTC wall time. Each rule samples the clock when it runs, so a result can change as time passes. Nil time pointers skip value rules; add `required` to require a pointer.

Nested time paths use ordinary structs and struct pointers, such as `gtcsfield=Window.Start`. A nil referenced value or intermediate pointer fails equality and ordering checks; `necsfield` passes. Missing or incompatible paths fail generation. `eqfield` and the other sibling rules retain their documented nil-sibling policy. Times do not support literal bounds, `min`, `max`, `len`, `eq`, `ne`, uniqueness, time map keys, or named time aliases. Nested slices of time values or time pointers can use container checks without `dive`; their contents are checked only after `dive`.

Duration bounds accept Go duration text, such as `min=500ms,max=2h`, or signed integer nanoseconds. Comparisons use exact integer nanoseconds. Sibling duration fields must have the same type. For models with duration checks, `DecodeJSON` selects the standard nanosecond option. Duration JSON values are signed integers without fractions or exponents.

Fixed arrays, such as `[3]uint16`, have a constant length. Length rules compare that length, so the Go compiler evaluates them at build time. An array is present when any element is present. Elements use the conditional presence rules below, so `[2]string{"", ""}` is absent. Pointers to arrays are not supported. `DecodeJSON` requires a JSON array with exactly the array length. Byte arrays, such as `[32]byte`, decode from base64 text, as in `encoding/json/v2`.

String length rules count Unicode code points and reject invalid UTF-8. They do not count displayed characters or normalize text. Length arguments must be nonnegative integers. All bounds are literal values.

### Conditional presence

These rules test the presence of a field when other fields match a condition.

| Rule | Condition that activates the presence check |
|---|---|
| `required_if=Field value ...`, `excluded_if=Field value ...` | All field/value pairs match. |
| `required_unless=Field value ...`, `excluded_unless=Field value ...` | No field/value pair matches. |
| `required_with=Field ...`, `excluded_with=Field ...` | At least one named field is present. |
| `required_with_all=Field ...`, `excluded_with_all=Field ...` | All named fields are present. |
| `required_without=Field ...` | At least one named field is absent. |
| `excluded_without=Field` | The named field is absent. This rule accepts one field. |
| `required_without_all=Field ...`, `excluded_without_all=Field ...` | All named fields are absent. |
| `skip_unless=Field value ...` | All field/value pairs match. This rule has the same presence check as `required_if`. It does not skip later rules. |

An active `required_` rule requires a present value. An active `excluded_` rule requires an absent value. A nonzero scalar or time value, non-nil pointer, non-nil slice/map, or array with a present element is present. Float `-0` is absent and NaN is present. An empty non-nil slice/map is present for these conditional rules. The plain `required` rule still requires a nonempty slice. A value struct is present when any of its declared fields is nonzero, including fields with `velo:"-"`.

Field names refer to the parent struct. Dot paths can cross ordinary structs and struct pointers, such as `required_if=Parent.Mode active`. A nil intermediate pointer makes the referenced field absent and prevents an equality match. Fields with `velo:"-"` can supply conditions. Rules after `dive` can refer to fields of the slice's parent struct.

Put strings with spaces in single quotes: `required_if=Mode 'active user'`. Use `''` for an empty string. Boolean values must be `true` or `false`. Signed integer and duration comparisons use signed integer literals; durations use nanoseconds. Unsigned comparisons use nonnegative integer literals. Float comparisons use finite numeric literals. Slice/map comparisons accept a nonnegative length or `nil`. Array comparisons accept a nonnegative length. Pointer comparisons accept `nil` or a value of the underlying scalar type. For string pointers, `nil` matches both a nil pointer and the text `"nil"`. For boolean pointers, `nil` matches a nil pointer or `false`. These two cases follow the peer library. Numeric pointer checks against `nil` safely test pointer absence, including when the peer library would panic on a non-nil value.

Generation rejects missing fields, map or index paths, unsupported types, malformed arguments, and repeated field names in `required_if`. The other pair rules permit repeated names, so `required_unless=Mode one Mode two` permits either value. Conditional checks run in tag order, including for nil target pointers. An earlier omission control can skip them.

### Text and formats

These rules apply to strings, including non-nil string pointers. The [helper table](#helper-functions) defines their exact acceptance and empty-input behavior.

| Category | Rules |
|---|---|
| ASCII and Unicode characters | `ascii_alnum`, `alpha`, `alphanum`, `alphaspace`, `alphanumspace`, `alphaunicode`, `alphanumunicode`, `ascii`, `printascii`, `multibyte` |
| Text representations | `hex`, `slug`, `number`, `numeric`, `boolean` |
| Encodings | `base64`, `base64url`, `base64rawurl`, `base32`, `url_encoded`, `html`, `html_encoded`, `datauri`, `jwt` |
| Digests and object IDs | `md4`, `md5`, `ripemd128`, `ripemd160`, `tiger128`, `tiger160`, `tiger192`, `sha256`, `sha384`, `sha512`, `mongodb` |
| Colors | `hexcolor`, `rgb`, `rgba`, `hsl`, `hsla`, `cmyk` |
| Checksums and identifiers | `luhn_checksum`, `credit_card`, `isbn`, `isbn10`, `isbn13`, `issn`, `ssn`, `ein`, `cve`, `urn_rfc2141`, `urn_rfc8141`, `mac`, `cron` |
| Services and accounts | `origin`, `hostname_port`, `dns_rfc1035_label`, `mongodb_connection_string`, `bic`, `bic_iso_9362_2014`, `eth_addr`, `eth_addr_checksum`, `btc_addr`, `btc_addr_bech32`, `spicedb` |
| Countries and currencies | `iso3166_1_alpha2`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu`, `country_code`, `eu_country_code`, `iso3166_2`, `iso4217`, `postcode_iso3166_alpha2`, `postcode_iso3166_alpha2_field`, `timezone` |
| Case | `lowercase`, `uppercase` |
| Identifiers and dates | `uuid`, `uuid_rfc4122`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid5`, `uuid5_rfc4122`, `ulid`, `semver`, `json`, `date`, `datetime` |
| Addresses | `email`, `url`, `https_url`, `http_url`, `uri`, `hostname`, `hostname_rfc1123`, `fqdn`, `e164`, `ip`, `ipv4`, `ipv6`, `cidr`, `cidrv4`, `cidrv6` |
| Socket addresses | `ip_addr`, `ip4_addr`, `ip6_addr`, `tcp_addr`, `tcp4_addr`, `tcp6_addr`, `udp_addr`, `udp4_addr`, `udp6_addr`, `unix_addr` |
| Geography | `latitude`, `longitude` |

`latitude` and `longitude` also apply to integers and floats. They check -90 to 90, or -180 to 180; NaN fails. `port` applies to integers and requires 1 to 65535. `luhn_checksum`, `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu`, `country_code`, and `eu_country_code` also apply to integers, and `iso4217_numeric` applies only to integers. `json` also applies to byte slices. go-playground rejects these values in the same way. These rules match go-playground for every string: the format rules from `url` to `longitude`, the encoding, digest, color, checksum, identifier, service, account, country, currency, postcode, time zone, and socket address rules, `alphaspace`, `alphanumspace`, and `multibyte`. `uuid4` and `http_url` keep Velo's own contracts.

String matching rules are case-sensitive, except `eq_ignore_case` and `ne_ignore_case`:

| Rule | Behavior |
|---|---|
| `contains=text`, `excludes=text` | Requires or forbids a literal substring. |
| `containsany=chars`, `excludesall=chars` | Requires at least one, or forbids all, of the given Unicode characters. |
| `startswith=text`, `endswith=text` | Requires a literal prefix or suffix. |
| `startsnotwith=text`, `endsnotwith=text` | Forbids a literal prefix or suffix. |
| `containsrune=c`, `excludesrune=c` | Requires or forbids one Unicode character. The argument must be one valid character other than U+FFFD. |
| `eq_ignore_case=text`, `ne_ignore_case=text` | Requires or forbids text that equals the argument under Unicode case folding, as `strings.EqualFold` compares. |

String matching arguments must be nonempty tag text. As in go-playground, write a comma as `0x2C` and a pipe as `0x7C` in an argument. Velo decodes these escapes in every argument and in each `oneof`, `noneof`, `oneofci`, and `noneofci` alternative.

See the [rule examples](examples/rules) for models that use these tags. Similar names do not imply full compatibility with go-playground/validator. For example, Velo's `required` rejects empty slices, and `AppendIssues` reports every failed rule on a field. See the [fixed contract differences](docs/upstream-matrix.md#fixed-contract-differences).

### Method rules

`validateFn` runs your own method inside `Check`, `Validate`, `ValidateAll`, and `AppendIssues`. Velo's speed and allocation figures cover only Velo's code, not your method. Generation fails when the method is missing, when its signature differs, or when the field type has no declared name. It also fails when the method is one that Velo generates for a selected model, such as `Validate`, because that call would only repeat the model's own rules. Name another method in that case, such as `validateFn=Valid`.

### File-system rules

`file`, `filepath`, `dir`, `dirpath`, `uds_exists`, `image`, and `mimetype` apply to strings and read the file system. The [helper table](#helper-functions) defines their acceptance, which matches go-playground. `image` and `mimetype` also read the first 4096 bytes of the file. Each check makes a system call and can allocate. The result depends on the machine and the working directory, and it can change between two calls. Do not use these rules as the only access check before you open a file. Write the tag only when the model must check the local file system.

`mimetype=image/png` requires a file of that type, and `mimetype=image/*` requires a file of any of the 35 image types that `velo.ImageType` names. go-playground uses the third-party mimetype library for all of its types. Velo has no dependencies, so it detects only image types. Generation fails for other types, such as `mimetype=text/plain`, for an image type that mimetype never detects, such as `image/x-bmp`, and for `mimetype=image`, which go-playground never matches.

### OR rules

`|` joins rules into an OR group, as in go-playground. `velo:"rgb|rgba|len=10"` passes when one alternative passes. Each alternative is a rule with its usual argument, such as `eq=1|gte=5`. A failed group reports one issue. Its rule is the group text, such as `eq=1|gte=5`, which is also go-playground's tag.

The enum rules are an exception: in `oneof=a|b`, `|` separates the values, so an enum rule cannot be an alternative. Omission controls, `required`, `isdefault`, the conditional rules, `dive`, `keys`, and `endkeys` cannot be alternatives either. Each alternative has its own bounds, so `min=5|max=3` is valid.

### Pointers and nested models

Nil scalar and time pointers skip value rules. `required` checks pointer presence, so pointers to `0`, `false`, or `""` satisfy it. A `*int` with `velo:"required,min=0,max=130"` requires a value and accepts zero.

Sibling comparisons use the underlying scalar values or time instants. The sibling can be any field, also a field with `velo:"-"`. A nil left pointer skips the comparison. A non-nil left value fails when the sibling pointer is nil. Both fields must have the same basic type or time type. A `Role` field can compare with a `string` field. A `uint8` field cannot compare with a `uint16` field.

Omission controls take effect at their position in the tag. Earlier failures remain. Later rules, `dive`, and nested traversal are skipped when the control matches. For example, `omitempty,required,min=2` accepts an empty string; `required,omitempty,min=2` rejects it with `required`. A non-nil empty slice is still checked after `omitempty` or `omitnil`. It is skipped after `omitzero`. Ordinary value structs and times support both `omitempty` and `omitzero`. Ordinary struct pointers do not support `omitzero`. Generation rejects unsupported assertions even when an omission control could skip their runtime checks.

Nested ordinary value structs are visited unless an omission control, a failed `required` or `isdefault`, or `structonly` skips them. Nested struct pointers are visited when non-nil; add `required` to require the pointer. go-playground checks no element of a slice or array without `dive`. Velo requires `dive` when an element can hold a struct with rules, so that those rules are not skipped silently. Other slices and arrays, such as `[][]string` or slices of structs without rules, can use container checks and `unique` without `dive`; their elements are checked only after `dive`.

For example, `velo:"min=1,max=8,unique,dive,oneof=go|api|simd"` checks the slice length and uniqueness, then checks each string against the alternatives.

### Embedded structs

An embedded struct without a JSON name follows `encoding/json/v2`: JSON promotes its members into the parent object. Their issue paths use the parent path. For example, `type Create struct { Entity; Title string }` reports a missing `Entity.ID` at `/id`, not `/Entity/id`. An embedded struct with a JSON name, such as ``Point `json:"origin"` ``, stays a nested object at `/origin`.

- An embedded struct pointer is visited when non-nil. `DecodeJSON` allocates it only when the body contains one of its members.
- Unexported embedded structs are supported. Pointers to them are not, because JSON cannot allocate them.
- Sibling and conditional rules find promoted fields with the Go selector rules, so the shallowest field wins. If the path to a promoted field passes a nil embedded pointer, a conditional rule treats the field as absent, and a sibling comparison fails, as for a nil sibling pointer. go-playground panics in both cases.

Generation fails when two promoted fields share a JSON name, when a rule names an ambiguous promoted field, when an embedded field without a JSON name is not an ordinary struct, or when that field has rules of its own. The [field type examples](examples/rules/types.go) show embedded structs.

### Unexported fields

go-playground and JSON ignore unexported fields, so they cannot have rules. A rule cannot refer to an unexported field, because go-playground cannot read every unexported value. An unexported field still counts for the presence of its struct, as go-playground's `reflect.Value.IsZero` counts it. For example, `required` passes for `Wrapper{note: "x"}` when `note` is the only field.

### Maps

Map keys can be `string`, `int`, `int64`, `time.Duration`, or `bool`. Named and sized key types are not supported. Values can be supported scalars, scalar pointers, times, ordinary structs, struct pointers, slices, arrays, or nested maps. Container checks use map length or nil state. An empty non-nil map satisfies `required`. Values are visited only after `dive`.

For example, `velo:"min=1,dive,keys,min=1,endkeys,required"` checks the map length, then checks each key and value. `keys` must directly follow `dive` and must have a matching `endkeys`. With only key rules, struct values and non-nil struct pointers still use their own tags. Slice, array, and map values need their own `dive` to visit their contents.

`Validate` and `AppendIssues` visit keys in ascending order. Strings use Go string order. Integers and durations use numeric order. Boolean keys visit `false` before `true`. Key checks come before value checks for each entry. `Check` can use unsorted iteration because it returns only acceptance. Keys form JSON Pointer segments; `/` and `~` become `~1` and `~0`. A key error and a value error can share the same path. The methods do not change the map.

Maps with `any` values support container checks, conditional presence, omission controls, and key-only validation. They do not support value `dive` assertions or `unique`. Those requests fail generation. Map index paths, unsupported key types, and `unique=Field` remain unsupported. The [map examples](examples/rules/maps.go) show nested traversal and scalar-pointer uniqueness.

### Supported models and limits

The generator supports ordinary structs, embedded structs, the scalar and time types listed above, slices, fixed arrays, maps in the scope above, and pointers to scalars or structs. Nested models can be in the current package or an imported package. Imported rules are expanded into the caller's generated code. Imported models need no generated methods, and the generator does not write into dependencies. Regenerate callers when imported models or tags change.

Generation fails for unsupported field types, rules, invalid bounds, or recursive models. The following features are not supported:

- Generic types, including embedded generic types.
- Embedded types other than structs, unless the field has a JSON name.
- Named types over `time.Time`, pointers, functions, channels, or interfaces.
- Pointers to pointers, slices, arrays, or maps.
- Custom callbacks other than `validateFn`, rule registration, and regex tags.
- JSON `inline`, `unknown`, and quoted-name tags.
- Dot-imported models.

Selected models must not already define `Check`, `Validate`, `ValidateAll`, `AppendIssues`, or `DecodeJSON` methods. Unsupported assertions are never silently skipped.

## Generation workflow

### Generate across files and packages

The generation directive scans the current package. Models and nested structs can be in separate files. Velo selects package-level structs with `velo` field tags and writes one `velo.gen.go` per matching package. No file or type list is required.

A `velo:""` or `velo:"-"` field tag can select an otherwise untagged wrapper. Untagged structs are validated when reached through a selected model. Packages without selected models need no output.

To generate for a package tree directly:

```sh
go run github.com/happytoolin/velo/cmd/velogen ./...
```

Discovery follows the active Go build configuration, including `GOFLAGS`, `GOOS`, and `GOARCH`. Test files are excluded. Generation is limited to the main module or modules in the active workspace. Regenerate when models, imported models, tags, or build configuration change.

The generator checks all selected packages before writing. It preserves handwritten files, leaves unchanged output in place, and removes its obsolete output when a package no longer has selected models.

### Generator options

Place flags before package patterns. With no package pattern, the generator uses the current package.

| Flag | Purpose |
|---|---|
| `-check` | Reports missing, stale, or obsolete output without writing files. |
| `-type Signup,Payload` | Selects named roots explicitly. Each name must exist in each selected package. |
| `-output validation.gen.go` | Sets the output filename in each package. Default: `velo.gen.go`. |
| `-runtime import/path` | Overrides the runtime import for a fork. Default: `github.com/happytoolin/velo`. |

Keep one generated output file per package. See the [generation guide](docs/usage.md#generate-across-a-package-tree) for build selection.

### Check generated files in CI

Commit generated files with their models. Use this command to detect stale output:

```sh
go run github.com/happytoolin/velo/cmd/velogen -check ./...
go test ./...
```

## Typed JSON boundary

Generated methods validate Go values after decoding. For strict JSON input, use Go's `encoding/json/v2` package:

```go
var request *Signup
if err := json.Unmarshal(body, &request, json.RejectUnknownMembers(true)); err != nil {
    return err // Import json from encoding/json/v2.
}
return request.Validate()
```

The fresh pointer preserves a root `null` as nil, which the validator rejects. The explicit option rejects unknown fields. The parser's defaults reject duplicate names and invalid UTF-8.

For a non-null object model, call the generated decoder directly:

```go
var request Signup
if err := request.DecodeJSON(body); err != nil {
    return err
}
return request.Validate()
```

`DecodeJSON` decodes a root `null` into a zero-value model. Use the pointer form above when a root `null` must remain nil.

Native `required` checks a Go value, not JSON property presence. Decoding can map a missing or null scalar to zero. Scalar pointers preserve a supplied zero value, but both missing and null values decode to nil. Integer decoding follows the Go decoder rather than JSON Schema's mathematical integer rules. Use the schema API when these distinctions are part of your input contract.

## JSON Schema rules

### Supported subset

Velo supports the following subset of JSON Schema 2020-12. Unsupported keywords cause a compile error.

| Keyword | Supported behavior |
|---|---|
| `$defs` | Named schemas for reuse. Every definition is checked at compile time, including unused definitions. |
| `$ref` | Local JSON Pointer fragments such as `#/$defs/address`, including percent escapes. References can target the root, `$defs`, `properties`, or `items` schema locations. Sibling assertions also apply. |
| Boolean schemas | `true` accepts any strict JSON value. `false` rejects every value. |
| `type` | `object`, `array`, `string`, `number`, `integer`, `boolean`, `null`; or a nonempty array of distinct type names. |
| `properties` | Named child schemas. Names compare after JSON decoding, with case preserved. |
| `required` | Unique property names. Tests presence, including properties with null, false, zero, or empty values. |
| `additionalProperties` | Boolean only. `false` closes the object to names declared in `properties`. Defaults to `true`. |
| `items` | One schema for every array element. Boolean schemas are allowed. |
| `minimum`, `maximum` | Inclusive exact numeric bounds. |
| `exclusiveMinimum`, `exclusiveMaximum` | Exclusive exact numeric bounds. Values must be numbers. |
| `minLength`, `maxLength` | Unicode code-point counts after decoding escapes. |
| `minItems`, `maxItems` | Array lengths. |
| `minProperties`, `maxProperties` | Object member counts. |
| `enum` | Scalar alternatives: string, number, boolean, or null. Exact numeric equality. An empty enum rejects everything. |

Length and count bounds must be nonnegative mathematical integers. Decimal spellings such as `2.0` are allowed. Keywords apply only to their matching instance type. For example, `minimum` alone does not reject a string; add `type` to require a number. There is no coercion, default insertion, string normalization, or implicit nonempty constraint. Contradictory bounds compile and reject values of the affected type.

The compiler accepts these annotations: `$comment`, `title`, `description`, `default`, `examples`, `deprecated`, `readOnly`, and `writeOnly`. They do not change acceptance. `$schema`, when present, must be `https://json-schema.org/draft/2020-12/schema`.

**Every other keyword causes a compile error**, including unknown extension names and misspelled keywords. This includes `$id`, `$anchor`, `$dynamicRef`, composition and conditional rules, regex, `format`, `multipleOf`, `uniqueItems`, tuple arrays, and unevaluated-member rules. Schema-valued `additionalProperties` and object/array enum alternatives also cause compile errors. Unsupported assertions are rejected even below `items` or an optional property. The native format predicates have different contracts and are not substituted for JSON Schema formats.

### Local references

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

References never read files or use the network. Remote references, named anchors, missing targets, and targets outside supported schema locations cause a compile error. Recursive data schemas are supported through `properties` and `items`. A cycle made only of `$ref` edges is rejected because it does not advance into a child instance. Reference chains are limited to 256 edges.

Reference assertions run before sibling assertions. Each schema keeps its own `additionalProperties` scope. Definitions do not declare properties. When a reference has assertion siblings, validation reads that value for each schema; it does not merge their rules. This can add work for large nested values. References with no assertion siblings use the normal streaming path.

### Exact numbers and strict input

The standard `encoding/json/jsontext` parser checks syntax, duplicate decoded member names, UTF-8, and Unicode escapes. The entire body must contain exactly one JSON value. Unknown property values and the tail after a schema failure still receive strict syntax checks. Unpaired surrogate escapes are rejected.

Numbers never pass through `float64`. Velo compares normalized decimal digits and exponents. `18`, `18.0`, and `1.8e1` are the same integer. `9007199254740993` stays distinct from `9007199254740992`. Large exponents use `math/big.Int` for the exponent alone; Velo does not allocate a power of ten. Negative zero equals zero. Number precision and exponent magnitude have no fixed numeric limit.

The parser allows at most 10,000 nested containers. Compilation allows 256 nested subschemas below the root. There is no byte-size limit in this API. Callers must bound request and schema sizes at their input boundary. Memory and CPU use still grow with input size; an issue limit is not an input-work limit.

### Issues and order

`ValidateJSON` returns a `velo.Issue` or nil. `AppendIssues` preserves existing entries. Its limit counts only new issues; zero means unlimited and a negative value returns the destination unchanged without reading the body. All modes have the same acceptance and first-error order.

Paths are JSON Pointers. Rules use the schema keyword, such as `type`, `minimum`, or `required`. A boolean false schema uses `false`. Syntax errors produce one `json` issue at the parser's path and replace this call's schema issues. Existing caller entries remain. Issues contain no rejected values and remain valid after later calls.

The traversal order is fixed:

1. Apply `$ref`, if present, then check the sibling boolean schema or `type`. A type failure stops the remaining rules within that schema. Reference siblings remain independent.
2. Check `enum`, then scalar bounds in keyword name order.
3. Visit object members in input order, or array items in index order. An undeclared member of a closed object reports `additionalProperties` at the member path.
4. Report missing properties in `required` array order, at the missing member path.
5. Check container bounds in keyword name order.

All failed applicable bounds can produce issues. Reordering object members can change which issue comes first. Reordering schema keyword members cannot. Once an issue limit is reached, further schema diagnostics stop, but syntax checking continues.

See the [API tests and example](schema_test.go) and the [request corpus](testdata/schema-requests.json). The [consumer comparison](docs/consumer-validation.md) measures schema validation against two other libraries.

## Performance

Velo's benchmarks separate validation of decoded values from complete decode-and-validate calls. The following request cases include strict JSON decoding and collection of all issues. Both validators return the same ordered paths and rules, use warmed validation state, and reuse the output buffer.

| Valid request | Velo ns/op | go-playground ns/op | Speed ratio | Allocations: Velo / go-playground |
|---|---:|---:|---:|---:|
| Text, 12 fields | 976.5 | 2,791.0 | 2.86× | 1 / 13 |
| Bounds, 13 fields | 956.9 | 2,269.0 | 2.37× | 1 / 22 |
| Batch, 3 nested entries | 2,191.0 | 4,160.0 | 1.90× | 4 / 40 |

These are medians of five 200 ms samples on **Apple M4, Go 1.27.1, darwin/arm64**, with `GOMAXPROCS=1`, measured on 26 September 2026. The comparison uses go-playground/validator v10.30.5. Across all nine valid, invalid, and mixed cases, Velo was 1.82–2.94× faster. These are synthetic workloads, not a general speed guarantee. Go-playground supports more features. See the [current full comparison](docs/current-comparison-2026-09-26.md) and the [contract differences](docs/upstream-matrix.md#fixed-contract-differences).

With generated `DecodeJSON` and all-issue collection, the **median peer/Velo time ratio was 4.29× across 15 complete-request cases**. The standard decoder path measured 2.37× in the same run. Flat models gained most. Nested models use the standard decoder and showed little change. The generated path uses more memory on flat models. See the [generated JSON decoding report](docs/native-generated-json-decode-2026-09-26.md) for every case, allocations, and limits.

A separate eight-field integer fixture measured generated `Check` at **2.365 ns/op with zero allocations** for valid input. That is validation alone. The measured optimization did not establish a gain for diagnostics or complete JSON requests. See the [performance log](docs/performance-log.md#september-2026).

Further comparisons include checkout and partial-update requests, JSON Schema libraries, and alternatives to generation:

| Report | Coverage |
|---|---|
| [Generated JSON decoding](docs/native-generated-json-decode-2026-09-26.md) | Complete native request speed, allocation cost, and strict decode checks. |
| [Upstream rule matrix](docs/upstream-matrix.md) | Pinned go-playground input cases, core checks, support gaps, per-rule speed and allocations. |
| [Performance log](docs/performance-log.md) | Kept, removed, and rejected speed changes, with measured gains and costs. |
| [Request comparison](docs/current-comparison-2026-09-26.md) | Native and schema request measurements from 26 September 2026. |
| [Consumer and schema comparison](docs/consumer-validation.md) | Request fixtures, go-playground, Tekuri v6.0.3, and GoJSONSchema v1.2.0. |
| [Generation and runtime approaches](docs/validation-approaches.md) | Generated checks and alternative implementations, including preparation costs. |

The reports include contracts, medians, and reproduction steps. Run comparisons on your deployment hardware before using these numbers for capacity planning.

## Examples

Run these commands from a clone of the repository:

| Example | Command | Covers |
|---|---|---|
| [Native structs](examples/native/main.go) | `go run ./examples/native` | Generated methods, sibling comparisons, and typed errors. |
| [JSON Schema](examples/jsonschema/main.go) | `go run ./examples/jsonschema` | An embedded schema, exact numbers, arrays, and strict parsing. |
| [HTTP handler](examples/http/main.go) | `go run ./examples/http` | Startup compilation, body limits, and JSON error responses. |

The [example guide](examples/README.md) includes expected output and HTTP requests. The [rule catalog](examples/rules) and [consumer fixtures](examples/consumer) cover more tags, imported models, scalar pointers, checkout requests, and partial updates.

## Development

After changing generator source or models, regenerate before running checks:

```sh
go generate ./...
sh scripts/check.sh    # generated files, staticcheck, tests, race tests, and vet in every module
sh scripts/fuzz.sh     # every fuzz target, 10 seconds each
```

The [code map](docs/code-map.md) explains the generator, schema runtime, and upstream comparison files.

The [CI workflow](.github/workflows/ci.yml) runs the same two scripts for the root module and all three benchmark modules. Run correctness and fuzz checks separately from timing. The benchmark reports list their timing commands.

Before you start speed work, read the rules at the end of the [performance log](docs/performance-log.md).
