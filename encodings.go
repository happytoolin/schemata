package velo

import (
	"encoding/binary"
	"strings"
)

// The checks in this file match go-playground/validator v10.30.5. They use
// no regular expressions.

// Base64 accepts standard base64 with padding. The length is a nonzero
// multiple of 4.
func Base64(s string) bool { return paddedBase64(s, '+', '/') }

// Base64URL accepts URL-safe base64 with padding. The length is a nonzero
// multiple of 4.
func Base64URL(s string) bool { return paddedBase64(s, '-', '_') }

// Base64RawURL accepts URL-safe base64 without padding. The text has at least
// 2 characters, and a length of 4n+1 fails.
func Base64RawURL(s string) bool {
	return len(s) >= 2 && len(s)%4 != 1 && base64Text(s, '-', '_')
}

func paddedBase64(s string, c62, c63 byte) bool {
	if s == "" || len(s)%4 != 0 {
		return false
	}
	data := strings.TrimSuffix(strings.TrimSuffix(s, "="), "=")
	return base64Text(data, c62, c63)
}

func base64Text(s string, c62, c63 byte) bool {
	for i := range len(s) {
		c := s[i]
		if !letter(c) && (c < '0' || c > '9') && c != c62 && c != c63 {
			return false
		}
	}
	return true
}

// Base32 accepts uppercase base32 with padding. The length is a nonzero
// multiple of 8, and the last block has 2, 4, 5, 7, or 8 data characters.
func Base32(s string) bool {
	if s == "" || len(s)%8 != 0 {
		return false
	}
	data := strings.TrimRight(s, "=")
	switch len(s) - len(data) {
	case 0, 1, 3, 4, 6:
	default:
		return false
	}
	for i := range len(data) {
		if c := data[i]; (c < 'A' || c > 'Z') && (c < '2' || c > '7') {
			return false
		}
	}
	return true
}

// HTML accepts text that contains a tag: a <, an optional /, an ASCII
// letter, and a later > before the next line feed.
func HTML(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		j := i + 1
		if j < len(s) && s[j] == '/' {
			j++
		}
		if j == len(s) || !letter(s[j]) {
			continue
		}
		end := strings.IndexAny(s[j+1:], ">\n")
		if end < 0 {
			return false
		}
		if s[j+1+end] == '>' {
			return true
		}
		// A < before this line feed also reaches the line feed first.
		i = j + 1 + end
	}
	return false
}

// HTMLEncoded accepts text that contains &lt, &gt, &quot, or &amp, or a
// numeric reference &#XX or &#xXX with two hexadecimal digits. Other text and
// the semicolon are not checked.
func HTMLEncoded(s string) bool {
	if strings.Contains(s, "&lt") || strings.Contains(s, "&gt") || strings.Contains(s, "&quot") || strings.Contains(s, "&amp") {
		return true
	}
	for {
		i := strings.Index(s, "&#")
		if i < 0 {
			return false
		}
		s = s[i+2:]
		if len(s) >= 2 && hexDigit(s[0]) && hexDigit(s[1]) || len(s) >= 3 && s[0] == 'x' && hexDigit(s[1]) && hexDigit(s[2]) {
			return true
		}
	}
}

// URLEncoded accepts text where each % starts an escape with two hexadecimal
// digits. Other characters are not checked, and empty text passes.
func URLEncoded(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '%' {
			if i+2 >= len(s) || !hexDigit(s[i+1]) || !hexDigit(s[i+2]) {
				return false
			}
			i += 2
		}
	}
	return true
}

func hexDigit(c byte) bool { return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'f' }

// DataURI accepts text that starts with "data:" and has a comma. The text
// after the first comma is padded standard base64. The media type is not
// checked.
func DataURI(s string) bool {
	head, data, ok := strings.Cut(s, ",")
	return ok && strings.HasPrefix(head, "data:") && Base64(data)
}

// Multibyte accepts empty text, or text with at least one byte above 127.
func Multibyte(s string) bool { return s == "" || !ASCII(s) }

// JWT accepts three parts separated by dots, with URL-safe base64 characters
// and no padding. The first two parts are nonempty. It does not decode the
// parts or check the signature.
func JWT(s string) bool {
	header, rest, ok := strings.Cut(s, ".")
	payload, signature, ok2 := strings.Cut(rest, ".")
	return ok && ok2 && header != "" && payload != "" &&
		base64Text(header, '-', '_') && base64Text(payload, '-', '_') && base64Text(signature, '-', '_')
}

// LowerHex accepts exactly n lowercase hexadecimal digits. The digest tags,
// such as md5 and sha256, and the mongodb tag use it with a fixed length.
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
	p := []byte(s)
	for len(p) >= 8 {
		x := binary.LittleEndian.Uint64(p)
		if x&highBits != 0 || byteRange(x, '0', '9')|byteRange(x|0x2020202020202020, 'a', 'f') != highBits {
			return false
		}
		p = p[8:]
	}
	for _, c := range p {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// Hexadecimal accepts hexadecimal digits after an optional 0x or 0X prefix.
func Hexadecimal(s string) bool {
	if len(s) > 2 && s[0] == '0' && s[1]|0x20 == 'x' {
		s = s[2:]
	}
	return Hex(s)
}
