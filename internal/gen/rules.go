package gen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/happytoolin/velo"
)

// negate returns the negation of the boolean expression expr. It removes a
// leading negation, also inside parentheses, instead of adding a second one,
// which staticcheck reports in generated code. The operand of a unary
// expression binds tighter than any binary operator, so the result can be part
// of a larger expression.
func negate(expr string) string {
	expr = strings.TrimSpace(expr)
	switch expr {
	case "true":
		return "false"
	case "false":
		return "true"
	}
	parsed, err := parser.ParseExpr(expr)
	if err != nil {
		return "!(" + expr + ")"
	}
	e := parsed
	for paren, ok := e.(*ast.ParenExpr); ok; paren, ok = e.(*ast.ParenExpr) {
		e = paren.X
	}
	// The expression starts at offset zero, so positions give offsets.
	if not, ok := e.(*ast.UnaryExpr); ok && not.Op == token.NOT {
		return expr[not.X.Pos()-parsed.Pos() : not.X.End()-parsed.Pos()]
	}
	return "!(" + expr + ")"
}

// parseRules reads the rules of tag.
func parseRules(tag string) ([]rule, error) {
	if tag == "" {
		return nil, nil
	}
	var rules []rule
	for text := range strings.SplitSeq(tag, ",") {
		r, err := parseRule(text)
		if err != nil {
			return nil, err
		}
		if len(r.alternatives) > 0 {
			if r, err = expandAlternatives(r); err != nil {
				return nil, err
			}
		}
		rules = append(rules, r)
	}
	return rules, checkDuplicates(rules)
}

// checkDuplicates fails when a rule occurs twice for the same value.
func checkDuplicates(rules []rule) error {
	seen := map[string]bool{}
	for _, r := range rules {
		if r.name == "dive" || r.name == "keys" || r.name == "endkeys" {
			clear(seen)
			continue
		}
		// A value can have more than one function.
		key := r.name
		if r.name == "func" {
			key += "=" + r.value
		}
		if seen[key] {
			return fmt.Errorf("duplicate rule %s", key)
		}
		seen[key] = true
	}
	return nil
}

// argumentEscapes are the escapes that go-playground decodes in an argument
// after it splits the tag, so an argument can contain a comma or a pipe.
var argumentEscapes = strings.NewReplacer("0x2C", ",", "0x7C", "|")

// parseRule reads one rule. "|" separates OR alternatives, except in an enum
// rule, which uses it to separate its values.
func parseRule(text string) (rule, error) {
	name, value, has := strings.Cut(text, "=")
	// go-playground keeps spaces in an argument, such as excludesall=@ and a space.
	if name == "" || strings.TrimSpace(name) != name || has && value == "" {
		return rule{}, fmt.Errorf("invalid rule %q", text)
	}
	if enumRule(name) {
		return rule{name: name, value: value}, nil
	}
	if !strings.Contains(text, "|") {
		if name == "func" {
			// An issue reports the function name, as go-playground reports
			// the name of a registered rule.
			return rule{name: name, value: value, report: value}, nil
		}
		return rule{name: name, value: argumentEscapes.Replace(value)}, nil
	}
	group := rule{name: text}
	for alternative := range strings.SplitSeq(text, "|") {
		name, value, has := strings.Cut(alternative, "=")
		if name == "" || has && value == "" {
			return rule{}, fmt.Errorf("invalid rule %q", text)
		}
		if omissionRule(name) || conditionalRule(name) || enumRule(name) || slices.Contains([]string{"dive", "keys", "endkeys", "required", "isdefault"}, name) {
			return rule{}, fmt.Errorf("%s cannot be an OR alternative", name)
		}
		group.alternatives = append(group.alternatives, rule{name: name, value: argumentEscapes.Replace(value)})
	}
	return group, nil
}

func enumRule(name string) bool {
	return name == "oneof" || name == "noneof" || name == "oneofci" || name == "noneofci"
}

// anyOf joins the conditions of OR alternatives. Each alternative has its
// own bounds, because one passing alternative is enough.
func (c *ruleContext) anyOf(g *generator, r rule) (string, error) {
	var parts []string
	for _, a := range r.alternatives {
		alternative := *c
		alternative.lower, alternative.upper = nil, nil
		condition, err := alternative.condition(g, a)
		if err != nil {
			return "", err
		}
		parts = append(parts, "("+condition+")")
	}
	return strings.Join(parts, " || "), nil
}

