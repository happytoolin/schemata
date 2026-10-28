package codetable

import (
	"iter"
	"strings"
	"testing"
)

func TestContains(t *testing.T) {
	const table = "AD AE AF ZW "
	for code, want := range map[string]bool{
		"AD": true, "AE": true, "AF": true, "ZW": true,
		"AA": false, "AG": false, "ZZ": false, "ad": false,
	} {
		if got := Contains(table, code); got != want {
			t.Errorf("Contains(%q) = %t", code, got)
		}
	}
	if Contains("", "AD") {
		t.Error("an empty table contains AD")
	}
}

func TestSet(t *testing.T) {
	// The alphabet adds the bytes next to each range and other bytes.
	alphabet := []byte{0, ' ', '/', '0', '1', '5', '9', ':', '@', 'A', 'B', 'M', 'Y', 'Z', '[', '`', 'a', 'z', 0x80, 0xff}
	for _, table := range []string{"AD AE AF ZW ", "AAA ABW NOR ZWE ZZZ ", "000 004 248 999 ", "A Z ", "0 "} {
		s := NewSet(table)
		size := strings.IndexByte(table, ' ')
		for n := range size + 2 {
			for code := range codes(alphabet, n) {
				// Contains needs a code of the table's length.
				if got, want := s.Contains(code), n == size && Contains(table, code); got != want {
					t.Errorf("%q: Contains(%q) = %t; want %t", table, code, got, want)
				}
			}
		}
	}
	digits := NewSet("000 004 248 999 ")
	for k := range 1000 {
		if got, want := digits.Has(k), k == 0 || k == 4 || k == 248 || k == 999; got != want {
			t.Errorf("Has(%d) = %t", k, got)
		}
	}
	for _, table := range []string{"AD ad ", "AD 0D ", "00 0A "} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("NewSet(%q) did not panic", table)
				}
			}()
			NewSet(table)
		}()
	}
}

// codes yields each code of n bytes from alphabet.
func codes(alphabet []byte, n int) iter.Seq[string] {
	return func(yield func(string) bool) {
		code := make([]byte, n)
		var walk func(int) bool
		walk = func(i int) bool {
			if i == n {
				return yield(string(code))
			}
			for _, c := range alphabet {
				code[i] = c
				if !walk(i + 1) {
					return false
				}
			}
			return true
		}
		walk(0)
	}
}
