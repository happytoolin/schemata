package velo

import (
	"net"
	"strconv"
	"strings"
)

// The checks in this file follow go-playground/validator v10.30.5.

// MAC accepts what net.ParseMAC accepts: 6, 8, or 20 bytes as two-digit hex
// pairs separated by colons or by hyphens, or as four-digit hex groups
// separated by dots.
func MAC(s string) bool { _, err := net.ParseMAC(s); return err == nil }

// LuhnChecksum accepts two or more ASCII digits with a valid Luhn check digit.
func LuhnChecksum(s string) bool { return len(s) >= 2 && luhn(strings.Split(s, "")) }

// LuhnChecksumUint reports whether the decimal digits of n have a valid Luhn
// check digit. n needs at least two digits.
func LuhnChecksumUint(n uint64) bool { return LuhnChecksum(strconv.FormatUint(n, 10)) }

// luhn reports whether digits, one decimal digit in each element, have a
// valid Luhn check digit.
func luhn(digits []string) bool {
	sum := 0
	for i, digit := range digits {
		value, err := strconv.Atoi(digit)
		if err != nil {
			return false
		}
		if len(digits)%2 == 0 && i%2 == 0 || len(digits)%2 == 1 && i%2 == 1 {
			value *= 2
			if value >= 10 {
				value = 1 + value%10
			}
		}
		sum += value
	}
	return sum%10 == 0
}

// CreditCard accepts 12 to 19 digits with a valid Luhn check digit.
// Single spaces can separate groups of three or more digits.
func CreditCard(s string) bool {
	var card strings.Builder
	for segment := range strings.SplitSeq(s, " ") {
		if len(segment) < 3 {
			return false
		}
		card.WriteString(segment)
	}
	digits := strings.Split(card.String(), "")
	return len(digits) >= 12 && len(digits) <= 19 && luhn(digits)
}

// ISBN accepts text that ISBN10 or ISBN13 accepts.
func ISBN(s string) bool { return ISBN10(s) || ISBN13(s) }

// ISBN10 accepts nine ASCII digits and a digit or X, with a valid check
// character. The first three hyphens and the first three spaces are removed
// before the check.
func ISBN10(s string) bool {
	s = strings.Replace(strings.Replace(s, "-", "", 3), " ", "", 3)
	if !iSBN10Regex().MatchString(s) {
		return false
	}
	checksum := 0
	for i := range 9 {
		checksum += (i + 1) * int(s[i]-'0')
	}
	if s[9] == 'X' {
		checksum += 10 * 10
	} else {
		checksum += 10 * int(s[9]-'0')
	}
	return checksum%11 == 0
}

// ISBN13 accepts 13 ASCII digits that start with 978 or 979, with a valid
// check digit. The first four hyphens and the first four spaces are removed
// before the check.
func ISBN13(s string) bool {
	s = strings.Replace(strings.Replace(s, "-", "", 4), " ", "", 4)
	if !iSBN13Regex().MatchString(s) {
		return false
	}
	checksum := 0
	for i := range 12 {
		checksum += [2]int{1, 3}[i%2] * int(s[i]-'0')
	}
	return int(s[12]-'0') == (10-checksum%10)%10
}

// ISSN accepts NNNN-NNNC, where N is an ASCII digit and C is a digit or X,
// with a valid check character.
func ISSN(s string) bool {
	if !iSSNRegex().MatchString(s) {
		return false
	}
	s = strings.ReplaceAll(s, "-", "")
	checksum := 0
	for i := range 7 {
		checksum += (8 - i) * int(s[i]-'0')
	}
	if s[7] == 'X' {
		checksum += 10
	} else {
		checksum += int(s[7] - '0')
	}
	return checksum%11 == 0
}

// SSN accepts a US Social Security number as NNN-NN-NNNN. Each separator is
// a hyphen or a space. The group number is not 00, and the serial number is
// not 0000. The area number is not checked.
func SSN(s string) bool { return len(s) == 11 && sSNRegex().MatchString(s) }

// EIN accepts a US Employer Identification Number as NN-NNNNNNN.
func EIN(s string) bool { return len(s) == 10 && einRegex().MatchString(s) }

// CVE accepts CVE-YYYY-NNNN, where the year is 1999 or 2000 to 2999, with the
// sequence pattern of go-playground.
func CVE(s string) bool { return cveRegex().MatchString(s) }

// Cron accepts the shapes that go-playground accepts: a macro such as
// @daily, @every with a duration such as 1h30m, or 5 to 7 fields separated
// by spaces. Field values and ranges are not checked.
func Cron(s string) bool { return cronRegex().MatchString(s) }

// URNRFC2141 accepts what go-urn v1.5.0 accepts in its default RFC 2141
// mode: "urn:" in any case, a namespace identifier, a colon, and a nonempty
// string of ASCII letters, digits, ()+,-.:=@;$_!*' and percent escapes. As in
// go-urn, a percent escape is % and any two ASCII letters or digits. go-urn
// also rejects a namespace identifier that starts with u or U when the third
// character after that u is a colon, so "urn:uab:x" and "urn:u:a:b" fail.
func URNRFC2141(s string) bool {
	nid, nss, ok := urnParts(s)
	if !ok || nid[0]|0x20 == 'u' && len(s) > 7 && s[7] == ':' || nss == "" {
		return false
	}
	for i := 0; i < len(nss); i++ {
		if c := nss[i]; c == '%' {
			if !urnEscape(nss, i) {
				return false
			}
			i += 2
		} else if !urnChar(c) {
			return false
		}
	}
	return true
}