func hasChecksBeforeDive(rules []rule) bool {
	for _, r := range rules {
		if r.name == "dive" {
			return false
		}
		if !omissionRule(r.name) {
			return true
		}
	}
	return false
}

var stringRules = map[string]struct {
	function string
	ascii    bool
}{
	"ascii_alnum": {"ASCIIAlnum", true}, "hex": {"Hex", true}, "hexadecimal": {"Hexadecimal", true}, "slug": {"Slug", true},
	"email": {"Email", false}, "http_url": {"HTTPURL", false}, "ipv4": {"IPv4", true}, "ipv6": {"IPv6", false},
	"date": {"Date", false}, "datetime": {"DateTime", false}, "alpha": {"Alpha", true}, "alphanum": {"Alphanum", true},
	"alphaunicode": {"AlphaUnicode", false}, "alphanumunicode": {"AlphanumUnicode", false}, "ascii": {"ASCII", true},
	"printascii": {"PrintASCII", true}, "number": {"Number", true}, "numeric": {"Numeric", true}, "boolean": {"Boolean", true},
	"lowercase": {"Lowercase", false}, "uppercase": {"Uppercase", false},
	"url": {"URL", false}, "https_url": {"HTTPSURL", false}, "uri": {"URI", false}, "json": {"JSON", false},
	"uuid": {"UUID", true}, "uuid_rfc4122": {"UUID", true}, "uuid3": {"UUID3", true}, "uuid5": {"UUID5", true},
	"uuid4": {"UUID4", true}, "uuid3_rfc4122": {"UUID3RFC4122", true}, "uuid4_rfc4122": {"UUID4RFC4122", true},
	"uuid5_rfc4122": {"UUID5RFC4122", true}, "ulid": {"ULID", false},
	"e164": {"E164", true}, "semver": {"Semver", true}, "hostname": {"Hostname", true},
	"hostname_rfc1123": {"HostnameRFC1123", true}, "fqdn": {"FQDN", true}, "ip": {"IP", true}, "cidr": {"CIDR", true},
	"cidrv4": {"CIDRv4", true}, "cidrv6": {"CIDRv6", true}, "latitude": {"Latitude", true}, "longitude": {"Longitude", true},
	"base64": {"Base64", true}, "base64url": {"Base64URL", true}, "base64rawurl": {"Base64RawURL", true},
	"base32": {"Base32", true}, "html": {"HTML", false}, "html_encoded": {"HTMLEncoded", false},
	"url_encoded": {"URLEncoded", false}, "datauri": {"DataURI", false}, "multibyte": {"Multibyte", false},
	"jwt": {"JWT", true}, "alphaspace": {"AlphaSpace", true}, "alphanumspace": {"AlphanumSpace", true},
	"hexcolor": {"HexColor", true}, "rgb": {"RGB", true}, "rgba": {"RGBA", false}, "hsl": {"HSL", true},
	"hsla": {"HSLA", false}, "iscolor": {"Color", false}, "cmyk": {"CMYK", true}, "mac": {"MAC", true}, "luhn_checksum": {"LuhnChecksum", true},
	"credit_card": {"CreditCard", true}, "isbn": {"ISBN", true}, "isbn10": {"ISBN10", true}, "isbn13": {"ISBN13", true},
	"issn": {"ISSN", true}, "ssn": {"SSN", true}, "ein": {"EIN", true}, "cve": {"CVE", false}, "cron": {"Cron", false},
	"origin": {"Origin", false}, "hostname_port": {"HostnamePort", true}, "dns_rfc1035_label": {"DNSRFC1035Label", true},
	"mongodb_connection_string": {"MongoDBConnectionString", true}, "bic": {"BIC", true},
	"bic_iso_9362_2014": {"BIC2014", true}, "eth_addr": {"EthereumAddress", true}, "btc_addr": {"BitcoinAddress", true},
	"btc_addr_bech32": {"BitcoinBech32Address", true}, "iso3166_1_alpha2": {"CountryAlpha2", true},
	"iso3166_1_alpha2_eu": {"EUCountryAlpha2", true}, "iso3166_1_alpha3": {"CountryAlpha3", true},
	"iso3166_1_alpha3_eu": {"EUCountryAlpha3", true}, "iso3166_1_alpha_numeric": {"CountryNumeric", true},
	"iso3166_1_alpha_numeric_eu": {"EUCountryNumeric", true}, "country_code": {"CountryCode", true},
	"eu_country_code": {"EUCountryCode", true}, "iso3166_2": {"CountrySubdivision", true}, "iso4217": {"Currency", true},
	"eth_addr_checksum": {"EthereumAddressChecksum", true}, "timezone": {"TimeZone", false},
	"bcp47_language_tag": {"BCP47LanguageTag", false}, "bcp47_strict_language_tag": {"BCP47StrictLanguageTag", false},
	"ip_addr": {"IPAddr", true}, "ip4_addr": {"IP4Addr", true}, "ip6_addr": {"IP6Addr", true},
	// A port can be a service name from the system database, so these rules
	// do not promise ASCII text.
	"tcp_addr": {"TCPAddr", false}, "tcp4_addr": {"TCP4Addr", false}, "tcp6_addr": {"TCP6Addr", false},
	"udp_addr": {"UDPAddr", false}, "udp4_addr": {"UDP4Addr", false}, "udp6_addr": {"UDP6Addr", false},
	"unix_addr": {"UnixAddr", false}, "urn_rfc2141": {"URNRFC2141", true}, "urn_rfc8141": {"URNRFC8141", true},
	"file": {"File", false}, "filepath": {"FilePath", false}, "dir": {"Dir", false}, "dirpath": {"DirPath", false},
	"uds_exists": {"UnixSocketExists", false}, "image": {"Image", false},
}

