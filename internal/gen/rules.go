package gen

import (
	"errors"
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

// negate returns the negation of the boolean expression expr. The result can
// be an operand of && or ||. negate removes a negation where it can, instead
// of adding one: !(!a) becomes a, !(a == b) becomes a != b, and
// !(!a || b == c) becomes (a && b != c). An ordered comparison of integers
// inverts too, but other ordered comparisons keep the negation, because
// !(x < y) and x >= y differ when x or y is a float NaN.
func negate(expr string) string { return negateComparisons(expr, false) }

// negateComparisons is negate. If integers is true, each ordered comparison
// in expr compares integers.
func negateComparisons(expr string, integers bool) string {
	expr = strings.TrimSpace(expr)
	parsed, err := parser.ParseExpr(expr)
	if err != nil {
		return "!(" + expr + ")"
	}
	n := negator{src: expr, base: parsed.Pos(), integers: integers}.negation(parsed)
	if n.op != token.ILLEGAL {
		return "(" + n.text + ")"
	}
	return n.text
}

// negated is the text of a negation. op is the logical operator at the top
// of the text, or token.ILLEGAL for none. added is the number of negations
// that the text has more than the negated expression.
type negated struct {
	text  string
	op    token.Token
	added int
}

// negator negates parts of the expression src, which starts at position
// base. If integers is true, each ordered comparison in src compares
// integers.
type negator struct {
	src      string
	base     token.Pos
	integers bool
}

// text returns the source text of e.
func (n negator) text(e ast.Expr) string { return n.src[e.Pos()-n.base : e.End()-n.base] }

// not negates e with the ! operator.
func (n negator) not(e ast.Expr) negated { return negated{text: "!(" + n.text(e) + ")", added: 1} }

// negation negates e.
func (n negator) negation(e ast.Expr) negated {
	e = ast.Unparen(e)
	switch e := e.(type) {
	case *ast.Ident:
		switch e.Name {
		case "true":
			return negated{text: "false"}
		case "false":
			return negated{text: "true"}
		}
		return negated{text: "!" + e.Name, added: 1}
	case *ast.CallExpr, *ast.SelectorExpr, *ast.IndexExpr:
		return negated{text: "!" + n.text(e), added: 1}
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			x := ast.Unparen(e.X)
			op := token.ILLEGAL
			if b, ok := x.(*ast.BinaryExpr); ok && (b.Op == token.LAND || b.Op == token.LOR) {
				op = b.Op
			}
			return negated{text: n.text(x), op: op, added: -1}
		}
	case *ast.BinaryExpr:
		return n.binary(e)
	}
	return n.not(e)
}

// binary negates a comparison or a logical expression.
func (n negator) binary(e *ast.BinaryExpr) negated {
	switch e.Op {
	case token.EQL:
		return negated{text: n.text(e.X) + " != " + n.text(e.Y)}
	case token.NEQ:
		return negated{text: n.text(e.X) + " == " + n.text(e.Y)}
	case token.LSS, token.GTR, token.LEQ, token.GEQ:
		return n.ordered(e)
	case token.LAND, token.LOR:
		return n.logical(e)
	}
	return n.not(e)
}

// ordered inverts an ordered comparison of integers. Other ordered
// comparisons keep the negation.
func (n negator) ordered(e *ast.BinaryExpr) negated {
	if !n.integers && !integerOperand(e.X) && !integerOperand(e.Y) {
		return n.not(e)
	}
	op := map[token.Token]token.Token{token.LSS: token.GEQ, token.GEQ: token.LSS, token.GTR: token.LEQ, token.LEQ: token.GTR}[e.Op]
	// A length is never negative.
	if call, ok := e.X.(*ast.CallExpr); ok && isIdent(call.Fun, "len") && op == token.LEQ && n.text(e.Y) == "0" {
		op = token.EQL
	}
	return negated{text: n.text(e.X) + " " + op.String() + " " + n.text(e.Y)}
}

// logical negates && or || with De Morgan's laws when they remove negations.
func (n negator) logical(e *ast.BinaryExpr) negated {
	op := token.LAND
	if e.Op == token.LAND {
		op = token.LOR
	}
	x, y := n.negation(e.X), n.negation(e.Y)
	if x.added+y.added > 0 {
		return n.not(e)
	}
	return negated{text: operand(x, op) + " " + op.String() + " " + operand(y, op), op: op, added: x.added + y.added}
}

// operand returns the text of n as an operand of the logical operator op.
func operand(n negated, op token.Token) string {
	// && binds tighter than ||.
	if n.op == token.LOR && op == token.LAND {
		return "(" + n.text + ")"
	}
	return n.text
}

// integerOperand reports whether e is an integer in generated code: a length,
// a conversion to an integer type, or a veloLength variable.
func integerOperand(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		if fun, ok := e.Fun.(*ast.Ident); ok {
			switch fun.Name {
			case "len", "cap", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune":
				return true
			}
		}
	case *ast.Ident:
		return strings.HasPrefix(e.Name, "veloLength")
	}
	return false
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

