package compare

import (
	"bufio"
	"bytes"
	"compress/gzip"
	json "encoding/json/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/happytoolin/velo/jsonschema"
	"golang.org/x/net/idna"
	"golang.org/x/text/secure/bidirule"
	"golang.org/x/text/unicode/bidi"
	"golang.org/x/text/unicode/norm"
)

// idnaCase is one string of testdata/idna/corpus.json.gz with the result of
// each format.
type idnaCase struct {
	input   string
	results map[string]bool
}

// idnaCorpus reads the cross-check corpus that testdata/idna/corpus.py
// writes from Python idna.
func idnaCorpus(tb testing.TB) []idnaCase {
	tb.Helper()
	raw, err := os.ReadFile("testdata/idna/corpus.json.gz")
	if err != nil {
		tb.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		tb.Fatal(err)
	}
	var corpus struct {
		Cases [][3]any `json:"cases"`
	}
	if err := json.UnmarshalRead(zr, &corpus); err != nil {
		tb.Fatal(err)
	}
	out := make([]idnaCase, len(corpus.Cases))
	for i, c := range corpus.Cases {
		input, ok1 := c[0].(string)
		hostname, ok2 := c[1].(bool)
		idn, ok3 := c[2].(bool)
		if !ok1 || !ok2 || !ok3 {
			tb.Fatalf("case %d has the wrong types: %v", i, c)
		}
		out[i] = idnaCase{input, map[string]bool{"hostname": hostname, "idn-hostname": idn}}
	}
	return out
}

func compileFormat(tb testing.TB, format string) *jsonschema.Schema {
	tb.Helper()
	s, err := jsonschema.CompileOptions{AssertFormat: true}.Compile([]byte(`{"format":"` + format + `"}`))
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

func checkString(tb testing.TB, s *jsonschema.Schema, value string) bool {
	tb.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		tb.Fatal(err)
	}
	return s.IsValid(body)
}

// TestIDNACorpus compares the hostname and idn-hostname formats with the
// results of Python idna in the corpus.
func TestIDNACorpus(t *testing.T) {
	cases := idnaCorpus(t)
	for _, format := range []string{"hostname", "idn-hostname"} {
		s := compileFormat(t, format)
		failed := 0
		for _, c := range cases {
			if got := checkString(t, s, c.input); got != c.results[format] {
				t.Errorf("%s %+q: %v; Python idna %v", format, c.input, got, c.results[format])
				failed++
				if failed == 20 {
					t.Fatal("too many differences")
				}
			}
		}
	}
}

// idnaClass is a range of testdata/idna/classes.txt.
type idnaClass struct {
	lo, hi rune
	name   string
}

// idnaClasses reads the PVALID, CONTEXTJ, and CONTEXTO ranges of Python idna.
func idnaClasses(tb testing.TB) []idnaClass {
	tb.Helper()
	raw, err := os.ReadFile("testdata/idna/classes.txt")
	if err != nil {
		tb.Fatal(err)
	}
	var out []idnaClass
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		cps, name, _ := strings.Cut(line, ";")
		first, last, _ := strings.Cut(cps, "..")
		lo, err1 := strconv.ParseUint(first, 16, 32)
		hi, err2 := strconv.ParseUint(last, 16, 32)
		if err1 != nil || err2 != nil {
			tb.Fatalf("bad line %q", line)
		}
		out = append(out, idnaClass{rune(lo), rune(hi), name})
	}
	if err := sc.Err(); err != nil {
		tb.Fatal(err)
	}
	return out
}

// idnaClassOf returns the class of r: PVALID, CONTEXTJ, CONTEXTO, or "" for
// a code point that IDNA2008 does not allow.
func idnaClassOf(classes []idnaClass, r rune) string {
	i, found := slices.BinarySearchFunc(classes, r, func(c idnaClass, r rune) int {
		switch {
		case c.hi < r:
			return -1
		case c.lo > r:
			return 1
		}
		return 0
	})
	if !found {
		return ""
	}
	return classes[i].name
}

// idnaLookup applies the nontransitional UTS 46 mapping and NFC. Its ToASCII
// method gives the ASCII form of a name, even when it reports an error.
var idnaLookup = idna.New(idna.MapForLookup(), idna.Transitional(false))

// FuzzIDNAReference compares the hostname format with the Registration
// profile of golang.org/x/net/idna, which follows UTS 46, and with
// golang.org/x/text/secure/bidirule. It checks each input string, and the
// ASCII form of the string from the Punycode profile.
//
// The idn-hostname format must accept a name exactly when the hostname
// format accepts the ASCII form of the name from idnaLookup, and that form
// has no label with "--" in the third and fourth positions that does not
// start with "xn--".
//
// These known differences are not errors:
//
//   - RFC 1123 allows "--" in the third and fourth positions of a label that
//     does not start with "xn--". The UTS 46 CheckHyphens rule rejects it.
//   - x/net looks for "--" in the third and fourth bytes of a U-label, not
//     in the third and fourth code points. It rejects "ǐ--a" and accepts
//     "क0--0".
//   - x/net accepts code points that IDNA2008 does not allow: UTS 46 keeps
//     some code points that are DISALLOWED, such as U+19DA.
//   - x/net does not apply the CONTEXTO rules of RFC 5892.
//   - x/net accepts a ZERO WIDTH NON-JOINER that a non-joining code point
//     follows. The CONTEXTJ rule of RFC 5892 rejects it.
//   - x/text/unicode/norm puts U+034F COMBINING GRAPHEME JOINER after 30
//     non-starters in a row, as the Stream-Safe Text Format of UAX #15
//     section 13 does. So x/net rejects a label with a longer run. NFC has
//     no such limit.
//
// The classes of Python idna in testdata/idna/classes.txt identify the code
// points of the second, third, and fourth differences.
func FuzzIDNAReference(f *testing.F) {
	// TestIDNACorpus checks every case. A sample keeps the fuzz baseline
	// short.
	for i, c := range idnaCorpus(f) {
		if i%10 == 0 {
			f.Add(c.input)
		}
	}
	hostname := compileFormat(f, "hostname")
	idn := compileFormat(f, "idn-hostname")
	classes := idnaClasses(f)
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			return
		}
		checkIDNHostname(t, hostname, idn, s)
		names := []string{s}
		if a, err := idna.Punycode.ToASCII(s); err == nil && a != s {
			names = append(names, a)
		}
		for _, name := range names {
			checkHostname(t, hostname, classes, name)
		}
	})
}