// imageSubtypes are the image types that gabriel-vasile/mimetype v1.4.15
// detects. velo.FileImageType names the same types.
var imageSubtypes = []string{
	"apng", "avif", "bmp", "bpg", "gif", "heic", "heic-sequence", "heif", "heif-sequence", "jp2", "jpeg", "jpm", "jpx",
	"jxl", "jxr", "jxs", "png", "svg+xml", "tiff", "vnd.adobe.photoshop", "vnd.djvu", "vnd.dwg", "vnd.dxf",
	"vnd.radiance", "webp", "x-gimp-gbr", "x-gimp-pat", "x-icns", "x-icon", "x-portable-arbitrarymap",
	"x-portable-bitmap", "x-portable-graymap", "x-portable-pixmap", "x-xcf", "x-xpixmap",
}

// numberRules maps each code rule that also applies to integers to its
// integer helper. go-playground panics for other kinds.
var numberRules = map[string]string{
	"iso3166_1_alpha_numeric": "CountryNumericUint", "iso3166_1_alpha_numeric_eu": "EUCountryNumericUint",
	"country_code": "CountryNumericUint", "eu_country_code": "EUCountryNumericUint", "iso4217_numeric": "CurrencyNumericUint",
}

// spiceDBRules maps each spicedb argument to its helper. go-playground panics
// for other arguments.
var spiceDBRules = map[string]string{"": "SpiceDBID", "id": "SpiceDBID", "permission": "SpiceDBPermission", "type": "SpiceDBType"}

// digestLengths maps each lowercase hexadecimal digest rule to its length.
var digestLengths = map[string]int{
	"md4": 32, "md5": 32, "ripemd128": 32, "tiger128": 32, "ripemd160": 40, "tiger160": 40,
	"tiger192": 48, "sha256": 64, "sha384": 96, "sha512": 128, "mongodb": 24,
}

// asciiRule reports whether a rule rejects every string with a non-ASCII byte.
func asciiRule(name string) bool { return stringRules[name].ascii || digestLengths[name] > 0 }

var stringMatchers = map[string]struct {
	function string
	negate   bool
}{
	"contains": {"Contains", false}, "containsany": {"ContainsAny", false},
	"excludes": {"Contains", true}, "excludesall": {"ContainsAny", true},
	"startswith": {"HasPrefix", false}, "endswith": {"HasSuffix", false},
	"startsnotwith": {"HasPrefix", true}, "endsnotwith": {"HasSuffix", true},
	// A one-rune argument makes Contains equal to strings.ContainsRune.
	"containsrune": {"Contains", false}, "excludesrune": {"Contains", true},
	"eq_ignore_case": {"EqualFold", false}, "ne_ignore_case": {"EqualFold", true},
}

