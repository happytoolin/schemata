package velo

import (
	"strings"
	"unicode/utf8"
)

// The checks in this file match go-playground/validator v10.30.5. They use
// no regular expressions. Spaces are the characters that \s matches in a Go
// regular expression: space, tab, line feed, form feed, and carriage return.

// HexColor accepts # and 3, 4, 6, or 8 hexadecimal digits.
func HexColor(s string) bool {
	switch len(s) {
	case 4, 5, 7, 9:
	default:
		return false
	}
	if s[0] != '#' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !hexDigit(s[i]) {
			return false
		}
	}
	return true
}

// RGB accepts rgb() with three numbers from 0 to 255, or three percentages
// from 0% to 255%. Spaces are allowed around the values.
func RGB(s string) bool {
	rest, ok := strings.CutPrefix(s, "rgb(")
	if ok {
		rest, ok = rgbChannels(rest)
	}
	return ok && closing(rest)
}

// RGBA accepts rgba() with the RGB channels and an alpha value. The alpha
// value is 0, 1, or 0 followed by any one character and digits from 1 to 9.
// Thus "0.5" and "0x5" both pass, as in go-playground.
func RGBA(s string) bool {
	rest, ok := strings.CutPrefix(s, "rgba(")
	if ok {
		rest, ok = rgbChannels(rest)
	}
	return ok && alphaChannel(rest)
}

// HSL accepts hsl() with a hue from 0 to 360 and two percentages from 0% to
// 100%. Spaces are allowed around the values.
func HSL(s string) bool {
	rest, ok := strings.CutPrefix(s, "hsl(")
	if ok {
		rest, ok = hslChannels(rest)
	}
	return ok && closing(rest)
}

// HSLA accepts hsla() with the HSL channels and the alpha value that RGBA
// accepts.
func HSLA(s string) bool {
	rest, ok := strings.CutPrefix(s, "hsla(")
	if ok {
		rest, ok = hslChannels(rest)
	}
	return ok && alphaChannel(rest)
}

// Color accepts a value that HexColor, RGB, RGBA, HSL, HSLA, or CMYK accepts,
// as the go-playground alias iscolor does.
func Color(s string) bool { return HexColor(s) || RGB(s) || RGBA(s) || HSL(s) || HSLA(s) || CMYK(s) }

// CMYK accepts cmyk() with four percentages from 0% to 100%. Spaces are
// allowed only around the commas.
func CMYK(s string) bool {
	rest, ok := strings.CutPrefix(s, "cmyk(")
	for i := 0; ok && i < 4; i++ {
		if i > 0 {
			rest, ok = comma(rest)
		}
		if ok {
			rest, ok = percentage(rest, 100)
		}
	}
	return ok && rest == ")"
}

func rgbChannels(s string) (string, bool) {
	percent, ok := false, true
	for i := 0; ok && i < 3; i++ {
		if i > 0 {
			s, ok = comma(s)
		}
		if ok {
			s, ok = colorNumber(spaces(s), 255)
		}
		// Either every channel or no channel is a percentage.
		if found := strings.HasPrefix(s, "%"); i == 0 {
			percent = found
		} else if found != percent {
			ok = false
		}
		if percent {
			s = strings.TrimPrefix(s, "%")
		}
	}
	return s, ok
}

func hslChannels(s string) (string, bool) {
	s, ok := colorNumber(spaces(s), 360)
	for i := 0; ok && i < 2; i++ {
		if s, ok = comma(s); ok {
			s, ok = percentage(s, 100)
		}
	}
	return s, ok
}

func alphaChannel(s string) bool {
	s, ok := comma(s)
	if !ok || s == "" || s[0] != '0' && s[0] != '1' {
		return false
	}
	if closing(s[1:]) {
		return true
	}
	// The pattern 0.[1-9]* matches any character except a line feed after 0.
	_, size := utf8.DecodeRuneInString(s[1:])
	if s[0] != '0' || size == 0 || s[1] == '\n' {
		return false
	}
	return closing(strings.TrimLeft(s[1+size:], "123456789"))
}

// colorNumber reads a decimal number from 0 to limit without a leading zero.
// The number uses every digit that follows, because no pattern allows a
// digit after it.
func colorNumber(s string, limit int) (string, bool) {
	n, value := 0, 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		if n == 3 {
			return s, false
		}
		value = value*10 + int(s[n]-'0')
		n++
	}
	return s[n:], n > 0 && (n == 1 || s[0] != '0') && value <= limit
}

func percentage(s string, limit int) (string, bool) {
	s, ok := colorNumber(s, limit)
	if !ok || !strings.HasPrefix(s, "%") {
		return s, false
	}
	return s[1:], true
}

// comma reads a comma with optional spaces around it.
func comma(s string) (string, bool) {
	s = spaces(s)
	if !strings.HasPrefix(s, ",") {
		return s, false
	}
	return spaces(s[1:]), true
}

// closing reports whether s is optional spaces and a closing parenthesis.
func closing(s string) bool { return spaces(s) == ")" }

func spaces(s string) string { return strings.TrimLeft(s, " \t\n\f\r") }
