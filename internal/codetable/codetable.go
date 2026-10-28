// Package codetable finds codes in sorted code tables.
//
// A table is a string of sorted codes of one length, each followed by a
// space, such as "AD AE AF ". The country, currency, subdivision, and BCP 47
// checks keep their codes in such tables.
package codetable

import "strings"

// Contains reports whether code is in table, which holds sorted codes of
// len(code) bytes, each followed by a space.
func Contains(table, code string) bool {
	w := len(code) + 1
	i, j := 0, len(table)/w
	for i < j {
		h := int(uint(i+j) >> 1)
		if table[h*w:h*w+w-1] < code {
			i = h + 1
		} else {
			j = h
		}
	}
	return i < len(table)/w && table[i*w:i*w+w-1] == code
}

// Set holds the codes of a table as one bit for each code that can occur, so
// that a lookup reads one bit in place of a binary search. All the codes of a
// set have one length, and they are all upper-case letters or all digits.
type Set struct {
	bits  []uint64
	size  int  // The length of each code.
	first byte // 'A' for letters, '0' for digits.
	radix int  // 26 for letters, 10 for digits.
}

// NewSet returns the set of the codes in table, which holds sorted codes of
// one length, each followed by a space. NewSet panics if a code has a byte
// that is not an upper-case letter, or not a digit when the first code starts
// with a digit.
func NewSet(table string) Set {
	s := Set{size: strings.IndexByte(table, ' '), first: 'A', radix: 26}
	if table[0] <= '9' {
		s.first, s.radix = '0', 10
	}
	n := 1
	for range s.size {
		n *= s.radix
	}
	s.bits = make([]uint64, (n+63)/64)
	for i := 0; i < len(table); i += s.size + 1 {
		code := table[i : i+s.size]
		k, ok := s.index(code)
		if !ok {
			panic("codetable: " + code + " is not a code of the set")
		}
		s.bits[k/64] |= 1 << (k % 64)
	}
	return s
}

// Contains reports whether code is in s.
func (s *Set) Contains(code string) bool {
	k, ok := s.index(code)
	return ok && s.Has(k)
}

// Has reports whether s holds the code with the number k. The number of a
// code is its value in base 26, with A as 0, or in base 10. k must be less
// than the count of codes of the set's length.
func (s *Set) Has(k int) bool { return s.bits[k/64]&(1<<(k%64)) != 0 }

// index returns the number of code, and false if code has another length or
// a byte outside the alphabet of s.
func (s *Set) index(code string) (int, bool) {
	if len(code) != s.size {
		return 0, false
	}
	k := 0
	for i := range len(code) {
		d := int(code[i]) - int(s.first)
		if uint(d) >= uint(s.radix) {
			return 0, false
		}
		k = k*s.radix + d
	}
	return k, true
}
