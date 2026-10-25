package compare

import (
	"database/sql"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	playground "github.com/go-playground/validator/v10"
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

var validate = newPlayground(playground.WithRequiredStructEnabled())

// privateValidate also checks unexported fields.
var privateValidate = newPlayground(playground.WithRequiredStructEnabled(), playground.WithPrivateFieldValidation())

func newPlayground(options ...playground.Option) *playground.Validate {
	v := playground.New(options...)
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		return name
	})
	return v
}

// The corpus has plain JSON field names, without dots, brackets, slashes or
// tildes. This adapter is for those fixtures, not a general namespace parser.
var pointerParts = strings.NewReplacer(".", "/", "[", "/", "]", "")

func playgroundIssues(dst []velo.Issue, value any) []velo.Issue {
	return issuesFrom(dst, validate.Struct(value))
}

func issuesFrom(dst []velo.Issue, err error) []velo.Issue {
	if err == nil {
		return dst
	}
	failures, ok := errors.AsType[playground.ValidationErrors](err)
	if !ok {
		panic(err)
	}
	for _, failure := range failures {
		_, path, _ := strings.Cut(failure.Namespace(), ".")
		dst = append(dst, velo.Issue{Path: "/" + pointerParts.Replace(path), Rule: failure.Tag()})
	}
	return dst
}

type workload struct {
	Name    string           `json:"name"`
	Valid   jsontext.Value   `json:"valid"`
	Invalid []jsontext.Value `json:"invalid"`
}

func corpus(tb testing.TB) []workload {
	tb.Helper()
	data, err := os.ReadFile("../../testdata/validator-requests.json")
	if err != nil {
		tb.Fatal(err)
	}
	var result []workload
	if err := json.Unmarshal(data, &result); err != nil {
		tb.Fatal(err)
	}
	return result
}

type native[T any] interface {
	*T
	Check() bool
	Validate() error
	AppendIssues([]velo.Issue, int) []velo.Issue
	DecodeJSON([]byte) error
}