// checkIDNHostname checks that the idn-hostname format accepts s exactly when
// the hostname format accepts the ASCII form of s from idnaLookup, and that
// form has no label with "--" in the third and fourth positions that does not
// start with "xn--".
func checkIDNHostname(t *testing.T, hostname, idn *jsonschema.Schema, s string) {
	t.Helper()
	a, _ := idnaLookup.ToASCII(s)
	want := checkString(t, hostname, a)
	for label := range strings.SplitSeq(a, ".") {
		want = want && !(len(label) >= 4 && label[2:4] == "--" && label[:2] != "xn")
	}
	// x/net replaces an xn-- label that decodes to ASCII text with that
	// text, which is then valid. NFKC gives a superset of such labels.
	quirk := want && strings.Contains(norm.NFKC.String(strings.ToLower(s)), "xn--") || !want && addsJoiner(s)
	if got := checkString(t, idn, s); got != want && !quirk {
		t.Fatalf("idn-hostname %+q: %v; hostname of the ASCII form %q: %v", s, got, a, want)
	}
}

// checkHostname compares the hostname format with the Registration profile of
// x/net/idna for name. It checks the Bidi rule when Velo accepts name.
func checkHostname(t *testing.T, hostname *jsonschema.Schema, classes []idnaClass, name string) {
	t.Helper()
	got := checkString(t, hostname, name)
	if !isASCII(name) {
		if got {
			t.Fatalf("hostname %+q has a non-ASCII character", name)
		}
		return
	}
	lower := strings.ToLower(name)
	_, err := idna.Registration.ToASCII(lower)
	if want := err == nil; got != want {
		if why := idnaExplain(classes, lower, got); why == "" {
			t.Fatalf("hostname %q: %v; x/net/idna %v (%v)", name, got, want, err)
		}
	}
	if got {
		checkBidiRule(t, lower)
	}
}

// idnaExplain returns the known difference that explains a different result
// for the lower-case ASCII name, or "". got is the result of Velo.
func idnaExplain(classes []idnaClass, name string, got bool) string {
	for label := range strings.SplitSeq(name, ".") {
		if !strings.HasPrefix(label, "xn--") {
			if got && len(label) >= 4 && label[2:4] == "--" {
				return "a label with -- in the third and fourth positions"
			}
			continue
		}
		u, err := idna.Punycode.ToUnicode(label)
		if err != nil {
			continue
		}
		r := []rune(u)
		if len(u) > 4 && u[2:4] == "--" != (len(r) >= 4 && string(r[2:4]) == "--") {
			return "-- in the third and fourth bytes or code points of a U-label"
		}
		if got && addsJoiner(u) {
			return "more than 30 non-starters in a row"
		}
		if got {
			continue
		}
		if why := codePointDifference(classes, u); why != "" {
			return why
		}
	}
	return ""
}

// addsJoiner reports whether the NFC form of x/text has a U+034F COMBINING
// GRAPHEME JOINER that s does not have. x/text adds it after 30 non-starters
// in a row.
func addsJoiner(s string) bool {
	return strings.Count(norm.NFC.String(s), "\u034f") > strings.Count(s, "\u034f")
}

// codePointDifference returns the known difference that explains why Velo
// rejects the U-label u when x/net accepts it, or "".
func codePointDifference(classes []idnaClass, u string) string {
	for _, r := range u {
		switch idnaClassOf(classes, r) {
		case "", "CONTEXTO":
			return "a DISALLOWED or CONTEXTO code point"
		case "CONTEXTJ":
			if r == 0x200C {
				return "a ZERO WIDTH NON-JOINER"
			}
		}
	}
	return ""
}

// checkBidiRule checks that each label of a name that Velo accepts passes the
// Bidi rule when a label is an RTL label.
func checkBidiRule(t *testing.T, name string) {
	t.Helper()
	var labels []string
	rtl := false
	for label := range strings.SplitSeq(name, ".") {
		if strings.HasPrefix(label, "xn--") {
			u, err := idna.Punycode.ToUnicode(label)
			if err != nil {
				t.Fatalf("hostname %q: label %q: %v", name, label, err)
			}
			label = u
		}
		rtl = rtl || bidirule.DirectionString(label) == bidi.RightToLeft
		labels = append(labels, label)
	}
	for _, label := range labels {
		if rtl && !bidirule.ValidString(label) {
			t.Fatalf("hostname %q: label %+q fails the Bidi rule of x/text", name, label)
		}
	}
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
