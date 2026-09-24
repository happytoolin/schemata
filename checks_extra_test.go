package velo

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestExtraChecks(t *testing.T) {
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"alpha", Alpha, []string{"AbZ", "letters"}, []string{"", "a0", "a_", "é", "[", "{", "\xff"}},
		{"alphanum", Alphanum, []string{"Ab09"}, []string{"", "a_", "é", "\xff"}},
		{"alphaunicode", AlphaUnicode, []string{"Émilie", "東京", "Καλημέρα"}, []string{"", "a1", "e\u0301", "\xff", "🙂"}},
		{"alphanumunicode", AlphanumUnicode, []string{"東京１２", "Ⅷ", "½"}, []string{"", "a_", "e\u0301", "\xff"}},
		{"ascii", ASCII, []string{"", "abc\x00\n\x7f"}, []string{"é", "\x80", "\xff"}},
		{"printascii", PrintASCII, []string{"", " !~"}, []string{"\x1f", "\x7f", "é", "\xff"}},
		{"number", Number, []string{"0", "00123", strings.Repeat("9", 1000)}, []string{"", "+1", "-1", "1.0", "１", "\xff"}},
		{"numeric", Numeric, []string{"0", "001", "+01.20", "-0.5", strings.Repeat("9", 1000)}, []string{"", "+", ".5", "1.", "1.2.3", "1e3", "NaN", "Inf", " 1", "１", "1\xff"}},
		{"boolean", Boolean, []string{"1", "0", "t", "f", "T", "F", "true", "false", "True", "False", "TRUE", "FALSE"}, []string{"", "yes", "True ", "tRuE", "2", "\xff"}},
		{"lowercase", Lowercase, []string{"hello", "é", "123!", "東京"}, []string{"", "Hello", "É", "\xff"}},
		{"uppercase", Uppercase, []string{"HELLO", "É", "123!", "東京"}, []string{"", "Hello", "é", "\xff"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, s := range tc.valid {
				if !tc.check(s) {
					t.Errorf("rejected %q", s)
				}
			}
			for _, s := range tc.invalid {
				if tc.check(s) {
					t.Errorf("accepted %q", s)
				}
			}
		})
	}
}

func FuzzExtraChecks(f *testing.F) {
	checks := []struct {
		check  func(string) bool
		oracle *regexp.Regexp
	}{
		{Alpha, regexp.MustCompile(`^[A-Za-z]+$`)},
		{Alphanum, regexp.MustCompile(`^[A-Za-z0-9]+$`)},
		{AlphaUnicode, regexp.MustCompile(`^\p{L}+$`)},
		{AlphanumUnicode, regexp.MustCompile(`^[\p{L}\p{N}]+$`)},
		{ASCII, regexp.MustCompile("^[\x00-\x7f]*$")},
		{PrintASCII, regexp.MustCompile("^[\x20-\x7e]*$")},
		{Number, regexp.MustCompile(`^[0-9]+$`)},
		{Numeric, regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?$`)},
	}
	for _, seed := range []string{"", "Ab09", "東京Ⅷ", "e\u0301", "abc\xff", "+12.34", "TRUE", strings.Repeat("z", 65)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for i, c := range checks {
			if c.check(s) != c.oracle.MatchString(s) {
				t.Fatalf("predicate %d: %q", i, s)
			}
		}
		_, err := strconv.ParseBool(s)
		if Boolean(s) != (err == nil) {
			t.Fatal("boolean", s)
		}
		if Lowercase(s) != (s != "" && s == strings.ToLower(s)) || Uppercase(s) != (s != "" && s == strings.ToUpper(s)) {
			t.Fatal("case", s)
		}
	})
}
