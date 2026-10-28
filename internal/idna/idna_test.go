package idna

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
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
		if got := Hostname(tc.s); got != tc.valid {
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
		if got := Hostname(tc.a); got != tc.valid {
			t.Errorf("hostname %q (%+q): %v; want %v", tc.a, tc.u, got, tc.valid)
		}
	}
	// An A-label has at most 63 octets.
	for n := 1; n < 80; n++ {
		a := "xn--" + punycodeString(t, strings.Repeat("ü", n))
		if got := Hostname(a); got != (len(a) <= labelLength) {
			t.Errorf("hostname of %d octets: %v", len(a), got)
		}
	}
}

// TestFormatIDNHostname checks the UTS 46 mapping and the IDNA2008 checks.
// Python idna 3.19 gives the same results, with the Bidi rule applied to
// every label of a name with an RTL label.
func TestFormatIDNHostname(t *testing.T) {
	for _, tc := range []struct {
		s     string
		valid bool
	}{
		{"example.com", true},
		{"EXAMPLE.com", true},
		{"bücher.example", true},
		{"BÜCHER.example", true},
		{"xn--bcher-kva.example", true},
		{"ab--cd", false},
		{"a--b", true},
		{"a_b", false},
		{"a b", false},
		{"", false},
		{".", false},
		{"a.", false},
		{"a..b", false},
		{"a。b", true},
		{"a．b", true},
		{"a｡b", true},
		{"。a", false},
		{"ＡＢ", true},
		{"１２３", true},
		{"a\u200bb", true},
		{"a\u00adb", true},
		{"⒈", false},
		{"⒈a", false},
		{"cafe\u0301.com", true},
		{"ｘｎ--nxasmq6b", true},
		{"xn--NXASMQ6B", true},
		{"ß", true},
		{"ς", true},
		{"Σ", true},
		{"ẞ", true},
		{"İ", true},
		{"Ω", true},
		{"क़", true},
		{"ﬁ", true},
		{"\u3164", false},
		{"\u115f", false},
		{"\u1100\u1161", true},
		{"\u1100\u1161\u11a8", true},
		{"ا١", true},
		{"א.1a", false},
		{"א.a1", true},
		{"א。a1", true},
		{"a\u0300", true},
		{"\u0300a", false},
		{"क\u094d\u200cष", true},
		{"a\u200cb", false},
		{"·", false},
		{"l·l", true},
		{"L·L", true},
		{"․", false},
		{"a․b", false},
		{strings.Repeat("a", 63), true},
		{strings.Repeat("a", 64), false},
		{strings.Repeat("ａ", 63), true},
		{strings.Repeat("ａ", 64), false},
		{strings.Repeat("ü", 56), true},
		{strings.Repeat("ü", 57), true},
		{"a\ufe00b", true},
		{"a\U000e0100b", true},
		{"💩", false},
		{"a\u0340", true},
		{"à", true},
		{"Å", true},
		{"\u2000", false},
		{"a\u3000b", false},
		{"-a", false},
		{"a-", false},
		{"－a", false},
		{"xn--zca", true},
		{"xn--", false},
		{"xn--abc-", false},
		{"ẛ\u0323", true},
		{"A\u030a", true},
		{"Å", true},
		{"ǅ", true},
		{"Ⅳ", true},
		// Ignored code points do not count toward a limit.
		{"a" + strings.Repeat("\u00ad", 1000) + "b", true},
		{strings.Repeat("a\u0300", 100), false},
		{strings.Repeat("a", 64) + "." + strings.Repeat("a", 64), false},
	} {
		if got := IDNHostname(tc.s); got != tc.valid {
			t.Errorf("idn-hostname %+q: %v; want %v", tc.s, got, tc.valid)
		}
	}
}

// TestIDNAMap checks each kind of UTS 46 mapping.
func TestIDNAMap(t *testing.T) {
	for _, tc := range []struct{ r, want string }{
		{"a", "a"},
		{"A", "a"},
		{"ß", "ß"},     // A deviation is kept.
		{"\u00ad", ""}, // Ignored.
		{"Ａ", "a"},     // Delta.
		{"Ā", "ā"},     // Delta2, at an even distance.
		{"ā", "ā"},     // Delta2, at an odd distance.
		{"。", "."},     // A label separator.
		{"Ⅳ", "iv"},    // Sequence.
		{"ﷺ", "صلى الله عليه وسلم"},
		{"⒈", "⒈"}, // Disallowed code points are kept.
		{"\U000e0100", ""},
	} {
		var buf [32]rune
		in, _ := utf8.DecodeRuneInString(tc.r)
		got, ok := mapRune(buf[:0], in)
		if !ok || string(got) != tc.want {
			t.Errorf("map %+q: %+q, %v; want %+q", tc.r, string(got), ok, tc.want)
		}
		if n := len([]rune(tc.want)); n > 0 {
			if _, ok := mapRune(buf[:0:n-1], in); ok {
				t.Errorf("map %+q into %d code points: ok", tc.r, n-1)
			}
		}
	}
}

