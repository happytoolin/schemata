package imagetype

import "testing"

func TestDetect(t *testing.T) {
	for data, want := range map[string]string{
		"":                            "",
		"GIF89a":                      "image/gif",
		"PK\x03\x04GIF89a":            "",
		"P1\n# comment\n2 +2\n":       "image/x-portable-bitmap",
		"P1\n2 0\n":                   "",
		"P2\n9223372036854775808 1\n": "",
		"P7\nWIDTH 1\nHEIGHT 1\nDEPTH 1\nMAXVAL 1\nENDHDR\n":   "image/x-portable-arbitrarymap",
		"\t\x0c\r\n<svg xmlns=\"http://www.w3.org/2000/svg\">": "",
		"<?xml version=\"1.0\"?>\n<svg>":                       "image/svg+xml",
	} {
		if got := Detect([]byte(data)); got != want {
			t.Errorf("Detect(%q) = %q, want %q", data, got, want)
		}
	}
}