type ruleContext struct {
	typ                                           ast.Expr
	kind, basic, expr, length, pointer, valueExpr string
	parent                                        model
	parentExpr                                    string
	lower, upper                                  *numberBound
}

func (c *ruleContext) condition(g *generator, r rule) (string, error) {
	if len(r.alternatives) > 0 {
		return c.anyOf(g, r)
	}
	if conditionalRule(r.name) {
		return g.conditionalCondition(r, c.typ, c.valueExpr, c.parent, c.parentExpr)
	}
	if lengthRule(r.name) {
		return c.bound(g, r)
	}
	if matcher, ok := stringMatchers[r.name]; ok {
		if c.kind != "string" || r.value == "" {
			return "", fmt.Errorf("%s requires a string and a nonempty argument", r.name)
		}
		if v, size := utf8.DecodeRuneInString(r.value); strings.HasSuffix(r.name, "rune") && (v == utf8.RuneError || size != len(r.value)) {
			return "", fmt.Errorf("%s requires one valid character", r.name)
		}
		g.needsStrings = true
		condition := "strings." + matcher.function + "(" + c.expr + ", " + strconv.Quote(r.value) + ")"
		if matcher.negate {
			condition = "!" + condition
		}
		return condition, nil
	}
	switch r.name {
	case "required":
		if r.value != "" {
			return "", fmt.Errorf("required takes no argument")
		}
		if c.pointer != "" {
			return g.conditionalPresence(c.typ, c.valueExpr, nil)
		}
		if c.kind == "string" || c.kind == "slice" {
			return "len(" + c.valueExpr + ") > 0", nil
		}
		// A value struct is present when one of its fields is present, as
		// go-playground checks it with WithRequiredStructEnabled.
		return g.conditionalPresence(c.typ, c.valueExpr, nil)
	case "eq", "ne":
		if r.value == "" {
			return "", fmt.Errorf("%s needs a value", r.name)
		}
		return c.equality(r)
	case "oneof", "noneof", "oneofci", "noneofci":
		return c.enum(g, r)
	case "unique":
		return c.unique(g, r)
	case "validateFn":
		return c.validateFn(g, r)
	case "func":
		return c.function(g, r)
	case "eqfield", "nefield", "gtefield", "gtfield", "ltefield", "ltfield":
		return c.sibling(g, r)
	case "eqcsfield", "necsfield", "gtecsfield", "gtcsfield", "ltecsfield", "ltcsfield":
		return c.crossField(g, r)
	case "port":
		if !integerKind(c.kind) || c.kind == "time.Duration" || r.value != "" {
			return "", fmt.Errorf("port requires an integer and no argument")
		}
		return c.expr + " >= 1 && " + c.expr + " <= 65535", nil
	case "latitude", "longitude":
		if c.kind == "string" {
			break
		}
		if r.value != "" || c.kind != "float64" && (!integerKind(c.kind) || c.kind == "time.Duration") {
			return "", fmt.Errorf("%s requires a string or number and no argument", r.name)
		}
		limit := "90"
		if r.name == "longitude" {
			limit = "180"
		}
		// NaN fails both comparisons. Unsigned values cannot be negative.
		if c.kind == "uint64" {
			return c.expr + " <= " + limit, nil
		}
		return c.expr + " >= -" + limit + " && " + c.expr + " <= " + limit, nil
	case "spicedb":
		function, ok := spiceDBRules[r.value]
		if c.kind != "string" || !ok {
			return "", fmt.Errorf("spicedb requires a string and no argument, id, permission, or type")
		}
		return "velo." + function + "(" + c.expr + ")", nil
	case "luhn_checksum":
		if c.kind == "string" {
			break
		}
		if r.value != "" || !integerKind(c.kind) || c.kind == "time.Duration" {
			return "", fmt.Errorf("luhn_checksum requires a string or integer and no argument")
		}
		// go-playground formats a negative integer with a sign, which fails.
		if c.kind == "uint64" {
			return "velo.LuhnChecksumUint(" + c.expr + ")", nil
		}
		return c.expr + " >= 0 && velo.LuhnChecksumUint(uint64(" + c.expr + "))", nil
	case "iso3166_1_alpha_numeric", "iso3166_1_alpha_numeric_eu", "country_code", "eu_country_code", "iso4217_numeric":
		if c.kind == "string" && r.name != "iso4217_numeric" {
			break
		}
		if r.value != "" || !integerKind(c.kind) || c.kind == "time.Duration" {
			if r.name == "iso4217_numeric" {
				return "", fmt.Errorf("iso4217_numeric requires an integer and no argument")
			}
			return "", fmt.Errorf("%s requires a string or integer and no argument", r.name)
		}
		// A negative value has a negative remainder, which is never a code.
		if c.kind == "uint64" {
			return "velo." + numberRules[r.name] + "(" + c.expr + ")", nil
		}
		return c.expr + " >= 0 && velo." + numberRules[r.name] + "(uint64(" + c.expr + "))", nil
	case "postcode_iso3166_alpha2":
		if c.kind != "string" || !velo.PostcodeCountry(r.value) {
			return "", fmt.Errorf("postcode_iso3166_alpha2 requires a string and a country with a postcode pattern")
		}
		return "velo.Postcode(" + strconv.Quote(r.value) + ", " + c.expr + ")", nil
	case "postcode_iso3166_alpha2_field":
		return c.postcodeField(g, r)
	case "fieldcontains", "fieldexcludes":
		return c.fieldText(g, r)
	case "isdefault":
		if r.value != "" {
			return "", fmt.Errorf("isdefault takes no argument")
		}
		// A value is default when the conditional rules see it as absent.
		present, err := g.conditionalPresence(c.typ, c.valueExpr, nil)
		if err != nil {
			return "", err
		}
		return negate(present), nil
	case "json":
		if c.kind == "string" {
			break
		}
		if r.value != "" || !g.byteSlice(c.typ) {
			return "", fmt.Errorf("json requires a string or byte slice and no argument")
		}
		return "velo.JSONBytes(" + c.expr + ")", nil
	case "boolean":
		// go-playground accepts every bool.
		if c.kind == "bool" && r.value == "" {
			return "true", nil
		}
	case "number", "numeric":
		// go-playground accepts every integer and float.
		if (integerKind(c.kind) || c.kind == "float64") && r.value == "" {
			return "true", nil
		}
	case "mimetype":
		// go-playground compares the type that mimetype detects in the file.
		// Velo detects only image types, and a type that mimetype never
		// detects could never match.
		subtype, ok := strings.CutPrefix(r.value, "image/")
		if c.kind != "string" || !ok || subtype != "*" && !slices.Contains(imageSubtypes, subtype) {
			return "", fmt.Errorf("mimetype requires a string and image/* or a detected image type, such as image/png")
		}
		if subtype == "*" {
			return "velo.FileImageType(" + c.expr + `) != ""`, nil
		}
		return "velo.FileImageType(" + c.expr + ") == " + strconv.Quote(r.value), nil
	case "datetime":
		// Without an argument, datetime keeps Velo's RFC 3339 contract.
		if c.kind == "string" && r.value != "" {
			return "velo.DateTimeLayout(" + c.expr + ", " + strconv.Quote(r.value) + ")", nil
		}
	case "finite":
		if c.kind != "float64" || r.value != "" {
			return "", fmt.Errorf("finite requires float64 and no argument")
		}
		return "velo.Finite(" + c.expr + ")", nil
	}
	predicate, ok := stringRules[r.name]
	size, digest := digestLengths[r.name]
	if !ok && !digest {
		return "", fmt.Errorf("unknown rule %q", r.name)
	}
	if c.kind != "string" || r.value != "" {
		return "", fmt.Errorf("%s requires a string and no argument", r.name)
	}
	if digest {
		return "velo.LowerHex(" + c.expr + ", " + strconv.Itoa(size) + ")", nil
	}
	return "velo." + predicate.function + "(" + c.expr + ")", nil
}

