package velo

import (
	"strings"
	"unicode/utf8"
)

// The checks in this file match go-playground/validator v10.30.5. They use
// no regular expressions.

// MAC accepts what net.ParseMAC accepts: 6, 8, or 20 bytes as two-digit hex
// pairs separated by colons or by hyphens, as four-digit hex groups separated
// by dots, or as hex digits with no separator.
func MAC(s string) bool {
	group, step := 0, 0
	switch {
	case len(s) < 12:
		return false
	case s[2] == ':' || s[2] == '-':
		group, step = 2, 3
	case s[4] == '.':
		group, step = 4, 5
	case len(s) != 12 && len(s) != 16 && len(s) != 40:
		return false
	default:
		// The text is one group with no separator.
		group, step = len(s), len(s)+1
	}
	if (len(s)+1)%step != 0 {
		return false
	}
	switch (len(s) + 1) / step * group / 2 {
	case 6, 8, 20:
	default:
		return false
	}
	for i := 0; i < len(s); i += step {
		for j := range group {
			if !hexDigit(s[i+j]) {
				return false
			}
		}
		if i+group < len(s) && s[i+group] != s[group] {
			return false
		}
	}
	return true
}

// LuhnChecksum accepts two or more ASCII digits with a valid Luhn check digit.
func LuhnChecksum(s string) bool { return len(s) >= 2 && digits(s) && luhn(s) }

// LuhnChecksumUint reports whether the decimal digits of n have a valid Luhn
// check digit. n needs at least two digits.
func LuhnChecksumUint(n uint64) bool {
	if n < 10 {
		return false
	}
	sum, double := 0, false
	for ; n > 0; n /= 10 {
		sum += luhnDigit(int(n%10), double)
		double = !double
	}
	return sum%10 == 0
}

// luhn checks the Luhn sum of ASCII digits and ignores spaces.
func luhn(s string) bool {
	sum, double := 0, false
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] != ' ' {
			sum += luhnDigit(int(s[i]-'0'), double)
			double = !double
		}
	}
	return sum%10 == 0
}

func luhnDigit(d int, double bool) int {
	if double {
		if d *= 2; d > 9 {
			d -= 9
		}
	}
	return d
}

// CreditCard accepts 12 to 19 ASCII digits with a valid Luhn check digit.
// Single spaces can separate groups of three or more digits.
func CreditCard(s string) bool {
	n := 0
	for group := range strings.SplitSeq(s, " ") {
		if len(group) < 3 || !digits(group) {
			return false
		}
		n += len(group)
	}
	return n >= 12 && n <= 19 && luhn(s)
}

// ISBN accepts text that ISBN10 or ISBN13 accepts.
func ISBN(s string) bool { return ISBN10(s) || ISBN13(s) }

// ISBN10 accepts nine ASCII digits and a digit or X, with a valid check
// character. As in go-playground, the first three hyphens and the first three
// spaces are removed before the check.
func ISBN10(s string) bool {
	var b [10]byte
	if !isbnText(s, 3, b[:]) || !digits(string(b[:9])) || b[9] != 'X' && !digits(string(b[9:])) {
		return false
	}
	sum := 0
	for i, c := range b {
		d := int(c - '0')
		if c == 'X' {
			d = 10
		}
		sum += (i + 1) * d
	}
	return sum%11 == 0
}

// ISBN13 accepts 13 ASCII digits that start with 978 or 979, with a valid
// check digit. As in go-playground, the first four hyphens and the first four
// spaces are removed before the check.
func ISBN13(s string) bool {
	var b [13]byte
	if !isbnText(s, 4, b[:]) || !digits(string(b[:])) || string(b[:2]) != "97" || b[2] != '8' && b[2] != '9' {
		return false
	}
	sum := 0
	for i, c := range b[:12] {
		sum += int(c-'0') * (1 + i%2*2)
	}
	return int(b[12]-'0') == (10-sum%10)%10
}

// isbnText copies s into out without its first removals hyphens and first
// removals spaces. It fails unless the rest fills out exactly.
func isbnText(s string, removals int, out []byte) bool {
	hyphens, spaces, n := 0, 0, 0
	for i := range len(s) {
		switch c := s[i]; {
		case c == '-' && hyphens < removals:
			hyphens++
		case c == ' ' && spaces < removals:
			spaces++
		case n == len(out):
			return false
		default:
			out[n] = c
			n++
		}
	}
	return n == len(out)
}

