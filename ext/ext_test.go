package ext

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChecks(t *testing.T) {
	for _, tt := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"bcp47_language_tag", BCP47LanguageTag, []string{"en", "en-US", "zh_Hant", "i-klingon"}, []string{"", "e", "abcdefghi"}},
		{"bcp47_strict_language_tag", BCP47StrictLanguageTag, []string{"de", "en-US", "zh-yue-HK", "sl-rozaj-biske", "es-419", "i-klingon", "x-a"}, []string{"", "deu", "abcd", "es-999", "de-abcde", "en_US"}},
		{"eth_addr_checksum", EthereumAddressChecksum, []string{"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", "0x52908400098527886E0F7030069857D2E4169EE7", "0x27b1fdb04752bbc536007a920d24acb045561c26", "0x000000000000000000000000000000000000dEaD", "0xfB6916095ca1df60bB79Ce92cE3Ea74c37c5d359", "0x" + strings.Repeat("0", 40)}, []string{"", "0xFB6916095ca1df60bB79Ce92cE3Ea74c37c5d359", "0x5aAeb6053F3E94C9B9A09f33669435E7Ef1BeAed", "0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed", "0x5AAEB6053F3E94C9B9A09F33669435E7EF1BEAED", "0x000000000000000000000000000000000000dead", "0X5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAe"}},
		{"urn_rfc2141", URNRFC2141, []string{"urn:isbn:0451450523", "URN:a:%zz", "urn:ux:x", "urn:urna:b", "urn:a-:x"}, []string{"", "urn:a:", "urn::x", "urn:urn:x", "urn:uab:x", "urn:u:a:b", "urn:a:%4", "urn:a:~", "urn:-a:x", "urn:ab:x/"}},
		{"urn_rfc8141", URNRFC8141, []string{"urn:ab:x/y?+r?=q#f", "urn:urn:x", "urn:urn-1:x", "urn:ab:x?+r?=", "urn:ab:x?+a?+/b", "urn:ab:x#"}, []string{"", "urn:a:x", "urn:a-:x", "urn:urn-a:x", "urn:URN-0:x", "urn:ab:/x", "urn:ab:x?+", "urn:ab:x?+a?+b", "urn:ab:x?=a?=b", "urn:ab:x#a#b"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, s := range tt.valid {
				if !tt.check(s) {
					t.Errorf("rejected %q", s)
				}
			}
			for _, s := range tt.invalid {
				if tt.check(s) {
					t.Errorf("accepted %q", s)
				}
			}
		})
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	png := write("a.png", "\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
	apng := write("a.apng", "\x89PNG\r\n\x1a\n\x00\x00\x00\x00acTL")
	svg := write("a.svg", ` <svg xmlns="http://www.w3.org/2000/svg"/>`)
	text := write("a.txt", "plain text")
	for _, tt := range []struct {
		path, mime string
		image      bool
	}{
		{"", "", false}, {dir, "", false}, {filepath.Join(dir, "missing"), "", false},
		{png, "image/png", true}, {apng, "image/apng", false},
		{svg, "image/svg+xml", true}, {text, "", false},
	} {
		if Image(tt.path) != tt.image {
			t.Errorf("Image(%s) = %t", tt.path, !tt.image)
		}
		if tt.mime != "" && (!MIMEType(tt.path, tt.mime) || !MIMEType(tt.path, tt.mime[:strings.IndexByte(tt.mime, '/')]+"/*")) {
			t.Errorf("MIMEType(%s) does not match %s", tt.path, tt.mime)
		}
	}
	// mimetype adds a charset parameter to text types, so go-playground's
	// match fails for text/plain.
	for _, expected := range []string{"", "image", "image/", "/png", "text/plain"} {
		if MIMEType(text, expected) {
			t.Errorf("MIMEType(text, %q) passed", expected)
		}
	}
	for _, expected := range []string{"", "image", "image/", "/png", "text/plain"} {
		if MIMEType(png, expected) {
			t.Errorf("MIMEType(png, %q) passed", expected)
		}
	}
}