// URNRFC8141 accepts what go-urn v1.5.0 accepts in its RFC 8141 mode. The
// namespace identifier has 2 to 32 characters, ends with a letter or digit,
// and cannot start with "urn-" in any case followed by a letter or 0. The
// namespace-specific string also allows ~ and &, and / after its first
// character. An r-component ("?+"), a q-component ("?="), and a fragment
// ("#") can follow it.
func URNRFC8141(s string) bool {
	nid, nss, ok := urnParts(s)
	if !ok || !urn8141NID(nid) || nss == "" || nss[0] == '/' || nss[0] == '?' || nss[0] == '#' {
		return false
	}
	state := int8(0)
	for i := 0; i < len(nss); i++ {
		class := 0
		switch c := nss[i]; c {
		case '%':
			if !urnEscape(nss, i) {
				return false
			}
			i += 2
		case '+':
			class = 1
		case '=':
			class = 2
		case '/':
			class = 3
		case '?':
			class = 4
		case '#':
			class = 5
		default:
			if c != '~' && c != '&' && !urnChar(c) {
				return false
			}
		}
		if state = urn8141[state][class]; state < 0 {
			return false
		}
	}
	return urn8141Final>>state&1 != 0
}

// urn8141NID reports whether the namespace identifier nid, which urnParts
// accepts, also passes RFC 8141: it has 2 or more characters, does not end
// with a hyphen, and does not start with "urn-" in any case followed by a
// letter or 0.
func urn8141NID(nid string) bool {
	if len(nid) < 2 || nid[len(nid)-1] == '-' {
		return false
	}
	return len(nid) <= 4 || !strings.EqualFold(nid[:4], "urn-") || !letter(nid[4]) && nid[4] != '0'
}

// urn8141 is go-urn's RFC 8141 state machine after the first character of
// the namespace-specific string. The columns are the character classes: any
// other allowed character or escape, +, =, /, ?, and #. A negative state
// rejects. In go-urn, a second "?+" or "?=" passes only before /. In the
// r-component, "?=" starts the q-component only before a character that can
// start it.
var urn8141 = [...][6]int8{
	{0, 0, 0, 0, 1, 2},      // 0: namespace-specific string
	{-1, 3, 4, -1, -1, -1},  // 1: ? after it
	{2, 2, 2, 2, 2, -1},     // 2: fragment
	{5, 5, 5, -1, -1, -1},   // 3: ?+
	{6, 6, 6, -1, -1, -1},   // 4: ?=
	{5, 5, 5, 5, 7, 2},      // 5: r-component
	{6, 6, 6, 6, 8, 2},      // 6: q-component
	{5, 9, 10, 5, 7, 2},     // 7: ? in the r-component
	{6, 6, 11, 6, 8, 2},     // 8: ? in the q-component
	{-1, -1, -1, 5, -1, -1}, // 9: ?+ in the r-component
	{6, 6, 6, 5, 7, 2},      // 10: ?= in the r-component
	{-1, -1, -1, 6, -1, -1}, // 11: ?= in the q-component
}

// urn8141Final has a bit for each state of urn8141 that accepts.
const urn8141Final = 1<<0 | 1<<2 | 1<<5 | 1<<6 | 1<<7 | 1<<8 | 1<<10

// urnParts splits s after an "urn:" prefix in any case. The namespace
// identifier has 1 to 32 ASCII letters, digits, and hyphens and starts with a
// letter or digit.
func urnParts(s string) (nid, nss string, ok bool) {
	if len(s) < 4 || s[0]|0x20 != 'u' || s[1]|0x20 != 'r' || s[2]|0x20 != 'n' || s[3] != ':' {
		return "", "", false
	}
	nid, nss, ok = strings.Cut(s[4:], ":")
	if !ok || nid == "" || len(nid) > 32 || nid[0] == '-' {
		return "", "", false
	}
	for i := range len(nid) {
		if c := nid[i]; c != '-' && !letter(c) && (c < '0' || c > '9') {
			return "", "", false
		}
	}
	return nid, nss, true
}

// urnChar reports whether c is an ASCII letter, digit, or one of ()+,-.:=@;$_!*'.
func urnChar(c byte) bool {
	return urnAlnum(c) || strings.IndexByte("()+,-.:=@;$_!*'", c) >= 0
}

// urnEscape reports whether the % at s[i] is followed by two ASCII letters or digits.
func urnEscape(s string, i int) bool {
	return i+2 < len(s) && urnAlnum(s[i+1]) && urnAlnum(s[i+2])
}

func urnAlnum(c byte) bool { return letter(c) || c >= '0' && c <= '9' }

func letter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }
