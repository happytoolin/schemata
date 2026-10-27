package velo

import (
	"strings"
	"testing"
)

func TestEncodingChecks(t *testing.T) {
	sha := strings.Repeat("0a", 32)
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"base64", Base64, []string{"dmVsbw==", "dmVsbzE=", "dmVs", "+/+/"}, []string{"", "dmVsbw", "dmVsbw=", "dmVs===", "====", "dm=s", "-_-_", "dmVs\n"}},
		{"base64url", Base64URL, []string{"dmVsbw==", "-_-_", "ab-="}, []string{"", "+/+/", "dmVsbw", "a==="}},
		{"base64rawurl", Base64RawURL, []string{"ab", "abc", "abcd", "abcdef", "-_"}, []string{"", "a", "abcde", "ab==", "+/"}},
		{"base32", Base32, []string{"MZXW6===", "MZXW6YQ=", "MZXW6YTB", "MY======", "MZXQ====", "MZXW6YTBOI======"}, []string{"", "MZXW6", "mzxw6===", "M=======", "MZX=====", "MZXW6Y==", "========", "MZXW6YT1"}},
		{"html", HTML, []string{"<b>", "</p>", "x <a href=1> y", "<a\r>", "<<b>", "<é<b>", "<a\n<b>"}, []string{"", "<>", "< b>", "<1>", "<a", "<a\n>", "</>", "a>b", "<abcde\nx"}},
		{"html_encoded", HTMLEncoded, []string{"&lt", "a &amp; b", "&#41", "&#x2F;", "&quot", "&#Ab"}, []string{"", "&", "&l", "&#4", "&#x4", "&#X41", "&#zz"}},
		{"url_encoded", URLEncoded, []string{"", "a%20b", "%2f%2F", "plain text", "é"}, []string{"%", "%2", "%zz", "a%2"}},
		{"datauri", DataURI, []string{"data:,velo", "data:text/plain;base64,dmVsbw==", "data:x,abcd"}, []string{"", "data:x,a,bc", "data:", "data:,", "data:text/plain,vel", "Data:,velo", "x data:,velo"}},
		{"multibyte", Multibyte, []string{"", "é", "abc東", "\xff"}, []string{"a", "abc"}},
		{"jwt", JWT, []string{"a.b.", "a.b.c", "eyJhbGci.eyJzdWIi.SflKx-_w"}, []string{"", "a.b", ".b.c", "a..c", "a.b.c.d", "a.b.c=", "a+.b.c"}},
		{"sha256", func(s string) bool { return LowerHex(s, 64) }, []string{sha}, []string{"", sha[1:], sha + "0", strings.ToUpper(sha), sha[:63] + "g"}},
		{"alphaspace", AlphaSpace, []string{"a", " ", "Velo Rules"}, []string{"", "a1", "a\tb", "é"}},
		{"alphanumspace", AlphanumSpace, []string{"a", " ", "Velo 2"}, []string{"", "a-1", "a\tb", "é"}},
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
