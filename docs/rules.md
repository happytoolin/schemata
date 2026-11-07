# Struct rules

Use comma-separated rules in a `velo` field tag. Rules before `dive` apply to the slice, array, or map; rules after it apply to each element. Maps can use `keys` and `endkeys` to select key rules.

## Values, bounds, and collections

| Rule | Supported values | Behavior |
|---|---|---|
| `required` | Scalars, times, slices, arrays, maps, scalar pointers, ordinary structs, struct pointers, `any` values | Requires a nonempty string, a nonzero number or Go time value, `true`, an array with a present element, a non-nil slice, map, pointer, or `any` value, or a value struct with a present field. As in go-playground, an empty non-nil slice passes; add `min=1` to require an element. A pointer to a slice or map also needs a non-nil slice or map. On a value struct, Velo works as go-playground does with `WithRequiredStructEnabled`, and checks nested values only when the struct is present. |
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
| `isdefault` | Scalars, times, scalar pointers, slices, arrays, maps, ordinary structs, struct pointers, `any` values | Requires a value that the conditional rules see as absent: zero, nil, or a struct with no present field. A non-nil pointer fails, even when it points to zero. Nested values are checked only when the value is default. Float `-0` is zero and NaN is a value, as in go-playground. |
| `finite` | Floats | Rejects NaN and infinities. |
| `unique` | Slices or arrays of strings, numbers, durations, bools, structs, or `any` values, or of pointers to scalars or structs; maps with scalar, scalar-pointer, or `any` values | Requires distinct values. Pointers compare their underlying values. Nil is distinct from a zero value. `any` values compare with Go `==`. Structs compare with Go equality, so every field must be comparable and no field can be an interface. |
| `unique=Field` | Slices or arrays of structs or struct pointers; scalars | On a slice or array, requires distinct values of the scalar or scalar-pointer field `Field` in each element. As in go-playground, a nil element and a nil field pointer give the same key. On a scalar, requires a value that differs from the sibling `Field`, which must have the same unnamed type. |
| `dive` | Slices, arrays, maps | Applies the following rules to elements or map values. Nested structs use their own tags. |
| `keys`, `endkeys` | Maps after `dive` | Applies the enclosed rules to map keys. Value rules follow `endkeys`. |
| `omitempty` | Scalars, times, scalar pointers, slices, arrays, maps, ordinary structs, struct pointers, `any` values | Skips later checks for a zero scalar, array, or value struct, or a nil pointer/slice/map/`any` value. A non-nil scalar pointer is present, even when it points to zero. |
| `omitzero` | Scalars, times, scalar pointers, slices, arrays, maps, ordinary structs | Skips later checks for a zero scalar, array, or value struct, a nil pointer, a pointer to a zero scalar, or an empty slice/map. |
| `validateFn`, `validateFn=Method` | Values of a declared named type, and pointers to them | Calls the method, by default `Validate`, as go-playground does. The method takes no arguments and returns one `bool` or `error`. `true` or a nil error passes. Velo does not keep the error text. A nil pointer fails the rule when it is the first rule, and skips the call otherwise. |
| `func=Name` | Supported values except `any` values and valuer types | Calls the function `Name` of the package with the value. `true` passes. An issue reports `Name`. See [function rules](#function-rules). |
| `structonly`, `nostructlevel` | Ordinary structs, struct pointers | Must be the last rule. `structonly` skips the nested fields but keeps the [struct-level rules](#struct-level-rules). `nostructlevel` skips both, as go-playground does. As in go-playground, a nil pointer fails the tag when no earlier rule checks it, such as `required`, or skips it, such as `omitempty`. |
| `omitnil` | Supported values | Skips later checks for a nil pointer, slice, map, or `any` value. Has no effect on value scalars, arrays, or value structs. |
| `-` | Fields | Skips the field, including nested checks. Use as the complete tag. |

Here, scalars are strings, integers, floats, `time.Duration`, and `bool`. Integers are `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, and `uintptr`, including `byte` and `rune`. Floats are `float32` and `float64`. Numbers are integers, floats, and `time.Duration`. Scalar pointers use the same value rules when non-nil. As in go-playground, a nil pointer fails its first rule, and Velo checks no other rule or nested value of it. These first rules check nil themselves: `omitempty`, `omitnil`, `omitzero`, and `isdefault` skip the pointer, `required` fails, and the conditional rules and a `func` rule of the pointer type run. After one of these rules, a later value rule skips a nil pointer. Put `omitnil` first for an optional pointer, such as `velo:"omitnil,min=1"`.

A named type uses the rules of its underlying type. For example, `type Role string` uses the string rules, `type Roles []Role` uses the slice rules, and `type Pair [2]string` uses the array rules. A named struct type, such as `type Admin User`, uses the tags of `User`. A named `time.Duration` type, such as `type Timeout time.Duration`, uses integer nanosecond bounds. go-playground also parses duration text only for `time.Duration`. A named type over `time.Time` is a time; see the time rules below. The [field type examples](../examples/rules/types.go) show these types.

Generated code converts named and sized values to `string`, `bool`, `int`, `int64`, `uint64`, or `float64` before each comparison. Thus a bound outside the field range is valid: `max=300` always passes for a `uint8`. Unsigned bounds must be nonnegative. A `float32` bound is rounded to `float32` precision, as in go-playground, so `max=0.1` accepts `float32(0.1)`.

Times are `time.Time`, named types over it such as `type Stamp time.Time`, and pointers to them. Generated code converts a named time to `time.Time`, as go-playground checks each type that converts to `time.Time` as a time. A named time has none of the methods of `time.Time`, so JSON reads it as an object, not as text. Times support presence and omission controls, conditional presence, sibling comparisons, typed nested paths, and slice/map traversal. Presence uses comparison with Go's `time.Time{}` zero value. A zero instant with a non-UTC location can still be a nonzero Go value. A non-nil pointer is present even when it points to zero; `omitzero` also checks the pointed-to value.

Time comparisons use `time.Time.Compare`. Equal instants compare equal across time zones. They preserve Go's monotonic-clock comparison behavior when both values contain monotonic readings. The rules `gt`, `gte`, `lt`, and `lte` without arguments compare against the current UTC wall time. Each rule samples the clock when it runs, so a result can change as time passes. Nil time pointers skip value rules; add `required` to require a pointer.

Nested time paths use ordinary structs and struct pointers, such as `gtcsfield=Window.Start`. A nil referenced value or intermediate pointer fails equality and ordering checks; `necsfield` passes. Missing or incompatible paths fail generation. `eqfield` and the other sibling rules retain their documented nil-sibling policy. Times do not support literal bounds, `min`, `max`, `len`, `eq`, `ne`, uniqueness, or time map keys. Nested slices of time values or time pointers can use container checks without `dive`; their contents are checked only after `dive`.

Duration bounds accept Go duration text, such as `min=500ms,max=2h`, or signed integer nanoseconds. Comparisons use exact integer nanoseconds. Sibling duration fields must have the same type. For models with duration checks, `DecodeJSON` selects the standard nanosecond option. Duration JSON values are signed integers without fractions or exponents.

Fixed arrays, such as `[3]uint16`, have a constant length. Length rules compare that length, so the Go compiler evaluates them at build time. An array is present when any element is present. Elements use the conditional presence rules below, so `[2]string{"", ""}` is absent. `DecodeJSON` requires a JSON array with exactly the array length. Byte arrays, such as `[32]byte`, decode from base64 text, as in `encoding/json/v2`.

String length rules count Unicode code points with `utf8.RuneCountInString`, as go-playground does. Each byte of invalid UTF-8 counts as one code point. They do not count displayed characters or normalize text. Length arguments must be nonnegative integers. All bounds are literal values.

## Conditional presence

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

An active `required_` rule requires a present value. An active `excluded_` rule requires an absent value. A nonzero scalar or time value, non-nil pointer, non-nil slice/map/`any` value, or array with a present element is present. Float `-0` is absent and NaN is present. An empty non-nil slice/map is present for these conditional rules, and for `required`. A pointer to a nil slice or map is absent. A value struct is present when any of its declared fields is nonzero, including fields with `velo:"-"`.

Field names refer to the parent struct. Dot paths can cross ordinary structs and struct pointers, such as `required_if=Parent.Mode active`. A nil intermediate pointer makes the referenced field absent and prevents an equality match. Fields with `velo:"-"` can supply conditions. Rules after `dive` can refer to fields of the slice's parent struct.

Put strings with spaces in single quotes: `required_if=Mode 'active user'`. Use `''` for an empty string. Boolean values must be `true` or `false`. Signed integer and duration comparisons use signed integer literals; durations use nanoseconds. Unsigned comparisons use nonnegative integer literals. Float comparisons use finite numeric literals. Slice/map comparisons accept a nonnegative length or `nil`. Array comparisons accept a nonnegative length. Pointer comparisons accept `nil` or a value of the underlying scalar type. For string pointers, `nil` matches both a nil pointer and the text `"nil"`. For boolean pointers, `nil` matches a nil pointer or `false`. These two cases follow the peer library. Numeric pointer checks against `nil` safely test pointer absence, including when the peer library would panic on a non-nil value.

Generation rejects missing fields, map or index paths, unsupported types, malformed arguments, and repeated field names in `required_if`. The other pair rules permit repeated names, so `required_unless=Mode one Mode two` permits either value. Conditional checks run in tag order, including for nil target pointers. An earlier omission control can skip them.

## Text and formats

These rules apply to strings, including non-nil string pointers. The [helper table](api.md#helper-functions) defines their exact acceptance and empty-input behavior.

| Category | Rules |
|---|---|
| ASCII and Unicode characters | `ascii_alnum`, `alpha`, `alphanum`, `alphaspace`, `alphanumspace`, `alphaunicode`, `alphanumunicode`, `ascii`, `printascii`, `multibyte` |
| Text representations | `hex`, `hexadecimal`, `slug`, `number`, `numeric`, `boolean` |
| Encodings | `base64`, `base64url`, `base64rawurl`, `base32`, `url_encoded`, `html`, `html_encoded`, `datauri`, `jwt` |
| Digests and object IDs | `md4`, `md5`, `ripemd128`, `ripemd160`, `tiger128`, `tiger160`, `tiger192`, `sha256`, `sha384`, `sha512`, `mongodb` |
| Colors | `hexcolor`, `rgb`, `rgba`, `hsl`, `hsla`, `cmyk`, `iscolor` |
| Checksums and identifiers | `luhn_checksum`, `credit_card`, `isbn`, `isbn10`, `isbn13`, `issn`, `ssn`, `ein`, `cve`, `urn_rfc2141`, `urn_rfc8141`, `mac`, `cron` |
| Services and accounts | `origin`, `hostname_port`, `dns_rfc1035_label`, `mongodb_connection_string`, `bic`, `bic_iso_9362_2014`, `eth_addr`, `eth_addr_checksum`, `btc_addr`, `btc_addr_bech32`, `spicedb` |
| Countries and currencies | `iso3166_1_alpha2`, `iso3166_1_alpha2_eu`, `iso3166_1_alpha3`, `iso3166_1_alpha3_eu`, `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu`, `country_code`, `eu_country_code`, `iso3166_2`, `iso4217`, `postcode_iso3166_alpha2`, `postcode_iso3166_alpha2_field`, `timezone` |
| Language tags | `bcp47_language_tag`, `bcp47_strict_language_tag` |
| Case | `lowercase`, `uppercase` |
| Identifiers and dates | `uuid`, `uuid_rfc4122`, `uuid3`, `uuid3_rfc4122`, `uuid4`, `uuid4_rfc4122`, `uuid5`, `uuid5_rfc4122`, `ulid`, `semver`, `json`, `date`, `datetime=layout` |
| Addresses | `email`, `url`, `https_url`, `http_url`, `uri`, `hostname`, `hostname_rfc1123`, `fqdn`, `e164`, `ip`, `ipv4`, `ipv6`, `cidr`, `cidrv4`, `cidrv6` |
| Socket addresses | `ip_addr`, `ip4_addr`, `ip6_addr`, `tcp_addr`, `tcp4_addr`, `tcp6_addr`, `udp_addr`, `udp4_addr`, `udp6_addr`, `unix_addr` |
| Geography | `latitude`, `longitude` |

`latitude` and `longitude` also apply to integers and floats. They check -90 to 90, or -180 to 180; NaN fails. `port` applies to integers and requires 1 to 65535. `luhn_checksum`, `iso3166_1_alpha_numeric`, `iso3166_1_alpha_numeric_eu`, `country_code`, and `eu_country_code` also apply to integers, and `iso4217_numeric` applies only to integers. `json` also applies to byte slices. go-playground rejects these values in the same way. Each rule with a go-playground name matches go-playground for every string. Velo uses go-playground's regular expressions and ports its code, so a rule has the same quirks. Only `ascii_alnum`, `hex`, `slug`, and `date` are Velo rules. `datetime=layout` accepts the text that `time.Parse(layout, s)` accepts. Without a layout, go-playground accepts only empty text, so `datetime` without an argument is a generation error.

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

See the [rule examples](../examples/rules) for models that use these tags. Similar names do not imply full compatibility with go-playground/validator. For example, Velo's `required` rejects empty slices, and `ValidateAll` reports every failed rule on a field. See the [fixed contract differences](benchmarks/upstream-matrix.md#fixed-contract-differences).

## Method rules

`validateFn` runs your own method inside `IsValid`, `Validate`, and `ValidateAll`. Velo's speed and allocation figures cover only Velo's code, not your method. Generation fails when the method is missing, when its signature differs, or when the field type has no declared name. It also fails when the method is one that Velo generates for a selected model, such as `Validate`, because that call would only repeat the model's own rules. Name another method in that case, such as `validateFn=Valid`.

## Function rules

`func=Name` calls a function of the package with the value. It is the Velo form of a go-playground custom validator from `RegisterValidation`:

```go
func unreserved(name string) bool { return name != "admin" && name != "root" }

type Account struct {
	Owner string `json:"owner" velo:"required,func=unreserved"`
}
```

- The function needs the signature `func(T) bool`, where `T` is the type of the checked value. After `dive`, `T` is the type of the elements or map values. Between `keys` and `endkeys`, `T` is the key type. A missing function or another signature fails generation.
- On a pointer, the function can take the pointer type or the type that the pointer points to. A function of the pointer type also gets a nil pointer, as a go-playground validator registered with `callValidationEvenIfNull`. A function of the pointed-to type is not called for a nil pointer. The nil pointer fails the rule when it is the first rule, as in go-playground, and skips it otherwise.
- An issue reports the function name, such as `unreserved`, as go-playground reports the name of a registered rule. A value can call more than one function, such as `func=a,func=b`.
- A failed function on a struct or a struct pointer skips the fields of that struct, as in go-playground. The generated code calls the function once for each check of the value.
- A [`VeloTag` method](#type-rules) can hold `func` rules, so that each value of its type calls the function.
- The function must be in the package of the generated code, because the generated code imports no model package. Generation fails for a `func` rule in a model or a `VeloTag` method of an imported package.
- The function gets only the value. A go-playground validator that reads the field name, the tag, the parent struct, or a context has no Velo form. Use a [`StructIssues` method](#struct-level-rules) for a rule across fields.

Velo's speed and allocation figures cover only Velo's code, not your function. The [type examples](../examples/rules/types.go) show function rules.

## Struct-level rules

A struct can check rules across its fields in a `StructIssues` method. It is the Velo form of go-playground's `RegisterStructValidation`:

```go
func (b Booking) StructIssues() []velo.Issue {
	if b.Guests != guestsInRooms(b.Rooms) {
		return []velo.Issue{{Path: "/guests", Rule: "booking_guests"}}
	}
	return nil
}
```

- `IsValid`, `Validate`, and `ValidateAll` call the method after the field rules of the struct, as go-playground does. This applies to the selected model and to every nested struct of that type that Velo visits.
- Write each issue path relative to the struct, such as `/guests`. The generated code adds the path of the struct, so a room at index 1 reports `/rooms/1/guests`. An empty path reports the struct itself.
- Return the issues in order, or nil when the struct passes. A nil result does not allocate, so `IsValid` stays free of allocations for valid input. `Validate` uses the first issue.
- `structonly` skips the field rules of a nested struct but still calls the method. `nostructlevel` skips both. A slice, array, or map of the type needs `dive`, as for a struct with field rules.
- The method can have a value or a pointer receiver. Another signature than `func() []velo.Issue` fails generation. The method also selects its struct when no field has a `velo` tag.

Velo's speed and allocation figures cover only Velo's code, not your method. go-playground's `RegisterStructValidationMapRules` has no Velo form: write those rules in the field tags. The [struct-level example](../examples/rules/structlevel.go) shows nested structs, `structonly`, and `nostructlevel`.

## Valuer types

A valuer directive names a type whose `Value` method gives the value that the rules check. It is the Velo form of go-playground's `RegisterCustomTypeFunc` with a function that calls `driver.Valuer`, such as `ValidateValuerType` in the go-playground tests:

```go
//velo:valuer Nickname
//velo:valuer sql.NullString

type Account struct {
	Nickname Nickname       `json:"nickname" velo:"required"`
	Email    sql.NullString `json:"email"`
	Phone    string         `json:"phone" velo:"required_without=Email"`
}
```

- The type needs the method `Value() (driver.Value, error)` of `database/sql/driver`. Name a type of the package, or an imported type such as `sql.NullString`. The directive applies to every model of the package, and a duplicate or malformed directive fails generation.
- The generated code calls `Value`. An error or a nil result is absent. A result of a basic type is absent when it is zero, a `time.Time` result when it equals `time.Time{}`, and a `[]byte` result when it is nil. A result of another type, which `driver.Value` does not allow, is present; go-playground reads it with reflection. [`velo.ValuerPresent`](api.md#helper-functions) holds this check.
- A valuer field, element, or map value supports `required`, `isdefault`, `omitempty`, and the conditional rules. The other rules depend on the dynamic type of the result, so generation fails for them.
- On an error or a nil result, go-playground fails the first rule unless it is `omitempty` or `isdefault`, and it skips the other rules. Velo does the same. A conditional rule then fails whatever its condition is: `required_without=Email` on a valuer fails on a nil result, also when `Email` is present.
- A conditional rule on another field can name a valuer field, as `Phone` names `Email` above. The rule reads the presence of the `Value` result. Generation fails for a rule that compares the result with a value, such as `required_if=Email x`, and for a path through a valuer, such as `Email.String`.
- A pointer to a valuer supports only the omission rules, because go-playground reads it in another way. Generation fails for a valuer type with rules of its own, because go-playground checks only the `Value` result.

Velo's speed and allocation figures cover only Velo's code, not your `Value` method. The [valuer example](../examples/rules/valuer.go) shows a local type and `sql.NullString`.

## File-system rules

`file`, `filepath`, `dir`, `dirpath`, `uds_exists`, `image`, and `mimetype` apply to strings and read the file system. The [helper table](api.md#helper-functions) defines their acceptance, which matches go-playground. `image` and `mimetype` also read the start of the file. Each check makes a system call and can allocate. The result depends on the machine and the working directory, and it can change between two calls. Do not use these rules as the only access check before you open a file. Write the tag only when the model must check the local file system.

`mimetype=image/png` requires a file of that type, and `mimetype=image/*` requires a file of any image type, as gabriel-vasile/mimetype detects it. Generation fails for an argument without a type and a subtype, such as `mimetype=image`, which go-playground never matches. As in go-playground, the detected type of a text file has a charset parameter, so `mimetype=text/plain` never matches and `mimetype=text/*` matches.

### Rules in the ext module

Seven rules need a library outside the standard library: `bcp47_language_tag`, `bcp47_strict_language_tag`, `eth_addr_checksum`, `image`, `mimetype`, `urn_rfc2141`, and `urn_rfc8141`. Generated code calls the [`github.com/happytoolin/velo/ext`](api.md#the-ext-module) module for them, and imports it only when a model uses one of them. The ext module requires the library versions of go-playground/validator v10.30.5: golang.org/x/text, golang.org/x/crypto, gabriel-vasile/mimetype, and leodido/go-urn. Add it to a module that uses these rules:

```sh
go get github.com/happytoolin/velo/ext@latest
```

The runtime module keeps no dependencies.

## OR rules

`|` joins rules into an OR group, as in go-playground. `velo:"rgb|rgba|len=10"` passes when one alternative passes. Each alternative is a rule with its usual argument, such as `eq=1|gte=5`. A failed group reports one issue. Its rule is the group text, such as `eq=1|gte=5`, which is also go-playground's tag.

The enum rules are an exception: in `oneof=a|b`, `|` separates the values, so an enum rule cannot be an alternative. Omission controls, `required`, `isdefault`, the conditional rules, `dive`, `keys`, and `endkeys` cannot be alternatives either. Each alternative has its own bounds, so `min=5|max=3` is valid.

An alternative can name one of go-playground's built-in aliases: `iscolor`, `country_code`, or `eu_country_code`. go-playground then reports another rule name, and Velo does the same:

- When the last alternative is an alias, the group reports that alias. `numeric|iscolor` reports `iscolor`.
- Otherwise the group reports its alternatives with each alias replaced by its rules. `iscolor|numeric` reports `hexcolor|rgb|rgba|hsl|hsla|cmyk|numeric`.

## Type rules

A named type can give the rules of each of its values in a `VeloTag` method. Velo applies them to each field, element, and map value of the type, also to a field without a tag:

```go
type Handle string

func (Handle) VeloTag() string { return "min=3,max=20,alphanum" }

type Account struct {
	Owner   Handle   `json:"owner" velo:"required"`
	Backup  *Handle  `json:"backup" velo:"omitnil"`
	Members []Handle `json:"members" velo:"max=3,dive"`
}
```

`Owner` checks `required` and then the three rules of `Handle`. go-playground has no such method. With go-playground, write `required,min=3,max=20,alphanum` in the tag.

- Velo reads the method at generation time and never calls it. The method needs the signature `VeloTag() string`, with a value or a pointer receiver. Its body must be one return statement with a string literal or a string constant of the package. Another method fails generation.
- The rules of the field come first, then the rules of the type. An omission rule of the field, such as `omitnil`, also skips the rules of the type, and `velo:"-"` skips both. For a slice, array, or map type, the rules of the type come before `dive`.
- The method holds only value rules. `required`, `isdefault`, the omission rules, the conditional rules, `dive`, `keys`, `endkeys`, `structonly`, `nostructlevel`, and the rules that read another field, such as `eqfield`, apply to a field, so they fail generation there.
- A rule in both the field tag and the method, such as `min`, fails generation. A rule that does not apply to the type, such as `alpha` on a `bool` type, fails generation for each field of the type.
- Only a named type that is not a struct can have the method. A struct gives its rules in its field tags and in a `StructIssues` method. A [valuer type](#valuer-types) cannot have the method.
- A slice, array, or map of the type needs `dive`, so the rules are not skipped silently. Without it, generation fails. This applies to map keys and map values of the type. After `dive`, keys and values have the rules of their types, also when the tag has rules for only one of them.
- The rules stay with the type in each package that uses it. `type Admin Handle` has no rules until it declares its own method, because a Go named type gets no methods from its underlying type.
- A failed rule of a type reports its own name, such as `min`. go-playground's `RegisterAlias` has no Velo form.

The [type examples](../examples/rules/types.go) show type rules.

## Pointers and nested models

Nil scalar and time pointers skip value rules. `required` checks pointer presence, so pointers to `0`, `false`, or `""` satisfy it. A `*int` with `velo:"required,min=0,max=130"` requires a value and accepts zero.

Sibling comparisons use the underlying scalar values or time instants. The sibling can be any field, also a field with `velo:"-"`. A nil left pointer fails the comparison when it is the first rule, and skips it otherwise. A non-nil left value fails when the sibling pointer is nil. Both fields must have the same basic type or time type. A `Role` field can compare with a `string` field. A `uint8` field cannot compare with a `uint16` field.

Omission controls take effect at their position in the tag. Earlier failures remain. Later rules, `dive`, and nested traversal are skipped when the control matches. For example, `omitempty,required,min=2` accepts an empty string; `required,omitempty,min=2` rejects it with `required`. A non-nil empty slice is still checked after `omitempty` or `omitnil`. It is skipped after `omitzero`. Ordinary value structs and times support both `omitempty` and `omitzero`. Ordinary struct pointers do not support `omitzero`. Generation rejects unsupported assertions even when an omission control could skip their runtime checks.

Nested ordinary value structs are visited unless an omission control, a failed `required` or `isdefault`, or `structonly` skips them. Nested struct pointers are visited when non-nil; add `required` to require the pointer. A nil struct pointer with a rule fails its first rule, unless that rule is an omission control or `isdefault`. go-playground checks no element of a slice or array without `dive`. Velo requires `dive` when an element can hold a struct with rules, so that those rules are not skipped silently. Other slices and arrays, such as `[][]string` or slices of structs without rules, can use container checks and `unique` without `dive`; their elements are checked only after `dive`.

For example, `velo:"min=1,max=8,unique,dive,oneof=go|api|simd"` checks the slice length and uniqueness, then checks each string against the alternatives.

Pointers to slices, arrays, and maps follow the scalar pointer rules. A nil pointer fails its first rule and skips `dive`. `required` requires a non-nil pointer to a non-nil slice or map. Other rules check the value that the pointer points to. For example, a `*[]string` with `velo:"required,min=1,dive,max=3"` rejects nil and `&[]string{}`, and checks each element of a non-empty slice.

A model can refer to its own type, directly or through other types, with a pointer, a slice, an array, or a map. The generator writes one helper function for each recursive type and method. For example, `type Node struct { Name string; Children []Node }` checks every level of the tree. The helpers pass the issue path as a `velo.Path` of parts and build its text only for an issue, so a valid tree builds no path. The parts of the first 16 levels stay on the stack. A deeper value can allocate the parts once for each doubling of the depth. A map with struct values, such as `map[string]Node`, copies each value to the heap, because Go cannot keep the copy on the stack across the recursive call. Use pointer values, such as `map[string]*Node`, to avoid this. A recursive type from another package causes a generation error. A nested type whose inline checks visit more than 128 fields also gets a helper function. So a type that many fields share, at many levels, does not make the generated code grow exponentially.

The generated code follows pointers without a cycle check, as go-playground does. A value whose pointers form a cycle, such as a list whose last node points to its first, recurses until the goroutine stack overflows. JSON decoding cannot make such a value.

## Embedded structs

An embedded struct without a JSON name follows `encoding/json/v2`: JSON promotes its members into the parent object. Their issue paths use the parent path. For example, `type Create struct { Entity; Title string }` reports a missing `Entity.ID` at `/id`, not `/Entity/id`. An embedded struct with a JSON name, such as ``Point `json:"origin"` ``, stays a nested object at `/origin`.

- An embedded struct pointer is visited when non-nil. `DecodeJSON` allocates it only when the body contains one of its members.
- Unexported embedded structs are supported. Pointers to them are not, because JSON cannot allocate them.
- Sibling and conditional rules find promoted fields with the Go selector rules, so the shallowest field wins. If the path to a promoted field passes a nil embedded pointer, a conditional rule treats the field as absent, and a sibling comparison fails, as for a nil sibling pointer. go-playground panics in both cases.

Generation fails when two promoted fields share a JSON name, when a rule names an ambiguous promoted field, when an embedded field without a JSON name is not an ordinary struct, or when that field has rules of its own. The [field type examples](../examples/rules/types.go) show embedded structs.

## Unexported fields

JSON ignores unexported fields, and go-playground checks them only with `WithPrivateFieldValidation`. Velo checks an unexported field only when it has a `velo` tag, so an untagged unexported field is never checked. A tagged unexported field follows the same rules as an exported field, and its issue path uses the Go name. An empty tag, such as ``limits limits `velo:""` ``, checks the struct in an unexported field without rules of its own. For example, `token string` with `velo:"len=8"` reports `/token` for `"1234"`.

- `DecodeJSON` never sets an unexported field. A JSON member with its name is an unknown member.
- A model from another package cannot have tagged unexported fields, because generated code cannot read them. Generation fails.
- A rule cannot refer to an unexported field, because go-playground cannot read every unexported value.
- An unexported field counts for the presence of its struct, as go-playground's `reflect.Value.IsZero` counts it. For example, `required` passes for `Wrapper{note: "x"}` when `note` is the only field.

The [type examples](../examples/rules/types.go) show unexported fields.

## Maps

Map keys can be strings, signed or unsigned integers of any size, `time.Duration`, `bool`, or named types of these. Float and time keys are not supported. After `dive`, the generated code names the key type, so a named key type of another package fails generation. Values can be supported scalars, scalar pointers, times, ordinary structs, struct pointers, slices, arrays, or nested maps. Container checks use map length or nil state. An empty non-nil map satisfies `required`. Values are visited only after `dive`.

For example, `velo:"min=1,dive,keys,min=1,endkeys,required"` checks the map length, then checks each key and value. `keys` must directly follow `dive` and must have a matching `endkeys`. With only key rules, struct values and non-nil struct pointers still use their own tags. Slice, array, and map values need their own `dive` to visit their contents.

`Validate` and `ValidateAll` visit keys in ascending order. Strings use Go string order. Integers and durations use numeric order. Boolean keys visit `false` before `true`. Key checks come before value checks for each entry. `IsValid` can use unsorted iteration because it returns only acceptance. Keys form JSON Pointer segments; `/` and `~` become `~1` and `~0`. A key error and a value error can share the same path. The methods do not change the map.

Map index paths, unsupported key types, and `unique=Field` on maps are not supported. The [map examples](../examples/rules/maps.go) show nested traversal and scalar-pointer uniqueness.

## Values of type any

A field, slice element, array element, or map value of type `any` or `interface{}` supports only rules that check whether the value is nil: `required`, `isdefault`, `omitempty`, `omitnil`, and the conditional rules. A non-nil value is present, even when it holds zero, as in go-playground. A slice, array, or map of `any` values also supports container checks and `unique`. `unique` compares the dynamic values with Go `==`, so `1` and `int64(1)` are distinct. A value whose type Go cannot compare, such as a slice, fails `unique`; go-playground panics on it.

Other rules need the dynamic type, which only reflection can read. Generation fails for them, also for `omitzero`, because go-playground skips a non-nil value that holds zero. For example, `Payload any` with `velo:"required"` rejects nil and accepts `0`, `""`, and `map[string]any{}`, and `velo:"min=1"` fails generation.

Velo does not visit a struct inside an `any` value. go-playground checks its tags. A non-nil `any` value that holds a nil pointer, slice, or map is present in Velo. go-playground treats it as absent. The [type examples](../examples/rules/types.go) show `any` values.

## Supported models and limits

The generator supports ordinary structs, embedded structs, the scalar and time types listed above, `any` values with presence rules, slices, fixed arrays, maps in the scope above, recursive models, and pointers to scalars, structs, slices, arrays, or maps. Nested models can be in the current package or an imported package. Imported rules are expanded into the caller's generated code. Imported models need no generated methods, and the generator does not write into dependencies. Regenerate callers when imported models or tags change.

Generation fails for unsupported field types, rules, or invalid bounds. The following features are not supported:

- Generic types, including embedded generic types.
- A tagged struct type declared as a Go type alias, such as `type Input = struct{...}`. A type alias can name a field type, such as `type Name = string`.
- Embedded types other than structs, unless the field has a JSON name.
- Named types over pointers, functions, channels, or interfaces.
- Pointers to pointers or to `any`.
- Recursive types from another package.
- Custom callbacks other than `validateFn`, `func`, `StructIssues`, and valuer types, rule registration, and regex tags.
- Checks of a part of a struct, such as go-playground's `StructPartial`, `StructExcept`, and `StructFiltered`. Declare a model with only the fields to check.
- JSON `inline`, `unknown`, and quoted-name tags.
- Dot-imported models.

Selected models must not already define `IsValid`, `Validate`, `ValidateAll`, or `DecodeJSON` methods or fields. Unsupported assertions are never silently skipped.

