package velo

import "strings"

// The checks in this file follow go-playground/validator v10.30.5, except
// Hex, which has no go-playground form.

// Base64 accepts standard base64 with padding. The length is a nonzero
// multiple of 4.
func Base64(s string) bool { return base64Regex().MatchString(s) }

// Base64URL accepts URL-safe base64 with padding. The length is a nonzero
// multiple of 4.
func Base64URL(s string) bool { return base64URLRegex().MatchString(s) }

// Base64RawURL accepts URL-safe base64 without padding. The text has at least
// 2 characters, and a length of 4n+1 fails.
func Base64RawURL(s string) bool { return base64RawURLRegex().MatchString(s) }

// Base32 accepts uppercase base32 with padding. The length is a nonzero
// multiple of 8.
func Base32(s string) bool { return base32Regex().MatchString(s) }

// HTML accepts text that contains a tag: a <, an optional /, ASCII letters,
// and a later > on the same line.
func HTML(s string) bool { return hTMLRegex().MatchString(s) }

// HTMLEncoded accepts text that contains &lt, &gt, &quot, or &amp, or a
// numeric reference &#XX or &#xXX with two hexadecimal digits. Other text and
// the semicolon are not checked.
func HTMLEncoded(s string) bool { return hTMLEncodedRegex().MatchString(s) }

// URLEncoded accepts text where each % starts an escape with two hexadecimal
// digits. Other characters are not checked, and empty text passes.
func URLEncoded(s string) bool { return uRLEncodedRegex().MatchString(s) }

// DataURI accepts text that starts with "data:" and has a comma. The text
// after the first comma is padded standard base64.
func DataURI(s string) bool {
	head, data, ok := strings.Cut(s, ",")
	return ok && dataURIRegex().MatchString(head) && Base64(data)
}

// Multibyte accepts empty text, or text with at least one byte above 127.
func Multibyte(s string) bool { return s == "" || multibyteRegex().MatchString(s) }

// JWT accepts three parts separated by dots, with URL-safe base64 characters
// and no padding. The first two parts are nonempty. It does not decode the
// parts or check the signature.
func JWT(s string) bool { return jWTRegex().MatchString(s) }

// LowerHex accepts exactly n lowercase hexadecimal digits. The digest tags,
// such as md5 and sha256, and the mongodb tag use it with a fixed length. It
// accepts the text that go-playground's pattern ^[0-9a-f]{n}$ accepts.
func LowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := range len(s) {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// Hex reports whether s is a nonempty sequence of ASCII hexadecimal digits.
// Either letter case and odd lengths are allowed.
func Hex(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if c := s[i]; !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// Hexadecimal accepts hexadecimal digits after an optional 0x or 0X prefix.
func Hexadecimal(s string) bool { return hexadecimalRegex().MatchString(s) }
