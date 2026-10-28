package velo

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// The checks in this file follow go-playground/validator v10.30.5, except
// ASCIIAlnum, Slug, and RuneLength, which have no go-playground form.

// Alpha accepts one or more ASCII letters.
func Alpha(s string) bool { return alphaRegex().MatchString(s) }

// Alphanum accepts one or more ASCII letters or digits.
// Unlike ASCIIAlnum, it rejects empty input.
func Alphanum(s string) bool { return alphaNumericRegex().MatchString(s) }

// AlphaUnicode accepts one or more Unicode letters (category L).
func AlphaUnicode(s string) bool { return alphaUnicodeRegex().MatchString(s) }

// AlphanumUnicode accepts one or more Unicode letters or numbers (L or N).
func AlphanumUnicode(s string) bool { return alphaUnicodeNumericRegex().MatchString(s) }

// ASCII accepts bytes 0 through 127, including controls and empty input.
func ASCII(s string) bool { return aSCIIRegex().MatchString(s) }

// PrintASCII accepts bytes 32 through 126, including space and empty input.
func PrintASCII(s string) bool { return printableASCIIRegex().MatchString(s) }

// Number accepts one or more ASCII decimal digits, without a sign or dot.
func Number(s string) bool { return numberRegex().MatchString(s) }

// Numeric accepts an optional sign, decimal digits, and an optional dot followed
// by more digits. It checks syntax without converting or limiting numeric
// magnitude.
func Numeric(s string) bool { return numericRegex().MatchString(s) }

// Boolean accepts strconv.ParseBool spellings: 1, 0, t, f, T, F,
// true, false, TRUE, FALSE, True and False. Empty input fails.
func Boolean(s string) bool { _, err := strconv.ParseBool(s); return err == nil }

// Lowercase requires nonempty input unchanged by strings.ToLower.
func Lowercase(s string) bool { return s != "" && s == strings.ToLower(s) }

// Uppercase requires nonempty input unchanged by strings.ToUpper.
func Uppercase(s string) bool { return s != "" && s == strings.ToUpper(s) }

// AlphaSpace accepts one or more ASCII letters or spaces.
func AlphaSpace(s string) bool { return alphaSpaceRegex().MatchString(s) }

// AlphanumSpace accepts one or more ASCII letters, digits, or spaces.
func AlphanumSpace(s string) bool { return alphanNumericSpaceRegex().MatchString(s) }

// ASCIIAlnum reports whether s contains only ASCII letters and digits.
// Empty input passes; use required or min for a nonempty value.
func ASCIIAlnum(s string) bool {
	for i := range len(s) {
		if c := s[i]; !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

// Slug accepts lowercase ASCII letters and digits separated by single hyphens.
// Empty input and leading, trailing, or repeated hyphens are rejected.
func Slug(s string) bool {
	if s == "" || s[0] == '-' || s[len(s)-1] == '-' {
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
	if !utf8.ValidString(s) {
		return -1
	}
	return utf8.RuneCountInString(s)
}
