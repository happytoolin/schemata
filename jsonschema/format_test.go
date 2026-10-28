package jsonschema

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"net/netip"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/idna"
)

var assertFormat = CompileOptions{AssertFormat: true}

func TestSchemaFormatChecks(t *testing.T) {
	for _, tc := range []struct {
		format, value string
		valid         bool
	}{
		{"date-time", "1985-04-12T23:20:50.52Z", true},
		{"date-time", "1985-04-12t23:20:50z", true},
		// A leap second is valid only at 23:59:60 UTC.
		{"date-time", "1990-12-31T15:59:60-08:00", true},
		{"date-time", "1990-12-31T23:59:60+01:00", false},
		{"date-time", "1990-12-31T23:59:50", false},
		{"date-time", "1990-12-31T23:59:50.Z", false},
		{"date-time", "1990-12-31 23:59:50Z", false},
		{"date-time", "1990-02-30T00:00:00Z", false},
		{"time", "00:00:60+00:01", true},
		{"time", "23:59:60-00:00", true},
		{"time", "24:00:00Z", false},
		{"time", "12:00:00+24:00", false},
		{"time", "12:00:00.9Z", true},
		{"time", "12:00:00.0Z", true},
		{"time", "12:00:00+01:59", true},
		{"time", "12:00x00Z", false},
		{"time", "0::00:00Z", false},
		{"time", "12:", false},
		{"date", "2020-02-29", true},
		{"date", "2021-02-29", false},
		{"duration", "P1Y2M3DT4H5M6S", true},
		{"duration", "P4W", true},
		{"duration", "PT0S", true},
		{"duration", "P1MT1M", true},
		{"duration", "P1Y2D", false},
		{"duration", "PT1H2S", false},
		{"duration", "P1WT1H", false},
		{"duration", "P1D1D", false},
		{"duration", "P", false},
		{"duration", "PT", false},
		{"duration", "P1.5D", false},
		{"duration", "p1d", false},
		{"email", "a.b+c@example.com", true},
		{"email", `"a b"@example.com`, true},
		{"email", `"a\"b"@example.com`, true},
		{"email", `""@example.com`, true},
		{"email", "a@b", true},
		{"email", "a@[127.000.0.1]", true},
		{"email", "a@[IPv6:::1]", true},
		{"email", "a@[ipv6:::ffff:1.2.3.4]", true},
		// RFC 5321 allows at most 6 groups next to "::".
		{"email", "a@[IPv6:1:2:3:4:5:6::7]", false},
		{"email", "a@[IPv6:1:2:3:4:5::6]", true},
		{"email", "zAZ09@example.com", true},
		{"email", "!#$%&'*+-/=?^_`{|}~@example.com", true},
		{"email", "a@zAZ09", true},
		{"email", `"a\ b"@example.com`, true},
		{"email", `"a\~"@example.com`, true},
		{"email", `"a~"@example.com`, true},
		{"email", `"a`, false},
		{"email", `"a\`, false},
		{"email", `"a"`, false},
		{"email", "a@[1.2.3.a]", false},
		{"email", "a@[1.2..3]", false},
		{"email", "a@[1.2.3.0001]", false},
		{"email", "a@[x:y]", false},
		{"email", "a..b@example.com", false},
		{"email", ".a@example.com", false},
		{"email", "a@-example.com", false},
		{"email", "a@example..com", false},
		{"email", `"a"b@example.com`, false},
		{"email", "é@example.com", false},
		{"hostname", "a-1.example", true},
		{"hostname", "XN--BCHER-KVA.example", true},
		{"hostname", "xn--4db.a1", true},
		{"hostname", "xn--4db.1a", false},
		{"hostname", "xn--bcher-kva-.example", false},
		{"hostname", "bücher.example", false},
		{"hostname", "example.", false},
		{"idn-hostname", "BÜCHER。example", true},
		{"idn-hostname", "ｘｎ--nxasmq6b", true},
		{"idn-hostname", "cafe\u0301.com", true},
		{"idn-hostname", "ab--cd", false},
		{"idn-hostname", "א.1a", false},
		{"idn-hostname", "a\u200cb", false},
		{"idn-hostname", "example．", false},
		{"idn-email", "δοκιμή@example.com", true},
		{"idn-email", `"δοκιμή"@example.com`, true},
		{"idn-email", "실례@실례.테스트", true},
		{"idn-email", "user@cafe\u0301.com", true},
		{"idn-email", "\u0085@example.com", true},
		{"idn-email", "a@[IPv6:::1]", true},
		{"idn-email", "π@example.com", true},
		{"idn-email", `"π"@example.com`, true},
		{"idn-email", "user＠example.com", false},
		{"idn-email", "δοκιμή@example.com.", false},
		{"idn-email", "a@ab--cd", false},
		{"idn-email", "a@", false},
		{"idn-email", `"a\é"@example.com`, false},
		{"ipv4", "192.0.2.1", true},
		{"ipv4", "192.0.2.01", false},
		{"ipv6", "::", true},
		{"ipv6", "1::", true},
		{"ipv6", "1:2:3:4:5:6:7::", true},
		{"ipv6", "1:2:3:4:5:6:1.2.3.4", true},
		{"ipv6", "::ffff:192.0.2.1", true},
		{"ipv6", "1:2:3:4:5:6:7:8::", false},
		{"ipv6", "::192.0.2.01", false},
		{"ipv6", "fe80::1%eth0", false},
		{"ipv6", "12345::", false},
		{"ipv6", "1:::2", false},
		{"uri", "urn:isbn:0451450523", true},
		{"uri", "a:", true},
		{"uri", "zZ:x", true},
		{"uri", "A09+.-:x", true},
		{"uri", "http://[::1]:80/", true},
		{"uri", "http://[v1.fe:x]/", true},
		{"uri", "http://[v1.%41]/", false},
		{"uri", "http://[::1]x/", false},
		{"uri", "http://a b/", false},
		{"uri", "http://é.example/", false},
		{"uri", "//a/b", false},
		{"uri-reference", "//a/b", true},
		{"uri-reference", "#frag", true},
		{"uri-reference", "//@a", true},
		{"uri-reference", "//:80", true},
		{"uri-reference", ":a", false},
		{"uri-reference", "//[]", false},
		{"uri-reference", "", true},
		{"uri-reference", "1a:b", false},
		{"uri-reference", "a#b#c", false},
		{"iri", "http://é.example/", true},
		{"iri", "http://example/?", true},
		{"iri", "http://example/", false},
		{"iri", "http://example/￰", false},
		{"iri-reference", "é", true},
		{"uuid", "2EB8AA08-AA98-11EA-B4AA-73B441D16380", true},
		{"uuid", "2eb8aa08aa9811eab4aa73b441d16380", false},
		{"uri-template", "http://example.com/{id}", true},
		{"uri-template", "{+path}/here{?a,b*}", true},
		{"uri-template", "{var:30}{a.b}{.a}", true},
		{"uri-template", "it's", true},
		{"uri-template", "%25", true},
		{"uri-template", "{zAZ09}", true},
		{"uri-template", "{a[}", false},
		{"uri-template", "%2x", false},
		{"uri-template", "\u0080", false},
		{"uri-template", "{var:0}", false},
		{"uri-template", "{var:10000}", false},
		{"uri-template", "{a..b}", false},
		{"uri-template", "{}", false},
		{"uri-template", "{a", false},
		{"uri-template", "a}", false},
		{"uri-template", "%2", false},
		{"uri-template", "a b", false},
		{"json-pointer", "", true},
		{"json-pointer", "/a~0b~1", true},
		{"json-pointer", "/a~2", false},
		{"json-pointer", "/~", false},
		{"json-pointer", "a", false},
		{"relative-json-pointer", "0", true},
		{"relative-json-pointer", "1/a", true},
		{"relative-json-pointer", "9", true},
		{"relative-json-pointer", "0#", true},
		{"relative-json-pointer", "01", false},
		{"relative-json-pointer", "#", false},
		{"relative-json-pointer", "-1", false},
		{"relative-json-pointer", "0+1", false},
	} {
		s, err := assertFormat.Compile([]byte(`{"format":"` + tc.format + `"}`))
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(tc.value)
		if err != nil {
			t.Fatal(err)
		}
		got := assertJSONModes(t, s, body, tc.valid)
		if want := []velo.Issue{{Rule: "format"}}; !tc.valid && !slices.Equal(got, want) {
			t.Errorf("format %s value %q: got %v; want %v", tc.format, tc.value, got, want)
		}
	}
}

// TestCharacterRanges checks each character class at the ends of its ranges
// and at the ends of each Unicode plane. The ranges come from RFC 3987,
// section 2.2, and from the NameStartChar rule of XML 1.0, fifth edition,
// without ASCII.
func TestCharacterRanges(t *testing.T) {
	var planes [][2]rune
	for plane := rune(1); plane <= 13; plane++ {
		planes = append(planes, [2]rune{plane << 16, plane<<16 | 0xFFFD})
	}
	for _, tc := range []struct {
		name   string
		check  func(rune) bool
		ranges [][2]rune
	}{
		{"ucschar", ucschar, append([][2]rune{{0xA0, 0xD7FF}, {0xF900, 0xFDCF}, {0xFDF0, 0xFFEF}, {0xE1000, 0xEFFFD}}, planes...)},
		{"iprivate", iprivate, [][2]rune{{0xE000, 0xF8FF}, {0xF0000, 0xFFFFD}, {0x100000, 0x10FFFD}}},
		{"ncNameStart", ncNameStart, [][2]rune{
			{0xC0, 0xD6}, {0xD8, 0xF6}, {0xF8, 0x2FF}, {0x370, 0x37D}, {0x37F, 0x1FFF}, {0x200C, 0x200D},
			{0x2070, 0x218F}, {0x2C00, 0x2FEF}, {0x3001, 0xD7FF}, {0xF900, 0xFDCF}, {0xFDF0, 0xFFFD}, {0x10000, 0xEFFFF},
		}},
	} {
		in := func(r rune) bool {
			return slices.ContainsFunc(tc.ranges, func(x [2]rune) bool { return x[0] <= r && r <= x[1] })
		}
		var runes []rune
		for _, x := range tc.ranges {
			runes = append(runes, x[0]-1, x[0], x[1], x[1]+1)
		}
		for plane := rune(0); plane <= 16; plane++ {
			runes = append(runes, plane<<16, plane<<16|0xFFFD, plane<<16|0xFFFE, plane<<16|0xFFFF)
		}
		for _, r := range runes {
			if r >= utf8.RuneSelf && tc.check(r) != in(r) {
				t.Errorf("%s(%U) = %v", tc.name, r, !in(r))
			}
		}
	}
	for c := range 256 {
		_, err := strconv.ParseUint(string(rune(c)), 16, 8)
		if hexDigit(byte(c)) != (err == nil) {
			t.Errorf("hexDigit(%#x) = %v", c, err != nil)
		}
		alnum := c < utf8.RuneSelf && (unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c)))
		if asciiAlnum(byte(c)) != alnum {
			t.Errorf("asciiAlnum(%#x) = %v", c, !alnum)
		}
	}
}

func TestSchemaFormatRules(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		// format comes first in keyword name order.
		{`{"format":"date","maxLength":3,"minLength":20,"pattern":"^x"}`, `"abcd"`, []velo.Issue{{Rule: "format"}, {Rule: "maxLength"}, {Rule: "minLength"}, {Rule: "pattern"}}},
		{`{"format":"date"}`, `1`, nil},
		{`{"type":"string","format":"date"}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"properties":{"d":{"format":"date"}},"items":{"format":"uuid"}}`, `{"d":"x"}`, []velo.Issue{{Path: "/d", Rule: "format"}}},
		{`{"items":{"format":"uuid"}}`, `["x","2eb8aa08-aa98-11ea-b4aa-73b441d16380","y"]`, []velo.Issue{{Path: "/0", Rule: "format"}, {Path: "/2", Rule: "format"}}},
		{`{"not":{"format":"ipv4"}}`, `"192.0.2.1"`, []velo.Issue{{Rule: "not"}}},
		{`{"anyOf":[{"format":"ipv4"},{"format":"ipv6"}]}`, `"::1"`, nil},
		// An asserted format is a sibling of $ref, as other assertions are.
		{`{"$ref":"#/$defs/s","format":"email","$defs":{"s":{"type":"string"}}}`, `"x"`, []velo.Issue{{Rule: "format"}}},
		{`{"$ref":"#/$defs/s","format":"email","$defs":{"s":{"type":"string"}}}`, `1`, []velo.Issue{{Rule: "type"}}},
	} {
		s, err := assertFormat.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatal(err)
		}
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
	// Compile keeps format as an annotation.
	for name := range schemaFormats {
		s := mustCompile(t, `{"format":"`+name+`"}`)
		assertJSONModes(t, s, []byte(`"\u0000 not a value of any format"`), true)
	}
}

func TestSchemaFormatCompileErrors(t *testing.T) {
	for _, tc := range []struct{ schema, want string }{
		{`{"format":"unknown"}`, `schema /format: unknown format "unknown"`},
		// An unreachable schema is still compiled.
		{`{"$defs":{"a":{"format":"unknown"}}}`, `schema /$defs/a/format: unknown format "unknown"`},
		// Draft 3 defines style and phone without a grammar.
		{`{"$schema":"http://json-schema.org/draft-03/schema#","format":"style"}`, `schema /format: format "style" has no check`},
		{`{"$schema":"http://json-schema.org/draft-03/schema#","properties":{"a":{"format":"phone"}}}`, `schema /properties/a/format: format "phone" has no check`},
	} {
		if _, err := assertFormat.Compile([]byte(tc.schema)); err == nil || err.Error() != tc.want {
			t.Errorf("%s: got %v; want %s", tc.schema, err, tc.want)
		}
	}
	// Without AssertFormat, or with IgnoreUnknown, they are annotations.
	for _, options := range []CompileOptions{{}, {AssertFormat: true, IgnoreUnknown: true}} {
		s, err := options.Compile([]byte(`{"$schema":"http://json-schema.org/draft-03/schema#","format":"phone"}`))
		if err != nil {
			t.Fatal(err)
		}
		assertJSONModes(t, s, []byte(`"not a phone number"`), true)
	}
	// Velo asserts each format name of each draft, except style and phone.
	for _, draft := range schemaDrafts {
		for name := range draft.formats {
			check, own := draft.checks[name]
			if !own {
				check = schemaFormatChecks[name]
			}
			if check == nil && !(draft == draft3 && (name == "style" || name == "phone")) {
				t.Errorf("%s: format %q has no check", draft.uri, name)
			}
		}
	}
}

// TestSchemaFormatAllocations checks that an asserted format adds only the
// copy of the string to the allocations of IsValid.
func TestSchemaFormatAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	plain := mustCompile(t, `{"type":"string"}`)
	for _, tc := range []struct{ format, value string }{
		{"date-time", "1990-12-31T15:59:60-08:00"},
		{"duration", "P1Y2M3DT4H5M6S"},
		{"email", `"a b"@[IPv6:::ffff:1.2.3.4]`},
		{"email", "a.b@example.com"},
		{"hostname", "xn--bcher-kva.xn--mgb8id.example"},
		{"hostname", "XN--11B2EZCS70K.xn--o39a"},
		{"idn-hostname", "BÜCHER.xn--mgb8id.cafe\u0301.\u1100\u1161\u11a8｡Ⅳ"},
		{"idn-hostname", strings.Repeat("ａ", 63)},
		{"idn-email", `"δοκιμή"@BÜCHER.example`},
		{"ipv6", "1:2:3:4:5:6:1.2.3.4"},
		{"iri", "http://user@é.example:80/a?#b"},
		{"uri-template", "{+path}/here{?a,b*}"},
		{"relative-json-pointer", "1/a~0b"},
		{"regex", `^(?<year>\d{4})-(?<=\d)(?:\k<year>|\p{Script=Greek}+)[^\s\uD83D]*$`},
		{"regex", `(?<a>x)|(?<a>y)|\1(?i:z)|(?<\u{62}>[\p{L}--])`},
		{"regex", "(a]"},
	} {
		s, err := assertFormat.Compile([]byte(`{"type":"string","format":"` + tc.format + `"}`))
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(tc.value)
		if err != nil {
			t.Fatal(err)
		}
		// The check copies the string once.
		want := testing.AllocsPerRun(100, func() { plain.IsValid(body) }) + 1
		if got := testing.AllocsPerRun(100, func() { s.IsValid(body) }); got != want {
			t.Errorf("format %s: %v allocations; want %v", tc.format, got, want)
		}
	}
}

// FuzzFormatChecks compares the format checks with each other and with
// standard library parsers. The string tests of the optional format suite are
// the seeds.
func FuzzFormatChecks(f *testing.F) {
	addStringSeeds(f, suiteDir+"/optional/format/*.json")
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			// A JSON string is valid UTF-8.
			return
		}
		is := map[string]bool{}
		for name, check := range schemaFormatChecks {
			is[name] = check(s)
		}
		checkFormatEdges(t, s, is)
		ascii := true
		for i := range len(s) {
			ascii = ascii && s[i] < utf8.RuneSelf
		}
		checkASCIIFormats(t, s, is, ascii)
		checkIDNFormats(t, s, is, ascii)
		addr, err := netip.ParseAddr(s)
		if want := err == nil && addr.Is6() && addr.Zone() == ""; is["ipv6"] != want {
			t.Fatalf("ipv6 %q: %v; netip %v", s, is["ipv6"], want)
		}
		if is["ipv4"] && !ipv4Text(s, true) {
			t.Fatalf("ipv4 %q fails the SMTP form", s)
		}
		if want := jsontext.Pointer(s).IsValid(); is["json-pointer"] != want {
			t.Fatalf("json-pointer %q: %v; jsontext %v", s, is["json-pointer"], want)
		}
		if is["relative-json-pointer"] && is["json-pointer"] {
			t.Fatalf("%q is a relative and an absolute JSON Pointer", s)
		}
		_ = formatEmail(s)
		_ = formatDuration(s)
	})
}

// addStringSeeds adds the data of each string test in the suite files that
// pattern matches as a seed.
func addStringSeeds(f *testing.F, pattern string) {
	f.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		f.Fatal(err)
	}
	for _, file := range files {
		for _, group := range readSuiteGroups(f, file) {
			for _, test := range group.Tests {
				var value string
				if test.Data.Kind() == '"' && json.Unmarshal(test.Data, &value) == nil {
					f.Add(value)
				}
			}
		}
	}
}

// checkFormatEdges checks that s, with the format results is, also has each
// format that a format of s implies. A date-time starts with a date.
func checkFormatEdges(t *testing.T, s string, is map[string]bool) {
	t.Helper()
	for _, edge := range [][2]string{
		{"uri", "uri-reference"},
		{"uri", "iri"},
		{"iri", "iri-reference"},
		{"uri-reference", "iri-reference"},
		{"iri-reference", "uri-template"},
		{"date-time", "date"},
	} {
		value := s
		if edge == [2]string{"date-time", "date"} && len(s) > 10 {
			value = s[:10]
		}
		if is[edge[0]] && !schemaFormatChecks[edge[1]](value) {
			t.Fatalf("%q is %s, but %q is not %s", s, edge[0], value, edge[1])
		}
	}
}

// checkASCIIFormats checks the formats that need ASCII or ignore ASCII case,
// with the format results is of s. Ascii reports whether s is ASCII.
func checkASCIIFormats(t *testing.T, s string, is map[string]bool, ascii bool) {
	t.Helper()
	if ascii {
		// T and Z can be lowercase.
		for _, other := range []string{strings.ToUpper(s), strings.ToLower(s)} {
			if is["date-time"] != formatDateTime(other) || is["time"] != formatTime(other) {
				t.Fatalf("date-time or time %q differs from %q", s, other)
			}
		}
	}
	if is["email"] && !ascii {
		t.Fatalf("email %q has a non-ASCII character", s)
	}
	if is["hostname"] && (!ascii || !is["uri-reference"]) {
		t.Fatalf("hostname %q is not an ASCII URI reference", s)
	}
	if ascii && (is["hostname"] != idna.Hostname(strings.ToUpper(s)) || is["hostname"] != idna.Hostname(strings.ToLower(s))) {
		t.Fatalf("hostname %q differs from its upper-case or lower-case form", s)
	}
}

// checkIDNFormats compares idn-hostname with hostname and idn-email with email,
// with the format results is of s. Ascii reports whether s is ASCII.
func checkIDNFormats(t *testing.T, s string, is map[string]bool, ascii bool) {
	t.Helper()
	// idn-hostname differs from hostname only in non-ASCII names and in
	// labels with "--" in the third and fourth positions that do not start
	// with "xn--".
	rldh := false
	for label := range strings.SplitSeq(s, ".") {
		rldh = rldh || len(label) >= 4 && label[2:4] == "--" && !strings.EqualFold(label[:2], "xn")
	}
	if ascii && !rldh && is["hostname"] != is["idn-hostname"] {
		t.Fatalf("%q: hostname %v, idn-hostname %v", s, is["hostname"], is["idn-hostname"])
	}
	if ascii && is["idn-hostname"] && !is["hostname"] {
		t.Fatalf("%q is idn-hostname, but not hostname", s)
	}
	if ascii && is["idn-email"] && !is["email"] {
		t.Fatalf("%q is idn-email, but not email", s)
	}
	// The domain of an idn-email is an idn-hostname.
	if local, domain, ok := strings.Cut(s, "@"); ok && !strings.HasPrefix(s, `"`) && !strings.HasPrefix(domain, "[") && formatIDNEmail(local+"@a") {
		if is["idn-email"] != idna.IDNHostname(domain) {
			t.Fatalf("idn-email %q: %v; idn-hostname %q: %v", s, is["idn-email"], domain, !is["idn-email"])
		}
	}
}

func ExampleCompileOptions_Compile() {
	schema, err := CompileOptions{AssertFormat: true}.Compile([]byte(`{"properties":{"day":{"format":"date"}}}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(schema.Validate([]byte(`{"day":"2024-02-29"}`)))
	fmt.Println(schema.Validate([]byte(`{"day":"2023-02-29"}`)))
	_, err = CompileOptions{AssertFormat: true}.Compile([]byte(`{"format":"unknown"}`))
	fmt.Println(err != nil)
	// Output:
	// <nil>
	// /day: format
	// true
}