// TestRangeIndexBlocks checks that the block index of each range table gives
// the same entry as a search of the whole table, for each code point.
func TestRangeIndexBlocks(t *testing.T) {
	for _, tc := range []struct {
		name          string
		table, blocks string
		size          int
	}{
		{"properties", properties, propertiesBlocks, 5},
		{"combiningClasses", combiningClasses, combiningClassesBlocks, 4},
		{"compositions", compositions, compositionsBlocks, 9},
		{"mappings", mappings, mappingsBlocks, 6},
	} {
		for r := range rune(utf8.MaxRune + 1) {
			lo, hi := 0, len(tc.table)/tc.size
			for hi-lo > 1 {
				if mid := (lo + hi) / 2; codePoint(tc.table, mid*tc.size) <= r {
					lo = mid
				} else {
					hi = mid
				}
			}
			if got := rangeIndex(tc.table, tc.blocks, tc.size, r); got != lo {
				t.Fatalf("%s %#x: entry %d; want %d", tc.name, r, got, lo)
			}
		}
	}
}

// TestIDNAMapASCII checks that mapRune maps ASCII as the mappings table does.
func TestIDNAMapASCII(t *testing.T) {
	for r := range rune(utf8.RuneSelf) {
		var a, b [4]rune
		got, gotOK := mapRune(a[:0], r)
		want, wantOK := mapTable(b[:0], r)
		if gotOK != wantOK || !slices.Equal(got, want) {
			t.Errorf("map %#x: %+q, %v; want %+q, %v", r, string(got), gotOK, string(want), wantOK)
		}
	}
}

// TestIDNANFCBelowCombining checks that each pair of code points below
// combiningStart that the mapping keeps is in NFC, so quickNFC may skip their
// properties.
func TestIDNANFCBelowCombining(t *testing.T) {
	var kept []rune
	for r := range rune(combiningStart) {
		var buf [4]rune
		if m, ok := mapRune(buf[:0], r); ok && len(m) == 1 && m[0] == r {
			kept = append(kept, r)
		}
	}
	var scratch, nfc [2 * maxDecomposition]rune
	var classes [len(scratch)]uint8
	for _, a := range kept {
		for _, b := range kept {
			pair := []rune{a, b}
			u, ok := toNFC(nfc[:0], scratch[:0], classes[:], pair)
			if !ok || !slices.Equal(u, pair) {
				t.Fatalf("NFC %+q: %+q, %v", string(pair), string(u), ok)
			}
		}
	}
}

// TestIDNANFCStarters checks the conditions of the quick check of UAX #15
// for each code point with nfcStarter: its combining class is 0, NFC keeps
// it, and the first code point of its decomposition is a starter that no
// primary composite has as its second code point. Then no composition joins
// two such code points, so NFC keeps each sequence of them, and quickNFC and
// uLabel may skip toNFC.
func TestIDNANFCStarters(t *testing.T) {
	second := map[rune]bool{}
	for k := range len(compositionOrder) / 2 {
		second[codePoint(compositions, compositionIndex(k)+6)] = true
	}
	for v := range rune(hangulVCount) {
		second[hangulV+v] = true
	}
	for tc := rune(1); tc < hangulTCount; tc++ {
		second[hangulT+tc] = true
	}
	var starters []rune
	var decomposed, scratch, nfc [2 * maxDecomposition]rune
	var classes [len(scratch)]uint8
	for r := range rune(utf8.MaxRune + 1) {
		if propertiesOf(r)&nfcStarter == 0 {
			continue
		}
		starters = append(starters, r)
		d, ok := decompose(decomposed[:0], r)
		if !ok || combiningClass(r) != 0 || combiningClass(d[0]) != 0 || second[d[0]] {
			t.Fatalf("%U: decomposition %+q, class %d", r, string(d), combiningClass(r))
		}
		if u, ok := toNFC(nfc[:0], scratch[:0], classes[:], []rune{r}); !ok || !slices.Equal(u, []rune{r}) {
			t.Fatalf("NFC %U: %+q", r, string(u))
		}
	}
	if len(starters) < 100_000 {
		t.Fatalf("only %d code points have nfcStarter", len(starters))
	}
	// Check the result on pairs as well, from a fixed seed.
	rng := rand.New(rand.NewPCG(1, 2))
	for range 100_000 {
		pair := []rune{starters[rng.IntN(len(starters))], starters[rng.IntN(len(starters))]}
		if u, ok := toNFC(nfc[:0], scratch[:0], classes[:], pair); !ok || !slices.Equal(u, pair) {
			t.Fatalf("NFC %+q: %+q", string(pair), string(u))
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
		if got := isNFC([]rune(tc.u)); got != tc.nfc {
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