func compareCorpus[T any, P native[T]](t *testing.T, w workload) {
	for i, body := range append([]jsontext.Value{w.Valid}, w.Invalid...) {
		value := P(new(T))
		if err := json.Unmarshal(body, value, json.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		decoded := P(new(T))
		if err := decoded.DecodeJSON(body); err != nil || !reflect.DeepEqual(decoded, value) {
			t.Fatalf("%s/%d: generated decode mismatch: %v", w.Name, i, err)
		}
		got := value.AppendIssues(nil, 0)
		want := playgroundIssues(nil, value)
		if !slices.Equal(got, want) {
			t.Fatalf("%s/%d: velo=%v playground=%v", w.Name, i, got, want)
		}
		if value.Check() != (i == 0) || (value.Validate() == nil) != (i == 0) {
			t.Fatal("mode acceptance", i)
		}
		if i > 0 && value.Validate() != got[0] {
			t.Fatal("first error order", i)
		}
	}
}

func TestEquivalentCorpus(t *testing.T) {
	for _, w := range corpus(t) {
		t.Run(w.Name, func(t *testing.T) {
			switch w.Name {
			case "Text":
				compareCorpus[rules.Text, *rules.Text](t, w)
			case "Bounds":
				compareCorpus[rules.Bounds, *rules.Bounds](t, w)
			case "Batch":
				compareCorpus[rules.Batch, *rules.Batch](t, w)
			default:
				t.Fatal(w.Name)
			}
		})
	}
}

// go-playground names an embedded struct without a JSON name in the
// namespace. JSON promotes its members, so Velo paths omit that segment.
var embeddedSegments = strings.NewReplacer("/Entity/", "/", "/Audit/", "/", "/stamps/", "/")

func TestEmbeddedParity(t *testing.T) {
	for i, model := range []rules.Embedded{
		{Entity: rules.Entity{ID: "a1", Version: 1}, Title: "t", Next: 2},
		{Entity: rules.Entity{ID: "a1", Version: 1}, Audit: &rules.Audit{By: "me"}, Title: "t", Next: 2},
		{Audit: &rules.Audit{}, Point: rules.Point{X: -1}, Next: -1},
		{Entity: rules.Entity{ID: "too-long-id", Version: 3}, Next: 3},
		{Entity: rules.Entity{ID: "a1"}, Audit: &rules.Audit{}, Title: "t"},
	} {
		got := model.AppendIssues(nil, 0)
		want := playgroundIssues(nil, &model)
		for j := range want {
			want[j].Path = embeddedSegments.Replace(want[j].Path)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

// go-playground names an unexported field by its Go name, as Velo does.
func TestPrivateParity(t *testing.T) {
	for i, model := range []rules.Private{
		{Name: "a"},
		{},
	} {
		if got, want := model.AppendIssues(nil, 0), issuesFrom(nil, privateValidate.Struct(&model)); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

// The validate tags of TypeRules hold the rules of the Handle type. Each
// field fails at most one rule, because go-playground stops at the first.
func TestTypeRuleParity(t *testing.T) {
	v := newPlayground(playground.WithRequiredStructEnabled())
	backup := rules.Handle("a-b")
	for i, model := range []rules.TypeRules{
		{Owner: "velo1", Members: []rules.Handle{"abc", "go123"}},
		{Owner: "ab", Backup: &backup, Members: []rules.Handle{"x", "abcd"}},
		{Owner: "a-b-c", Members: []rules.Handle{"ab", "abc", "a-b"}},
	} {
		if got, want := model.AppendIssues(nil, 0), issuesFrom(nil, v.Struct(&model)); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestFuncRuleParity(t *testing.T) {
	v := newPlayground(playground.WithRequiredStructEnabled())
	// These are the go-playground forms of the functions of rules.FuncRules.
	for name, fn := range map[string]playground.Func{
		"unreserved": func(f playground.FieldLevel) bool {
			return f.Field().String() != "admin" && f.Field().String() != "root"
		},
		"fresh": func(f playground.FieldLevel) bool { return f.Field().FieldByName("Label").String() != "" },
	} {
		if err := v.RegisterValidation(name, fn); err != nil {
			t.Fatal(err)
		}
	}
	// go-playground passes a nil pointer only with this option, and the
	// pointed-to value otherwise.
	if err := v.RegisterValidation("unset", func(f playground.FieldLevel) bool { return f.Field().Kind() == reflect.Pointer }, true); err != nil {
		t.Fatal(err)
	}
	note := "later"
	for i, model := range []rules.FuncRules{
		{Owner: "kit", Crate: rules.Crate{Label: "pear", Count: 1}, Tags: []string{"a", "b"}},
		{Owner: "root", Spare: &rules.Crate{}, Note: &note, Tags: []string{"x", "admin"}},
		{Crate: rules.Crate{Label: "fig"}, Spare: &rules.Crate{Label: "kiwi"}},
	} {
		if got, want := model.AppendIssues(nil, 0), issuesFrom(nil, v.Struct(&model)); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestStructLevelParity(t *testing.T) {
	v := newPlayground(playground.WithRequiredStructEnabled())
	v.RegisterStructValidation(reportStructRules, rules.Booking{}, rules.Room{})
	for i, model := range []rules.Booking{
		{Guests: 3, Rooms: []rules.Room{{Beds: 1, Guests: 2}, {Beds: 1, Guests: 1}}},
		{Guests: 5, Rooms: []rules.Room{{Guests: 1}, {Beds: 1, Guests: 3}}, Backup: &rules.Room{Guests: 1}, Draft: &rules.Room{Guests: 9}},
		{Guests: 0, Backup: &rules.Room{Beds: 1, Guests: 2}},
		{Guests: 1, Rooms: []rules.Room{{Beds: 2, Guests: 1}}, Draft: &rules.Room{}},
	} {
		if got, want := model.AppendIssues(nil, 0), issuesFrom(nil, v.Struct(&model)); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestValuerParity(t *testing.T) {
	v := newPlayground(playground.WithRequiredStructEnabled())
	v.RegisterCustomTypeFunc(valuerValue, rules.Nickname{}, sql.NullString{})
	for i, model := range []rules.Account{
		{Nickname: rules.Nickname{Text: "kit"}, Email: sql.NullString{String: "a@b.c", Valid: true}},
		{Email: sql.NullString{Valid: true}},
		{Nickname: rules.Nickname{Text: "x"}, Aliases: []rules.Nickname{{Text: "y"}, {}}, Email: sql.NullString{String: "b"}},
		{Aliases: []rules.Nickname{}, Email: sql.NullString{String: "a", Valid: true}, Phone: "1"},
	} {
		if got, want := model.AppendIssues(nil, 0), issuesFrom(nil, v.Struct(&model)); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestEnumParity(t *testing.T) {
	for i, model := range []rules.Enums{
		{Status: 200, Delta: 1, Level: 2, Color: "RED", Name: "bob"},
		{Status: 0, Delta: -1, Level: 0, Color: "", Name: "ROOT"},
		{Status: 65535, Delta: 0, Level: 255, Color: "redd", Name: "admins"},
		{Status: 404, Delta: -128, Level: 1, Color: "gReEn", Name: "AdMiN"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestFormatParity(t *testing.T) {
	for i, model := range []rules.Formats{
		{ID: "a987fbc9-4bed-3078-cf07-9141ba07c9f3", Version: "0.0.0", Host: "a", Port: 1, Lat: 90, Lng: -180},
		{Lat: math.NaN(), Lng: 181, Port: 0},
		{Website: "file:///", Callback: "https://", Lat: -90.000001, Lng: 180, Port: 65535},
		{Website: "a:#x", Phone: "12345678", Network: "::/0", Lat: math.Inf(1), Lng: -1, Meta: "01"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestEncodingParity(t *testing.T) {
	for i, model := range []rules.Encodings{
		{Token: "a.b.", Key: "ab", Digest: strings.Repeat("f", 64), Name: " ", Mode: "STRICT"},
		{Token: "a.b.c=", Payload: "dmVs===", Key: "abcde", ObjectID: strings.Repeat("A", 24), Query: "%", Image: "data:,"},
		{Name: strings.Repeat("a", 21), Note: "☻", Mode: "ſtrict"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

var sharedPredicates = []struct {
	tag   string
	check func(string) bool
}{
	{"alpha", velo.Alpha}, {"alphanum", velo.Alphanum},
	{"alphaunicode", velo.AlphaUnicode}, {"alphanumunicode", velo.AlphanumUnicode},
	{"ascii", velo.ASCII}, {"printascii", velo.PrintASCII},
	{"number", velo.Number}, {"numeric", velo.Numeric}, {"boolean", velo.Boolean},
	{"lowercase", velo.Lowercase}, {"uppercase", velo.Uppercase},
	{"url", velo.URL}, {"https_url", velo.HTTPSURL}, {"uri", velo.URI}, {"json", velo.JSON},
	{"uuid", velo.UUID}, {"uuid_rfc4122", velo.UUID}, {"uuid3", velo.UUID3}, {"uuid5", velo.UUID5},
	{"uuid3_rfc4122", velo.UUID3RFC4122}, {"uuid5_rfc4122", velo.UUID5RFC4122}, {"ulid", velo.ULID},
	{"uuid4", velo.UUID4}, {"uuid4_rfc4122", velo.UUID4RFC4122}, {"hexadecimal", velo.Hexadecimal},
	{"datetime=2006-01-02T15:04:05Z07:00", velo.DateTime},
	{"datetime=2006-01-02 15:04", func(s string) bool { return velo.DateTimeLayout(s, "2006-01-02 15:04") }},
	{"e164", velo.E164}, {"semver", velo.Semver}, {"hostname", velo.Hostname}, {"hostname_rfc1123", velo.HostnameRFC1123},
	{"fqdn", velo.FQDN}, {"ip", velo.IP}, {"cidr", velo.CIDR}, {"cidrv4", velo.CIDRv4}, {"cidrv6", velo.CIDRv6},
	{"latitude", velo.Latitude}, {"longitude", velo.Longitude},
	{"base64", velo.Base64}, {"base64url", velo.Base64URL}, {"base64rawurl", velo.Base64RawURL}, {"base32", velo.Base32},
	{"html", velo.HTML}, {"html_encoded", velo.HTMLEncoded}, {"url_encoded", velo.URLEncoded}, {"datauri", velo.DataURI},
	{"multibyte", velo.Multibyte}, {"jwt", velo.JWT}, {"alphaspace", velo.AlphaSpace}, {"alphanumspace", velo.AlphanumSpace},
	{"md4", lowerHex(32)}, {"md5", lowerHex(32)}, {"ripemd128", lowerHex(32)}, {"tiger128", lowerHex(32)},
	{"ripemd160", lowerHex(40)}, {"tiger160", lowerHex(40)}, {"tiger192", lowerHex(48)}, {"sha256", lowerHex(64)},
	{"sha384", lowerHex(96)}, {"sha512", lowerHex(128)}, {"mongodb", lowerHex(24)},
	{"hexcolor", velo.HexColor}, {"rgb", velo.RGB}, {"rgba", velo.RGBA}, {"hsl", velo.HSL}, {"hsla", velo.HSLA},
	{"iscolor", velo.Color},
	{"cmyk", velo.CMYK}, {"mac", velo.MAC}, {"luhn_checksum", velo.LuhnChecksum}, {"credit_card", velo.CreditCard},
	{"isbn", velo.ISBN}, {"isbn10", velo.ISBN10}, {"isbn13", velo.ISBN13}, {"issn", velo.ISSN}, {"ssn", velo.SSN},
	{"ein", velo.EIN}, {"cve", velo.CVE}, {"cron", velo.Cron},
	{"origin", velo.Origin}, {"hostname_port", velo.HostnamePort}, {"dns_rfc1035_label", velo.DNSRFC1035Label},
	{"mongodb_connection_string", velo.MongoDBConnectionString}, {"bic", velo.BIC}, {"bic_iso_9362_2014", velo.BIC2014},
	{"eth_addr", velo.EthereumAddress}, {"btc_addr", velo.BitcoinAddress}, {"btc_addr_bech32", velo.BitcoinBech32Address},
	{"spicedb", velo.SpiceDBID}, {"spicedb=id", velo.SpiceDBID}, {"spicedb=permission", velo.SpiceDBPermission},
	{"spicedb=type", velo.SpiceDBType},
	{"iso3166_1_alpha2", velo.CountryAlpha2}, {"iso3166_1_alpha2_eu", velo.EUCountryAlpha2},
	{"iso3166_1_alpha3", velo.CountryAlpha3}, {"iso3166_1_alpha3_eu", velo.EUCountryAlpha3},
	{"iso3166_1_alpha_numeric", velo.CountryNumeric}, {"iso3166_1_alpha_numeric_eu", velo.EUCountryNumeric},
	{"country_code", velo.CountryCode}, {"eu_country_code", velo.EUCountryCode}, {"iso3166_2", velo.CountrySubdivision},
	{"iso4217", velo.Currency}, {"eth_addr_checksum", velo.EthereumAddressChecksum},
	{"bcp47_language_tag", velo.BCP47LanguageTag}, {"bcp47_strict_language_tag", velo.BCP47StrictLanguageTag},
	{"ip_addr", velo.IPAddr}, {"ip4_addr", velo.IP4Addr}, {"ip6_addr", velo.IP6Addr}, {"tcp_addr", velo.TCPAddr},
	{"tcp4_addr", velo.TCP4Addr}, {"tcp6_addr", velo.TCP6Addr}, {"udp_addr", velo.UDPAddr}, {"udp4_addr", velo.UDP4Addr},
	{"udp6_addr", velo.UDP6Addr}, {"unix_addr", velo.UnixAddr},
	{"urn_rfc2141", velo.URNRFC2141}, {"urn_rfc8141", velo.URNRFC8141},
	{"file", velo.File}, {"filepath", velo.FilePath}, {"dir", velo.Dir}, {"dirpath", velo.DirPath},
	{"uds_exists", velo.UnixSocketExists},
	// The generator emits these expressions for rules with an argument.
	{"containsrune=é", func(s string) bool { return strings.Contains(s, "é") }},
	{"excludesrune=a", func(s string) bool { return !strings.Contains(s, "a") }},
	{"eq_ignore_case=Straße", func(s string) bool { return strings.EqualFold(s, "Straße") }},
	{"ne_ignore_case=k", func(s string) bool { return !strings.EqualFold(s, "k") }},
	{"postcode_iso3166_alpha2=GB", func(s string) bool { return velo.Postcode("GB", s) }},
	{"postcode_iso3166_alpha2=CA", func(s string) bool { return velo.Postcode("CA", s) }},
	{"postcode_iso3166_alpha2=NL", func(s string) bool { return velo.Postcode("NL", s) }},
}

func lowerHex(n int) func(string) bool { return func(s string) bool { return velo.LowerHex(s, n) } }

// playgroundAccepts reports whether go-playground accepts s for tag. Its IPv6
// host check panics when the only colon follows a leading "]". Velo rejects
// that text; TestKnownContractDifferences keeps the panic visible.
func playgroundAccepts(s, tag string) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if strings.LastIndexByte(s, ':') != 1 || s[0] != ']' {
				panic(r)
			}
			ok = false
		}
	}()
	return validate.Var(s, tag) == nil
}

func checkPredicates(t *testing.T, s string) {
	t.Helper()
	for _, p := range sharedPredicates {
		if got, want := p.check(s), playgroundAccepts(s, p.tag); got != want {
			t.Fatalf("%s(%q): velo=%t playground=%t", p.tag, s, got, want)
		}
	}
	if got, want := velo.JSONBytes([]byte(s)), validate.Var([]byte(s), "json") == nil; got != want {
		t.Fatalf("json bytes %q: velo=%t playground=%t", s, got, want)
	}
	content := rules.Content{Contains: s, ContainsAny: s, Excludes: s, ExcludesAll: s, Starts: s, Ends: s, StartsNot: s, EndsNot: s}
	if got, want := content.AppendIssues(nil, 0), playgroundIssues(nil, &content); !slices.Equal(got, want) {
		t.Fatalf("string rules %q: velo=%v playground=%v", s, got, want)
	}
}

func TestPredicateParity(t *testing.T) {
	for _, s := range []string{"", "Ab09", "a", "é", "東京Ⅷ", "e\u0301", "-01.50", ".5", "1.", "1e5", "TRUE", "TrUe", "true\n", "api-velo.json", "secret<>.exe", "\xff", "a\x00", strings.Repeat("a", 1024)} {
		checkPredicates(t, s)
	}
	for _, s := range slices.Concat(formatSeeds, encodingSeeds, identifierSeeds, networkSeeds, codeSeeds, postcodeSeeds, socketSeeds, urnSeeds, fileSeeds, bcp47Seeds) {
		checkPredicates(t, s)
	}
	for c := range 256 {
		checkPredicates(t, string([]byte{byte(c)}))
	}
}

// fileSeeds cover the edges of the file-system rules. TestMain creates the
// upstream socket, and testdata holds the upstream file.
var fileSeeds = []string{
	"testdata", "testdata/", "testdata/a.go", "testdata/a.go/", "testdata/no.go", "testdata/no\x00.go", "testdata\x00/",
	"testdatanoexist/", ".", "..", "./", "/", " ", " /", "@", "@velo", upstreamSocket, upstreamSocket + "/",
}

// formatSeeds cover the edges of the format rules.
var formatSeeds = []string{
	"https://example.com/a?b#c", "HTTP://EXAMPLE.COM", "file:///tmp", "file:///", "mailto:a@b.c", "a:#x", "http://%zz", "/a#%zz", "x:y",
	"{}", `{"a":[1,true,null]}`, "01", "{\"a\":\"\xff\"}", `{"a":1,"a":2}`,
	"a987fbc9-4bed-3078-cf07-9141ba07c9f3", "A987FBC9-4BED-3078-CF07-9141BA07C9F3", "987fbc97-4bed-5078-9f07-9141ba07c9f3", "987FBC97-4BED-5078-AF07-9141BA07C9F3",
	"01G65Z755AFWAKHE12NY0CQ9FH", "01G65Z755AFWAKHE12NY0CQ9F\u212a", "01G65Z755AFWAKHE12NY0CQ9F\u017f", "01G65Z755AFWAKHE12NY0CQ9FI",
	"+12025550123", "+02025550123", "1.2.3-rc.1+build.5", "1.2.3-01", "1.2.3.", "01.2.3",
	"example.com", "example.com.", "1a.b", "a-.b", "a.1", strings.Repeat("a", 63) + ".com", strings.Repeat("a.", 127) + "aa",
	"1.2.3.4", "01.2.3.4", "::ffff:1.2.3.4", "fe80::1%eth0", "1.2.3.4/24", "10.0.0.0/8", "::ffff:1.2.3.0/120", "::1.2.3.4/96", "1.2.3.4/024", "fe80::1%eth0/64",
	"-90", "+90.000", "90.001", "05", "-180", "180.0", "179.9999", "099",
	"57b73598-8764-4ad0-a76a-679bb6640eb1", "57B73598-8764-4AD0-A76A-679BB6640EB1", "57b73598-8764-4ad0-c76a-679bb6640eb1",
	"0xff0044", "0Xff", "0x", "0x0x", "2026-10-24 09:30", "2026-10-24T09:30:00Z", "2026-10-24T09:30:00+05:30", "2026-10-24 24:00",
}

// encodingSeeds cover the edges of the text and encoding rules.
var encodingSeeds = []string{
	"dmVsbw==", "dmVsbzE=", "dmVs===", "-_-_", "ab-=", "abcde", "MZXW6===", "MZXW6Y==", "M=======", "MZXW6YTBOI======",
	"<b>", "</p>", "<a\n>", "<a\n<b>", "< b>", "&lt", "&#x2F;", "&#X41", "&#4", "a%20b", "%2", "%zz",
	"data:text/plain;base64,dmVsbw==", "data:,", "data:x,a,bc", "Data:,velo", "abc東", "a.b.", "a.b.c.d", "a+.b.c",
	strings.Repeat("0a", 12), strings.Repeat("0a", 16), strings.Repeat("0a", 32), strings.Repeat("0A", 32),
	"Velo Rules", "Velo 2", "a\tb", "é", "\u212a", "STRASSE", "straße", "K",
}

// identifierSeeds cover the edges of the color, checksum, and identifier rules.
var identifierSeeds = []string{
	"#fff", "#ffff", "#ffffff80", "#fffff", "rgb(0,0,0)", "rgb( 255 , 255 , 255 )", "rgb(10%,20%,255%)", "rgb(01,0,0)",
	"rgb(1 %,2%,3%)", "rgb(1,2,3\v)", "rgba(0,0,0,0.5)", "rgba(0,0,0,0x5)", "rgba(0,0,0,0))", "rgba(0,0,0,0.05)",
	"rgba(0,0,0,0\n5)", "hsl(360,100%,100%)", "hsl(361,0%,0%)", "hsla(120,50%,50%,0.3)", "cmyk(0%, 50% ,100%,10%)",
	"cmyk( 0%,0%,0%,0%)", "00:00:5e:00:53:01", "00-00-5E-00-53-01", "0000.5e00.5301", "00:00:5e-00:53:01",
	"00:00:5e:00:53:01:02:03", "00005e005301", "00005e00530102", "00005E0053010203", "79927398713", "7992 7398713", "4111 1111 1111 1111", "411 1111111111111",
	"0-306-40615-2", "080442957X", "0-3-0-6-406152", "978-0-306-40615-7", "9-7-8-0-3-06406157", "0378-5955", "2434-561X",
	"123-45-6789", "123 45 6789", "123-00-6789", "12-3456789", "CVE-2021-44228", "CVE-1999-0001", "CVE-2020-0a12",
	"CVE-2020-00\n1", "CVE-2020-0000", "CVE-2020-01234", "* * * * *", "*/5 * * * * *", "*  * * * *", "@daily",
	"@every 1h30m", "@every 1\u00b5s", "@every 1ms5s", "@every ", "-5 * * * *", "MON * * * * * 2024",
}

// networkSeeds cover the edges of the network, banking, wallet, and SpiceDB rules.
var networkSeeds = []string{
	"https://example.com", "http://[::1]:80", "https://example.com/", "https://example.com#", "https://example.com:0",
	"https://example.com?", "http:example.com", "example.com:80", ":80", "[example.com]:80", "localhost:+80", "[::1]:80",
	"a:b:80", "[a]b:80", "web-1", "abc-", strings.Repeat("a", 64), "mongodb://localhost:27017",
	"mongodb+srv://user:p@ss@cluster0.example.com/db?retryWrites=true&w=majority", "mongodb://h1:1,h2:2/admin",
	"mongodb://h?a=1&&1b=2", "mongodb://u:$:/?#[]@h/a-b_c", "mongodb://h/?", "mongodb://h/db1", "mongodb://h?1a=1",
	"DEUTDEFF", "DEUTDEFF500", "1234DEFF", "deutdeff", "0x" + strings.Repeat("aB", 20), "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2",
	"3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy", "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN3", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
	"BC1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4", "bc1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3qccfmv3",
	"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAeD",
	"bc1pw508d6qejxtdg4y5r3zarvary0c5xw7kw508d6qejxtdg4y5r3zarvary0c5xw7k7grplx", "bc1qW508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
	"*", "user_1/a|b-c=d+e", "can_view2", "read_", "tenant/document", "ab/document",
}

func TestServicesParity(t *testing.T) {
	for i, model := range []rules.Services{
		{Origin: "http://1.2.3.4", Upstream: ":80", Label: "a"},
		{Origin: "HTTP://example.com:65536", Upstream: "[example.com]:80", Label: "a_b", Database: "mongodb://h/", Relation: "Read", Resource: "tenant/"},
		{Wallet: "3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy", Segwit: "BC1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4", Bank: "1234DEFF", Relation: "", Resource: "document"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestIdentifierParity(t *testing.T) {
	for i, model := range []rules.Identifiers{
		{Color: "#FFF", Account: 18, Schedule: "@hourly"},
		{Color: "#fff0", Accent: "rgba(1%,2%,3%, 0.)", Device: "0000.5e00.5301", Card: "41 11111111111111", Account: 9, Ref: -18, Schedule: "* * * *"},
		{Color: "#", Book: "080442957X", Journal: "2434-561X", Vuln: "CVE-2020-0a12", Ref: 2147483647, Account: 1<<64 - 1, Schedule: "@every 1ms"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

// FuzzLuhnIntegers compares the expressions that the generator emits for
// luhn_checksum on signed and unsigned integers.
func FuzzLuhnIntegers(f *testing.F) {
	for _, n := range []int64{0, 9, 18, -18, 79927398713, 79927398710, math.MaxInt64, math.MinInt64} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n int64) {
		if got, want := n >= 0 && velo.LuhnChecksumUint(uint64(n)), validate.Var(n, "luhn_checksum") == nil; got != want {
			t.Fatalf("int64 %d: velo=%t playground=%t", n, got, want)
		}
		if got, want := velo.LuhnChecksumUint(uint64(n)), validate.Var(uint64(n), "luhn_checksum") == nil; got != want {
			t.Fatalf("uint64 %d: velo=%t playground=%t", uint64(n), got, want)
		}
	})
}

func FuzzSharedChecks(f *testing.F) {
	for _, s := range append([]string{"", "abc123", "Émilie", "東京Ⅷ", "e\u0301", "+12.5", "True", "\xff", "api-velo.json", "secret<>.exe"}, slices.Concat(formatSeeds, encodingSeeds, identifierSeeds, networkSeeds, codeSeeds, postcodeSeeds, socketSeeds, urnSeeds, fileSeeds, bcp47Seeds)...) {
		f.Add(s)
	}
	f.Fuzz(checkPredicates)
}

func TestKnownContractDifferences(t *testing.T) {
	// Do not hide differences by replacing go-playground rules with Velo callbacks.
	if !velo.ASCIIAlnum("") || validate.Var("", "alphanum") == nil {
		t.Fatal("empty ASCII alphanumeric policy")
	}
	if !velo.Email("a@localhost") || validate.Var("a@localhost", "email") == nil {
		t.Fatal("local email policy")
	}
	if velo.HTTPURL("https://user@example.com") || validate.Var("https://user@example.com", "http_url") != nil {
		t.Fatal("URL credentials policy")
	}
	value := rules.Text{Code: strings.Repeat("\xff", 8)}
	found := false
	for _, issue := range value.AppendIssues(nil, 0) {
		if issue.Path == "/code" && issue.Rule == "len" {
			found = true
		}
	}
	if !found || validate.Var(value.Code, "len=8") != nil {
		t.Fatal("invalid UTF-8 length policy")
	}
	value2 := struct {
		N int `validate:"min=10,max=2"`
	}{N: 5}
	failures, ok := errors.AsType[playground.ValidationErrors](validate.Struct(value2))
	if !ok || len(failures) != 1 {
		t.Fatal("go-playground must stop at first failed field rule")
	}
	if velo.TCP6Addr("]:80") || !panicked(func() { _ = validate.Var("]:80", "tcp6_addr") }) {
		t.Fatal("IPv6 host panic policy")
	}
}

func panicked(f func()) (ok bool) {
	defer func() { ok = recover() != nil }()
	f()
	return false
}

var sinkIssues []velo.Issue
var sinkError error

func benchmarkWorkload[T any, P native[T]](b *testing.B, w workload) {
	for _, state := range []string{"valid", "invalid", "mixed"} {
		values := make([]P, 16)
		raw := make([][]byte, 16)
		for i := range 16 {
			body := w.Valid
			if state == "invalid" {
				body = w.Invalid[i%len(w.Invalid)]
			}
			if state == "mixed" && i%4 == 0 {
				body = w.Invalid[(i/4)%len(w.Invalid)]
			}
			raw[i] = slices.Clone(body)
			values[i] = P(new(T))
			if err := json.Unmarshal(body, values[i], json.RejectUnknownMembers(true)); err != nil {
				b.Fatal(err)
			}
			// Warm caches and verify complete diagnostics before the timed loop.
			if a, c := values[i].AppendIssues(nil, 0), playgroundIssues(nil, values[i]); !slices.Equal(a, c) {
				b.Fatal("different diagnostic work", a, c)
			}
		}
		for _, engine := range []string{"Velo", "GoPlayground"} {
			modes := []string{"AllIssues", "DecodeAllIssues"}
			if engine == "Velo" {
				modes = append(modes, "GeneratedDecodeAllIssues")
			}
			for _, mode := range modes {
				b.Run(w.Name+"/"+state+"/"+engine+"/"+mode, func(b *testing.B) {
					dst := make([]velo.Issue, 0, 32)
					i := 0
					b.ReportAllocs()
					for b.Loop() {
						value := values[i&15]
						if mode == "DecodeAllIssues" || mode == "GeneratedDecodeAllIssues" {
							value = P(new(T))
							if mode == "GeneratedDecodeAllIssues" {
								if err := value.DecodeJSON(raw[i&15]); err != nil {
									b.Fatal(err)
								}
							} else {
								if err := json.Unmarshal(raw[i&15], value, json.RejectUnknownMembers(true)); err != nil {
									b.Fatal(err)
								}
							}
						}
						if engine == "Velo" {
							dst = value.AppendIssues(dst[:0], 0)
						} else {
							dst = playgroundIssues(dst[:0], value)
						}
						i++
					}
					sinkIssues = dst
				})
			}
		}
		// Raw errors show go-playground's public cost before the Issue adapter.
		b.Run(w.Name+"/"+state+"/GoPlayground/RawStruct", func(b *testing.B) {
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				sinkError = validate.Struct(values[i&15])
				i++
			}
		})
	}
}

func BenchmarkValidator(b *testing.B) {
	for _, w := range corpus(b) {
		switch w.Name {
		case "Text":
			benchmarkWorkload[rules.Text, *rules.Text](b, w)
		case "Bounds":
			benchmarkWorkload[rules.Bounds, *rules.Bounds](b, w)
		case "Batch":
			benchmarkWorkload[rules.Batch, *rules.Batch](b, w)
		default:
			b.Fatal("unknown workload", w.Name)
		}
	}
}
