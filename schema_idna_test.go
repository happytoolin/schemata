package velo

import (
	"strings"
	"testing"
)

func TestFormatHostname(t *testing.T) {
	long := strings.Repeat("a", 63)
	for _, tc := range []struct {
		s     string
		valid bool
	}{
		{"example.com", true},
		{"EXAMPLE.Com", true},
		{"1a.example", true},
		{"a--b", true},
		// RFC 1123 allows "--" in the third and fourth positions of a label
		// that does not start with "xn--".
		{"ab--cd", true},
		{long + ".com", true},
		{long + "a.com", false},
		{long + "." + long + "." + long + "." + long[:61], true},
		{long + "." + long + "." + long + "." + long[:62], false},
		{"", false},
		{".", false},
		{"a.", false},
		{".a", false},
		{"a..b", false},
		{"-a", false},
		{"a-", false},
		{"a_b", false},
		{"a b", false},
		{"bücher.example", false},
		{"XN--BCHER-KVA.example", true},
		{"xn--", false},
		{"xn--abc-", false}, // Decodes to "abc", with no non-ASCII character.
		{"xn--tda-", false},
		{"xn---tda", false},
		{"xn--a", false}, // U+0080, a control character.
		{"xn--tda.", false},
		{"xn--99999999a", false},
	} {
		if got := formatHostname(tc.s); got != tc.valid {
			t.Errorf("hostname %q: %v; want %v", tc.s, got, tc.valid)
		}
	}
}

// TestFormatHostnameULabel checks the IDNA2008 rules for the U-label of an
// A-label. Python idna 3.19 gives the same results, with the Bidi rule applied
// to every label of a name with an RTL label.
func TestFormatHostnameULabel(t *testing.T) {
	for _, tc := range []struct {
		u, a  string
		valid bool
	}{
		{"bücher", "xn--bcher-kva", true},
		{"ß", "xn--zca", true},
		{"ς", "xn--3xa", true},
		{"à", "xn--0ca", true},
		{"ä\u0308", "xn--4ca01i", true},
		{"À", "xn--3ba", false},      // Not stable under NFKC_Casefold.
		{"💩", "xn--ls8h", false},     // A symbol.
		{"Ⅷ", "xn--x4g", false},      // A compatibility character.
		{"\u0378", "xn--zva", false}, // Unassigned.
		// NFC.
		{"a\u0300", "xn--a-vbb", false},
		{"\u1100\u1161", "xn--ypd8q", false},
		{"가", "xn--o39a", true},
		{"가\u11a8", "xn--rud7310f", false},
		{"각", "xn--p39a", true},
		{"ḍ\u0307", "xn--rsa949k", true},
		{"ḋ\u0323", "xn--kta988k", false},
		// Hyphens and a leading combining mark.
		{"ab--ü", "xn--ab---3ra", false},
		{"-ü", "xn----eha", false},
		{"ü-", "xn----dha", false},
		{"\u0300a", "xn--a-ubb", false},
		// CONTEXTO.
		{"l·l", "xn--ll-0ea", true},
		{"a·l", "xn--al-0ea", false},
		{"l·", "xn--l-gda", false},
		{"͵α", "xn--wva4j", true},
		{"͵a", "xn--a-jib", false},
		{"א׳", "xn--4db4e", true},
		{"a׳", "xn--a-0jc", false},
		{"・ア", "xn--cckyj", true},
		{"a・b", "xn--ab-3n4a", false},
		{"ا٠١", "xn--mgb8id", true},
		{"ا٠۱", "xn--mgb8i1r", false},
		// CONTEXTJ.
		{"क\u094d\u200cष", "xn--11b2ezcs70k", true},
		{"क\u094d\u200dष", "xn--11b2ezcw70k", true},
		{"ب\u200cب", "xn--ngba799q", true},
		{"ب\u200c", "xn--ngb073k", false},
		{"a\u200cb", "xn--ab-j1t", false},
		{"a\u200db", "xn--ab-m1t", false},
		{"ᠠ\u200ca", "xn--a-v4jw74b", false},
		// The Bidi rule.
		{"א", "xn--4db", true},
		{"اب", "xn--mgbc", true},
		{"ا1", "xn--1-ymc", true},
		{"א1א", "xn--1-zhcb", true},
		{"א١", "xn--4db40a", true},
		{"א1١", "xn--1-zhc05b", false},
		{"٠١", "xn--8hbc", false},
		{"aא", "xn--a-0hc", false},
		{"אa", "xn--a-zhc", false},
		{"a\u05bf", "xn--a-1gc", true},
		{"א\u05bf", "xn--ndb7a", true},
		{"א.a1", "xn--4db.a1", true},
		{"א.1a", "xn--4db.1a", false}, // An LTR label must start with L.
		{"1a.ü", "1a.xn--tda", true},  // The rule applies only with an RTL label.
	} {
		var labels []string
		for label := range strings.SplitSeq(tc.u, ".") {
			if strings.ContainsFunc(label, func(r rune) bool { return r >= 0x80 }) {
				label = "xn--" + punycodeString(t, label)
			}
			labels = append(labels, label)
		}
		if a := strings.Join(labels, "."); a != tc.a {
			t.Errorf("%+q: A-label %q; want %q", tc.u, a, tc.a)
		}
		if got := formatHostname(tc.a); got != tc.valid {
			t.Errorf("hostname %q (%+q): %v; want %v", tc.a, tc.u, got, tc.valid)
		}
	}
	// An A-label has at most 63 octets.
	for n := 1; n < 80; n++ {
		a := "xn--" + punycodeString(t, strings.Repeat("ü", n))
		if got := formatHostname(a); got != (len(a) <= idnaLabelLength) {
			t.Errorf("hostname of %d octets: %v", len(a), got)
		}
	}
}

func TestIDNANFC(t *testing.T) {
	for _, tc := range []struct {
		u   string
		nfc bool
	}{
		{"a", true},
		{"à", true},
		{"a\u0300", false},
		{"ä\u0308", true},
		{"ḍ\u0307", true},
		{"ḋ\u0323", false},
		{"d\u0323\u0307", false},
		{"ạ\u0300", true}, // No code point composes ạ with a grave.
		{"a\u0323\u0300", false},
		{"a\u0300\u0323", false},
		{"가", true},
		{"\u1100\u1161", false},
		{"가\u11a8", false},
		{"\u1100\u1161\u11a8", false},
		{"각", true},
		{"क\u093c", true}, // U+0958 is excluded from composition.
		{"เก", true},
	} {
		if got := idnaIsNFC([]rune(tc.u)); got != tc.nfc {
			t.Errorf("NFC %+q: %v; want %v", tc.u, got, tc.nfc)
		}
	}
}

func punycodeString(t *testing.T, s string) string {
	t.Helper()
	var encoded [256]byte
	n, ok := punycodeEncode(encoded[:], []rune(s))
	if !ok {
		t.Fatalf("encode %q: no room", s)
	}
	return string(encoded[:n])
}
