package bcp47

import (
	"strings"
	"testing"

	"github.com/happytoolin/velo/internal/codetable"
)

// The benchmarks module compares both rules with go-playground on every
// subtag and on fuzzed tags. These cases show the main behaviors.
func TestBCP47(t *testing.T) {
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"bcp47_language_tag", LanguageTag, []string{
			"en", "EN_us", "deu", "zh-yue-HK", "en-Latn-US", "en-419", "de-1996-1901", "sl-rozaj-biske-1994",
			"en-u-ca-gregory-ca-gregory", "en-t-k0-qwerty", "x-a", "root", "i-klingon", "art-lojba\u016e",
			// x/text drops the rest of the tag after a subtag that does not fit a -t extension.
			"en-t-en-us-ab-!!",
			// x/text keeps a stale end after it sorts variants.
			"en-1996-1901-ab", "en-1996-1901-t",
		}, []string{
			"", "x", "e1", "abcd", "en-", "en--us", "en-AB", "en-Latx", "en-a1", "en-1901-abcde", "en-u", "en-a-b",
			"en-u-ca-gregory-ca-buddhist", "en-t-zz", "en-1996-1901-ab-cd", "en-!", "\u212ao",
			"en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-aluku",
		}},
		{"bcp47_strict_language_tag", StrictLanguageTag, []string{
			"en", "EN-us", "de-1996-1901", "zh-yue", "sgn-ase", "en-Latn-US", "en-419", "en-u-cu-usd-ca-gregory",
			"en-t-de-usa", "en-x-abc", "x-a", "i-klingon", "zh-min-nan", "\u212ao", "t\u0130",
			"en-t-en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-aluku",
		}, []string{
			"", "deu", "en_us", "en-yue", "en-aao", "sgn-ase-asf-bfi-bzs", "en-840", "en-USA", "en-abcde", "en-1901-1994x",
			"en-u-ca-gregory-ca-gregory", "en-a-bc-a-de", "en-t-de-840", "en-t-deu", "x-abc-def", "root", "en-us-posix",
			"\u017f", "en-\xff",
		}},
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
	for _, check := range []func(string) bool{LanguageTag, StrictLanguageTag} {
		// A long tag uses a heap copy for the x/text steps.
		check("en-" + strings.Repeat("1901-", 100) + "x-a")
		if allocs := testing.AllocsPerRun(100, func() { check("zh-Hant-TW-u-nu-hanidec-ca-chinese") }); allocs != 0 {
			t.Errorf("%v allocations", allocs)
		}
	}
}

func TestBCP47Tables(t *testing.T) {
	for _, table := range []string{bcp47ShortLanguages3, bcp47Scripts, bcp47Regions3, bcp47ShortRegions3, bcp47IANARegions} {
		codes := strings.Fields(table)
		for i, code := range codes {
			if i > 0 && codes[i-1] >= code || len(code) != len(codes[0]) || !codetable.Contains(table, code) {
				t.Fatalf("table order or lookup failed at %q", code)
			}
		}
	}
	for order, name := range bcp47VariantNames {
		if got, _, ok := bcp47Variant(name); !ok || int(got) != order {
			t.Errorf("variant %s has order %d, want %d", name, got, order)
		}
	}
}