// byteSlice reports whether go-playground converts a value of type t to
// []byte: a slice of byte or uint8, not of a named element type.
func (g *generator) byteSlice(t ast.Expr) bool {
	slice, ok := t.(*ast.ArrayType)
	if !ok || slice.Len != nil {
		return false
	}
	element, ok := slice.Elt.(*ast.Ident)
	return ok && g.conversions[element] == "uint8" && !g.namedScalars[element]
}

// postcodeField checks the value with the postcode pattern of the country in
// a string field. As in go-playground, a country without a pattern fails, and
// the field path can name nested fields.
func (c *ruleContext) postcodeField(g *generator, r rule) (string, error) {
	if c.kind != "string" || r.value == "" || c.parentExpr == "" {
		return "", fmt.Errorf("postcode_iso3166_alpha2_field requires a string and a country field")
	}
	typ, country, guard, err := g.conditionalField(c.parent, c.parentExpr, r.value)
	if err != nil {
		return "", err
	}
	if kind(typ) != "string" {
		return "", fmt.Errorf("postcode_iso3166_alpha2_field needs a string country field")
	}
	if guard != "" {
		guard += " && "
	}
	return guard + "velo.Postcode(" + g.converted(typ, country) + ", " + c.expr + ")", nil
}

// fieldText checks whether the value contains the text of a string field. As
// in go-playground, a nil pointer on the field path fails fieldcontains and
// passes fieldexcludes.
func (c *ruleContext) fieldText(g *generator, r rule) (string, error) {
	if c.kind != "string" || r.value == "" {
		return "", fmt.Errorf("%s requires a string and a field", r.name)
	}
	typ, other, guard, err := g.conditionalField(c.parent, c.parentExpr, r.value)
	if err != nil {
		return "", err
	}
	if kind(typ) != "string" {
		return "", fmt.Errorf("%s needs a string field", r.name)
	}
	g.needsStrings = true
	contains := "strings.Contains(" + c.expr + ", " + g.converted(typ, other) + ")"
	switch {
	case r.name == "fieldexcludes" && guard != "":
		return negate(guard) + " || !" + contains, nil
	case r.name == "fieldexcludes":
		return "!" + contains, nil
	case guard != "":
		return guard + " && " + contains, nil
	}
	return contains, nil
}