// ruleContext describes the value that a rule checks, and the parent model
// for the rules that name another field.
type ruleContext struct {
	typ                                           ast.Expr
	kind, basic, expr, length, pointer, valueExpr string
	parent                                        model
	parentExpr                                    string
	lower, upper                                  *numberBound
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

// stringMatcher is a rule that calls a function of package strings with the
// value and the argument. negate reports whether the rule passes when the
// function returns false.
type stringMatcher struct {
	function string
	negate   bool
}

var stringMatchers = map[string]stringMatcher{
	"contains": {"Contains", false}, "containsany": {"ContainsAny", false},
	"excludes": {"Contains", true}, "excludesall": {"ContainsAny", true},
	"startswith": {"HasPrefix", false}, "endswith": {"HasSuffix", false},
	"startsnotwith": {"HasPrefix", true}, "endsnotwith": {"HasSuffix", true},
	// A one-rune argument makes Contains equal to strings.ContainsRune.
	"containsrune": {"Contains", false}, "excludesrune": {"Contains", true},
	"eq_ignore_case": {"EqualFold", false}, "ne_ignore_case": {"EqualFold", true},
}

// condition returns the Go condition that passes when the value satisfies r.
func (c *ruleContext) condition(g *generator, r rule) (string, error) {
	switch {
	case len(r.alternatives) > 0:
		return c.anyOf(g, r)
	case conditionalRule(r.name):
		return g.conditionalCondition(r, c.typ, c.valueExpr, c.parent, c.parentExpr)
	case lengthRule(r.name):
		return c.bound(r)
	}
	if matcher, ok := stringMatchers[r.name]; ok {
		return c.match(r, matcher)
	}
	switch r.name {
	case "required":
		return c.required(g, r)
	case "isdefault":
		return c.isDefault(g, r)
	case "eq", "ne":
		if r.value == "" {
			return "", fmt.Errorf("%s needs a value", r.name)
		}
		return c.equality(r)
	case "oneof", "noneof", "oneofci", "noneofci":
		return c.enum(r)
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
	case "postcode_iso3166_alpha2_field":
		return c.postcodeField(g, r)
	case "fieldcontains", "fieldexcludes":
		return c.fieldText(g, r)
	}
	return c.valueCondition(g, r)
}

// match calls a function of package strings with the value and the argument.
func (c *ruleContext) match(r rule, matcher stringMatcher) (string, error) {
	if c.kind != "string" || r.value == "" {
		return "", fmt.Errorf("%s requires a string and a nonempty argument", r.name)
	}
	if v, size := utf8.DecodeRuneInString(r.value); strings.HasSuffix(r.name, "rune") && (v == utf8.RuneError || size != len(r.value)) {
		return "", fmt.Errorf("%s requires one valid character", r.name)
	}
	condition := "strings." + matcher.function + "(" + c.expr + ", " + strconv.Quote(r.value) + ")"
	if matcher.negate {
		condition = "!" + condition
	}
	return condition, nil
}

// required checks that the value is present.
func (c *ruleContext) required(g *generator, r rule) (string, error) {
	if r.value != "" {
		return "", errors.New("required takes no argument")
	}
	if c.pointer != "" {
		return g.conditionalPresence(c.typ, c.valueExpr, nil)
	}
	if c.kind == "string" || c.kind == kindSlice {
		return "len(" + c.valueExpr + ") > 0", nil
	}
	// A value struct is present when one of its fields is present, as
	// go-playground checks it with WithRequiredStructEnabled.
	return g.conditionalPresence(c.typ, c.valueExpr, nil)
}

// isDefault checks that the value is default: the conditional rules see it
// as absent.
func (c *ruleContext) isDefault(g *generator, r rule) (string, error) {
	if r.value != "" {
		return "", errors.New("isdefault takes no argument")
	}
	present, err := g.conditionalPresence(c.typ, c.valueExpr, nil)
	if err != nil {
		return "", err
	}
	return negate(present), nil
}

// valueCondition returns the condition of a rule that checks only the value.
// A rule that also applies to strings uses the string form for a string.
func (c *ruleContext) valueCondition(g *generator, r rule) (string, error) {
	switch r.name {
	case "port":
		return c.port(r)
	case "finite":
		return c.finite(r)
	case "latitude", "longitude":
		if c.kind != "string" {
			return c.coordinate(r)
		}
	case "luhn_checksum":
		if c.kind != "string" {
			return c.luhnChecksum(r)
		}
	case "iso3166_1_alpha_numeric", "iso3166_1_alpha_numeric_eu", "country_code", "eu_country_code", "iso4217_numeric":
		if c.kind != "string" || r.name == "iso4217_numeric" {
			return c.numericCode(r)
		}
	case "json":
		if c.kind != "string" {
			return c.jsonBytes(g, r)
		}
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
	}
	return c.stringCondition(r)
}

// port checks that an integer is a port number.
func (c *ruleContext) port(r rule) (string, error) {
	if !integerKind(c.kind) || c.kind == "time.Duration" || r.value != "" {
		return "", errors.New("port requires an integer and no argument")
	}
	return c.expr + " >= 1 && " + c.expr + " <= 65535", nil
}

// finite checks that a float is neither NaN nor an infinity.
func (c *ruleContext) finite(r rule) (string, error) {
	if c.kind != "float64" || r.value != "" {
		return "", errors.New("finite requires float64 and no argument")
	}
	return "velo.Finite(" + c.expr + ")", nil
}

// coordinate checks that a number is a latitude or a longitude.
func (c *ruleContext) coordinate(r rule) (string, error) {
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
}

// luhnChecksum checks the Luhn checksum of the decimal digits of an integer.
func (c *ruleContext) luhnChecksum(r rule) (string, error) {
	if r.value != "" || !integerKind(c.kind) || c.kind == "time.Duration" {
		return "", errors.New("luhn_checksum requires a string or integer and no argument")
	}
	// go-playground formats a negative integer with a sign, which fails.
	if c.kind == "uint64" {
		return "velo.LuhnChecksumUint(" + c.expr + ")", nil
	}
	return c.expr + " >= 0 && velo.LuhnChecksumUint(uint64(" + c.expr + "))", nil
}

// numericCode checks that an integer is a numeric country or currency code.
func (c *ruleContext) numericCode(r rule) (string, error) {
	if r.value != "" || !integerKind(c.kind) || c.kind == "time.Duration" {
		if r.name == "iso4217_numeric" {
			return "", errors.New("iso4217_numeric requires an integer and no argument")
		}
		return "", fmt.Errorf("%s requires a string or integer and no argument", r.name)
	}
	// A negative value has a negative remainder, which is never a code.
	if c.kind == "uint64" {
		return "velo." + numberRules[r.name] + "(" + c.expr + ")", nil
	}
	return c.expr + " >= 0 && velo." + numberRules[r.name] + "(uint64(" + c.expr + "))", nil
}

// jsonBytes checks that a byte slice holds valid JSON.
func (c *ruleContext) jsonBytes(g *generator, r rule) (string, error) {
	if r.value != "" || !g.byteSlice(c.typ) {
		return "", errors.New("json requires a string or byte slice and no argument")
	}
	return "velo.JSONBytes(" + c.expr + ")", nil
}

// stringCondition returns the condition of a rule that checks only strings.
func (c *ruleContext) stringCondition(r rule) (string, error) {
	switch r.name {
	case "spicedb":
		function, ok := spiceDBRules[r.value]
		if c.kind != "string" || !ok {
			return "", errors.New("spicedb requires a string and no argument, id, permission, or type")
		}
		return "velo." + function + "(" + c.expr + ")", nil
	case "postcode_iso3166_alpha2":
		if c.kind != "string" || !velo.PostcodeCountry(r.value) {
			return "", errors.New("postcode_iso3166_alpha2 requires a string and a country with a postcode pattern")
		}
		return "velo.Postcode(" + strconv.Quote(r.value) + ", " + c.expr + ")", nil
	case "mimetype":
		return c.mimeType(r)
	case "datetime":
		// Without an argument, datetime keeps Velo's RFC 3339 contract.
		if c.kind == "string" && r.value != "" {
			return "velo.DateTimeLayout(" + c.expr + ", " + strconv.Quote(r.value) + ")", nil
		}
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

// mimeType checks the type that mimetype detects in the file at the path in
// a string. go-playground compares the detected type. Velo detects only
// image types, and a type that mimetype never detects could never match.
func (c *ruleContext) mimeType(r rule) (string, error) {
	subtype, ok := strings.CutPrefix(r.value, "image/")
	if c.kind != "string" || !ok || subtype != "*" && !slices.Contains(imageSubtypes, subtype) {
		return "", errors.New("mimetype requires a string and image/* or a detected image type, such as image/png")
	}
	if subtype == "*" {
		return "velo.FileImageType(" + c.expr + `) != ""`, nil
	}
	return "velo.FileImageType(" + c.expr + ") == " + strconv.Quote(r.value), nil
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
		return "", errors.New("postcode_iso3166_alpha2_field requires a string and a country field")
	}
	typ, country, guard, err := g.conditionalField(c.parent, c.parentExpr, r.value)
	if err != nil {
		return "", err
	}
	if kind(typ) != "string" {
		return "", errors.New("postcode_iso3166_alpha2_field needs a string country field")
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
func (c *ruleContext) enum(r rule) (string, error) {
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
			return "", errors.New("empty enum alternative")
		case fold:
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
