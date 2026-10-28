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
