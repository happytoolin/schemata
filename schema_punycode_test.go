package velo

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// punycodeSamples are samples of RFC 3492 section 7.1, and limits.
var punycodeSamples = []struct{ text, encoded string }{
	{"ليهمابتكلموشعربي؟", "egbpdaj6bu4bxfgehfvwxn"},
	{"他们为什么不说中文", "ihqwcrb4cv8a8dqg056pqjye"},
	{"他們爲什麽不說中文", "ihqwctvzc91f659drss3x8bo0yb"},
	{"Pročprostěnemluvíčesky", "Proprostnemluvesky-uyb24dma41a"},
	{"почемужеонинеговорятпорусски", "b1abfaaepdrnnbgefbadotcwatmq2g4l"},
	{"PorquénopuedensimplementehablarenEspañol", "PorqunopuedensimplementehablarenEspaol-fmd56a"},
	{"3年B組金八先生", "3B-ww4c5e180e575a65lsy2b"},
	{"ひとつ屋根の下2", "2-u9tlzr9756bt3uc0v"},
	{"パフィーdeルンバ", "de-jg4avhby1noc0d"},
	{"そのスピードで", "d9juau41awczczp"},
	{"-> $1.00 <-", "-> $1.00 <--"},
	{"\u0080", "a"},
	{"\U0010FFFF", "dn32g"},
}

func TestPunycode(t *testing.T) {
	for _, tc := range punycodeSamples {
		var encoded [64]byte
		n, ok := punycodeEncode(encoded[:], []rune(tc.text))
		if !ok || string(encoded[:n]) != tc.encoded {
			t.Errorf("encode %q: %q, %v; want %q", tc.text, encoded[:n], ok, tc.encoded)
		}
		if _, ok := punycodeEncode(encoded[:len(tc.encoded)-1], []rune(tc.text)); ok {
			t.Errorf("encode %q into %d bytes: ok", tc.text, len(tc.encoded)-1)
		}
		want := []rune(asciiLowerString(tc.text))
		for _, s := range []string{tc.encoded, strings.ToUpper(tc.encoded)} {
			var decoded [64]rune
			u, ok := punycodeDecode(decoded[:], s)
			if !ok || !slices.Equal(u, want) {
				t.Errorf("decode %q: %q, %v; want %q", s, string(u), ok, tc.text)
			}
			if _, ok := punycodeDecode(decoded[:0:len(want)-1], s); ok {
				t.Errorf("decode %q into %d code points: ok", s, len(want)-1)
			}
		}
	}
	invalid := []string{
		"-tda",      // A delimiter at the start is not a digit.
		"ü-tda",     // A basic code point must be ASCII.
		"t",         // A digit that is not the last of its number.
		"tda!",      // Not a digit.
		"99999999a", // A delta that overflows.
	}
	// The encoder does not check its input.
	for _, r := range []rune{0xD800, 0xDFFF, utf8.MaxRune + 1} {
		var encoded [64]byte
		n, _ := punycodeEncode(encoded[:], []rune{r})
		invalid = append(invalid, string(encoded[:n]))
	}
	for _, s := range invalid {
		var decoded [64]rune
		if u, ok := punycodeDecode(decoded[:], s); ok {
			t.Errorf("decode %q: %q; want an error", s, string(u))
		}
	}
}

// FuzzPunycode checks that decoding and encoding are inverses.
func FuzzPunycode(f *testing.F) {
	for _, tc := range punycodeSamples {
		f.Add(tc.text)
		f.Add(tc.encoded)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var decoded, again [128]rune
		var encoded [1024]byte
		u, ok := punycodeDecode(decoded[:], s)
		if u2, ok2 := punycodeDecode(again[:], []byte(s)); ok2 != ok || !slices.Equal(u2, u) {
			t.Fatalf("decode %q: %q, %v from a string; %q, %v from bytes", s, string(u), ok, string(u2), ok2)
		}
		if ok {
			n, ok := punycodeEncode(encoded[:], u)
			if !ok || !strings.EqualFold(string(encoded[:n]), s) {
				t.Fatalf("decode %q: %q, which encodes to %q, %v", s, string(u), encoded[:n], ok)
			}
		}
		if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 100 {
			return
		}
		n, ok := punycodeEncode(encoded[:], []rune(s))
		if !ok {
			t.Fatalf("encode %q: no room in %d bytes", s, len(encoded))
		}
		u, ok = punycodeDecode(decoded[:], encoded[:n])
		if want := []rune(asciiLowerString(s)); !ok || !slices.Equal(u, want) {
			t.Fatalf("encode %q: %q, which decodes to %q, %v", s, encoded[:n], string(u), ok)
		}
	})
}

func asciiLowerString(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = asciiLower(c)
	}
	return string(b)
}