// enum compares the value with each alternative. go-playground compares an
// integer as decimal text, so an integer alternative must be that text for a
// value of the field type. Other text can never match.
func (c *ruleContext) enum(g *generator, r rule) (string, error) {
	fold := strings.HasSuffix(r.name, "ci")
	if c.kind != "string" && (fold || !integerKind(c.kind) || c.kind == "time.Duration") {
		if fold {
			return "", fmt.Errorf("%s needs a string", r.name)
		}
		return "", fmt.Errorf("%s needs a string or integer", r.name)
	}
	var parts []string
	for v := range strings.SplitSeq(r.value, "|") {
		v = argumentEscapes.Replace(v)
		switch {
		case v == "":
			return "", fmt.Errorf("empty enum alternative")
		case fold:
			g.needsStrings = true
			parts = append(parts, "strings.EqualFold("+c.expr+", "+strconv.Quote(v)+")")
		case c.kind == "string":
			parts = append(parts, c.expr+" == "+strconv.Quote(v))
		case !decimalText(v, c.basic):
			return "", fmt.Errorf("%s alternative %q is not a decimal %s value", r.name, v, c.basic)
		default:
			parts = append(parts, c.expr+" == "+v)
		}
	}
	condition := strings.Join(parts, " || ")
	if strings.HasPrefix(r.name, "none") {
		condition = negate(condition)
	}
	return condition, nil
}

// decimalText reports whether text is how strconv formats a value of the
// basic integer type.
func decimalText(text, basic string) bool {
	bits := 64
	if size, err := strconv.Atoi(strings.TrimPrefix(strings.TrimPrefix(basic, "u"), "int")); err == nil {
		bits = size
	}
	if strings.HasPrefix(basic, "u") {
		v, err := strconv.ParseUint(text, 10, bits)
		return err == nil && strconv.FormatUint(v, 10) == text
	}
	v, err := strconv.ParseInt(text, 10, bits)
	return err == nil && strconv.FormatInt(v, 10) == text
}
