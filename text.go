package velo

import (
	"encoding/binary"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const highBits uint64 = 0x8080808080808080
const byteOnes uint64 = 0x0101010101010101

// byteRange sets the high bit of each ASCII byte of x that is in [low, high].
func byteRange(x uint64, low, high byte) uint64 {
	x |= highBits
	return (x - uint64(low)*byteOnes) & ^(x - uint64(high+1)*byteOnes) & highBits
}

// Alpha accepts one or more ASCII letters.
func Alpha(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		c := s[i] | 0x20
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

// Alphanum accepts one or more ASCII letters or digits.
// Unlike ASCIIAlnum, it rejects empty input.
func Alphanum(s string) bool { return s != "" && ASCIIAlnum(s) }

// AlphaUnicode accepts one or more Unicode letters (category L).
// Combining marks and invalid UTF-8 are rejected; no normalization is performed.
func AlphaUnicode(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// AlphanumUnicode accepts one or more Unicode letters or numbers (L or N).
// Numbers include non-decimal numerals. Combining marks and invalid UTF-8 fail.
func AlphanumUnicode(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			return false
		}
	}
	return true
}

// ASCII accepts bytes 0 through 127, including controls and empty input.
func ASCII(s string) bool {
	for i := range len(s) {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

// PrintASCII accepts bytes 32 through 126, including space and empty input.
func PrintASCII(s string) bool {
	for i := range len(s) {
		if s[i] < 32 || s[i] > 126 {
			return false
		}
	}
	return true
}

// Number accepts one or more ASCII decimal digits, without a sign or dot.
func Number(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Numeric accepts an optional sign, decimal digits, and an optional dot followed
// by more digits. Exponents, whitespace, NaN, infinities, .5 and 1. are rejected.
// It checks syntax without converting or limiting numeric magnitude.
func Numeric(s string) bool {
	i := 0
	if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
		i++
	}
	wholeStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == wholeStart {
		return false
	}
	if i == len(s) {
		return true
	}
	if s[i] != '.' {
		return false
	}
	i++
	fractionStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i == len(s) && i > fractionStart
}

// Boolean accepts strconv.ParseBool spellings: 1, 0, t, f, T, F,
// true, false, TRUE, FALSE, True and False. Empty input fails.
func Boolean(s string) bool { _, err := strconv.ParseBool(s); return err == nil }

// Lowercase requires nonempty input unchanged by strings.ToLower.
// Digits, punctuation and uncased characters are allowed.
func Lowercase(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			return false
		}
		if c >= utf8.RuneSelf {
			return s == strings.ToLower(s)
		}
	}
	return true
}

// Uppercase requires nonempty input unchanged by strings.ToUpper.
// Digits, punctuation and uncased characters are allowed.
func Uppercase(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			return false
		}
		if c >= utf8.RuneSelf {
			return s == strings.ToUpper(s)
		}
	}
	return true
}

// AlphaSpace accepts one or more ASCII letters or spaces.
func AlphaSpace(s string) bool {
	for i := range len(s) {
		if !letter(s[i]) && s[i] != ' ' {
			return false
		}
	}
	return s != ""
}

// AlphanumSpace accepts one or more ASCII letters, digits, or spaces.
func AlphanumSpace(s string) bool {
	for i := range len(s) {
		if c := s[i]; !letter(c) && (c < '0' || c > '9') && c != ' ' {
			return false
		}
	}
	return s != ""
}

// ASCIIAlnum reports whether s contains only ASCII letters and digits.
// Empty input passes; use required or min for a nonempty value.
func ASCIIAlnum(s string) bool {
	p := []byte(s)
	for len(p) >= 8 {
		x := binary.LittleEndian.Uint64(p)
		if x&highBits != 0 || byteRange(x, '0', '9')|byteRange(x|0x2020202020202020, 'a', 'z') != highBits {
			return false
		}
		p = p[8:]
	}
	for _, c := range p {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

// Slug accepts lowercase ASCII letters and digits separated by single hyphens.
// Empty input and leading, trailing, or repeated hyphens are rejected.
func Slug(s string) bool {
	if len(s) == 0 || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	dash := false
	for i := range len(s) {
		c := s[i]
		if c == '-' {
			if dash {
				return false
			}
			dash = true
			continue
		}
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return false
		}
		dash = false
	}
	return true
}

// RuneLength counts Unicode code points. It returns -1 for invalid UTF-8.
// Code points are not grapheme clusters. No normalization is performed.
func RuneLength(s string) int {
	if len(s) <= 64 {
		count := 0
		for i := 0; i < len(s); {
			if s[i] < utf8.RuneSelf {
				i++
				count++
				continue
			}
			_, size := utf8.DecodeRuneInString(s[i:])
			if size == 1 {
				return -1
			}
			i += size
			count++
		}
		return count
	}
	if !utf8.ValidString(s) {
		return -1
	}
	return utf8.RuneCountInString(s)
}
