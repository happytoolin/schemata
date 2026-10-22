package velo

import (
	"encoding/binary"
	"math"
	"net/netip"
	"time"
	"unicode/utf8"
	"uuid"
)

const highBits uint64 = 0x8080808080808080
const byteOnes uint64 = 0x0101010101010101

func byteRange(x uint64, low, high byte) uint64 {
	x |= highBits
	return (x - uint64(low)*byteOnes) & ^(x - uint64(high+1)*byteOnes) & highBits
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

// UUIDv4 accepts only canonical, hyphenated v4 UUIDs with the RFC variant.
// Hexadecimal digits may use either letter case.
func UUIDv4(s string) bool {
	if len(s) != 36 {
		return false
	}
	u, err := uuid.Parse(s)
	return err == nil && u[6]>>4 == 4 && u[8]&0xc0 == 0x80
}

// IPv4 accepts dotted decimal IPv4, with no leading zeroes or mapped IPv6.
func IPv4(s string) bool {
	i := 0
	for part := range 4 {
		start := i
		value := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			if i-start == 3 || i > start && s[start] == '0' {
				return false
			}
			value = value*10 + int(s[i]-'0')
			i++
		}
		if i == start || value > 255 {
			return false
		}
		if part == 3 {
			return i == len(s)
		}
		if i >= len(s) || s[i] != '.' {
			return false
		}
		i++
	}
	return false
}

// IPv6 rejects scoped zones and IPv4-mapped addresses.
func IPv6(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is6() && !a.Is4In6() && a.Zone() == ""
}

// Date accepts exactly YYYY-MM-DD, with Gregorian calendar checks.
// Years 0000 through 9999 are supported, as in time.Parse(time.DateOnly, s).
func Date(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for _, i := range [...]int{0, 1, 2, 3, 5, 6, 8, 9} {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	y := int(s[0]-'0')*1000 + int(s[1]-'0')*100 + int(s[2]-'0')*10 + int(s[3]-'0')
	m := int(s[5]-'0')*10 + int(s[6]-'0')
	d := int(s[8]-'0')*10 + int(s[9]-'0')
	if m < 1 || m > 12 || d < 1 {
		return false
	}
	days := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	limit := days[m-1]
	if m == 2 && y%4 == 0 && (y%100 != 0 || y%400 == 0) {
		limit++
	}
	return d <= limit
}

// DateTime follows time.Parse(time.RFC3339, s), including its accepted alternate
// spellings. It is not an assertion of a JSON Schema format vocabulary.
func DateTime(s string) bool { _, err := time.Parse(time.RFC3339, s); return err == nil }

// Unique reports whether all elements differ, without modifying the slice.
// Small lists use pairwise comparisons; larger lists use a temporary map.
func Unique[T comparable](values []T) bool {
	if len(values) <= 32 {
		for i, x := range values {
			for _, y := range values[:i] {
				if x == y {
					return false
				}
			}
		}
		return true
	}
	seen := make(map[T]struct{}, len(values))
	for _, x := range values {
		if _, ok := seen[x]; ok {
			return false
		}
		seen[x] = struct{}{}
	}
	return true
}

// UniquePointers compares pointed-to values. Nil is distinct from a zero
// value, and duplicate nil pointers fail. go-playground panics on a nil
// element.
func UniquePointers[T comparable](values []*T) bool {
	if len(values) <= 32 {
		for i, x := range values {
			for _, y := range values[:i] {
				if x == nil || y == nil {
					if x == y {
						return false
					}
				} else if *x == *y {
					return false
				}
			}
		}
		return true
	}
	seen := make(map[T]struct{}, len(values))
	nilSeen := false
	for _, x := range values {
		if x == nil {
			if nilSeen {
				return false
			}
			nilSeen = true
			continue
		}
		if _, ok := seen[*x]; ok {
			return false
		}
		seen[*x] = struct{}{}
	}
	return true
}

// Finite rejects NaN and positive or negative infinity.
func Finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// UniqueBy reports whether the keys of n values are distinct. key returns
// false for a missing key, such as a nil pointer. Missing keys equal each
// other and differ from every present key, as go-playground compares them.
func UniqueBy[K comparable](n int, key func(int) (K, bool)) bool {
	if n <= 32 {
		for i := range n {
			x, xok := key(i)
			for j := range i {
				if y, yok := key(j); xok == yok && x == y {
					return false
				}
			}
		}
		return true
	}
	seen := make(map[K]struct{}, n)
	missing := false
	for i := range n {
		x, ok := key(i)
		if !ok {
			if missing {
				return false
			}
			missing = true
			continue
		}
		if _, ok := seen[x]; ok {
			return false
		}
		seen[x] = struct{}{}
	}
	return true
}