// ISSN accepts NNNN-NNNC, where N is an ASCII digit and C is a digit or X,
// with a valid check character.
func ISSN(s string) bool {
	if len(s) != 9 || s[4] != '-' || !digits(s[:4]) || !digits(s[5:8]) || s[8] != 'X' && !digits(s[8:]) {
		return false
	}
	sum, weight := 0, 8
	for i := range len(s) {
		if i == 4 {
			continue
		}
		d := int(s[i] - '0')
		if s[i] == 'X' {
			d = 10
		}
		sum += weight * d
		weight--
	}
	return sum%11 == 0
}

// SSN accepts a US Social Security number as NNN-NN-NNNN. Each separator is
// a hyphen or a space. The group number is not 00, and the serial number is
// not 0000. The area number is not checked.
func SSN(s string) bool {
	return len(s) == 11 && digits(s[:3]) && (s[3] == '-' || s[3] == ' ') && digits(s[4:6]) &&
		(s[6] == '-' || s[6] == ' ') && digits(s[7:]) && s[4:6] != "00" && s[7:] != "0000"
}

// EIN accepts a US Employer Identification Number as NN-NNNNNNN.
func EIN(s string) bool { return len(s) == 10 && s[2] == '-' && digits(s[:2]) && digits(s[3:]) }

// CVE accepts CVE-YYYY-NNNN, where the year is 1999 or 2000 to 2999. The
// sequence is four or more ASCII digits that start with 1 to 9, or a 0 and
// three more characters. As go-playground's pattern allows, those three are
// two digits and one character that is not 0, in any order.
func CVE(s string) bool {
	rest, ok := strings.CutPrefix(s, "CVE-")
	if !ok || len(rest) < 6 || rest[4] != '-' || rest[:4] != "1999" && (rest[0] != '2' || !digits(rest[1:4])) {
		return false
	}
	id := rest[5:]
	if id[0] != '0' {
		return len(id) >= 4 && digits(id)
	}
	var r [3]rune
	id = id[1:]
	for i := range r {
		var size int
		if r[i], size = utf8.DecodeRuneInString(id); size == 0 {
			return false
		}
		id = id[size:]
	}
	digit := func(r rune) bool { return r >= '0' && r <= '9' }
	return id == "" && (r[0] != '0' && digit(r[1]) && digit(r[2]) ||
		digit(r[0]) && r[1] != '0' && digit(r[2]) || digit(r[0]) && digit(r[1]) && r[2] != '0')
}

// Cron accepts the shapes that go-playground accepts: a macro such as
// @daily, @every with a duration such as 1h30m, or 5 to 7 fields separated
// by spaces. A field is one of * ? 0-9, or two or more characters from
// letters, digits, and * ? / , # -, where the first is a letter, digit, *, or ?.
// Field values and ranges are not checked.
func Cron(s string) bool {
	switch s {
	case "@annually", "@yearly", "@monthly", "@weekly", "@daily", "@hourly", "@reboot":
		return true
	}
	if every, ok := strings.CutPrefix(s, "@every "); ok {
		return cronDuration(every)
	}
	if strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		return false
	}
	n := 0
	for field := range strings.SplitSeq(s, " ") {
		if field == "" {
			continue // Fields can be separated by more than one space.
		}
		if !cronField(field) {
			return false
		}
		n++
	}
	return n >= 5 && n <= 7
}

func cronField(s string) bool {
	if len(s) == 1 {
		return s[0] == '*' || s[0] == '?' || s[0] >= '0' && s[0] <= '9'
	}
	for i := range len(s) {
		c := s[i]
		if !letter(c) && (c < '0' || c > '9') && c != '*' && c != '?' && (i == 0 || !strings.ContainsRune("/,#-", rune(c))) {
			return false
		}
	}
	return true
}

// cronDuration accepts one or more numbers, each followed by ns, us, µs, ms,
// s, m, or h.
func cronDuration(s string) bool {
	for {
		n := 0
		for n < len(s) && s[n] >= '0' && s[n] <= '9' {
			n++
		}
		if n == 0 {
			return false
		}
		unit := s[n:]
		switch {
		case strings.HasPrefix(unit, "ns"), strings.HasPrefix(unit, "us"), strings.HasPrefix(unit, "ms"):
			s = unit[2:]
		case strings.HasPrefix(unit, "\u00b5s"):
			s = unit[len("\u00b5s"):]
		case strings.HasPrefix(unit, "s"), strings.HasPrefix(unit, "m"), strings.HasPrefix(unit, "h"):
			s = unit[1:]
		default:
			return false
		}
		if s == "" {
			return true
		}
	}
}
