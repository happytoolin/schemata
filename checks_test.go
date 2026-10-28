package velo

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestChecks(t *testing.T) {
	for _, tt := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"ascii", ASCIIAlnum, []string{"", "User09", strings.Repeat("Ab09", 40)}, []string{"a_b", "é", "A\xff"}},
		{"hex", Hex, []string{"a", "ABCdef0123", strings.Repeat("ab09", 40)}, []string{"", "g0", "é", "a\xff"}},
		{"hexadecimal", Hexadecimal, []string{"0", "ff0044", "0xff0044", "0XFF", "0x0"}, []string{"", "0x", "0X", "0xg", "xff", "0x0x"}},
		{"iscolor", Color, []string{"#fff", "rgb(0,0,0)", "rgba(0,0,0,0.5)", "hsl(0,0%,0%)", "hsla(0,0%,0%,1)", "cmyk(0%,0%,0%,0%)"}, []string{"", "fff", "rgb(256,0,0)", "cmyk(0%,0%,0%)"}},
		{"datetime=layout", func(s string) bool { return DateTimeLayout(s, "2006-01-02 15:04") }, []string{"2026-10-24 09:30"}, []string{"", "2026-10-24T09:30", "2026-10-24 25:00"}},
		{"slug", Slug, []string{"a", "go-validator-2", "z-9"}, []string{"", "-a", "a-", "a--b", "A", "a_b"}},
		{"uuid4", UUID4, []string{"550e8400-e29b-41d4-a716-446655440000", "550e8400-e29b-41d4-b716-446655440000"}, []string{"550E8400-E29B-41D4-A716-446655440000", "550e8400-e29b-11d4-a716-446655440000", "550e8400-e29b-41d4-c716-446655440000"}},
		{"uuid4_rfc4122", UUID4RFC4122, []string{"550e8400-e29b-41d4-a716-446655440000", "550E8400-E29B-41D4-B716-446655440000"}, []string{"550e8400-e29b-11d4-a716-446655440000", "550e8400-e29b-41d4-c716-446655440000", "{550e8400-e29b-41d4-a716-446655440000}"}},
		{"email", Email, []string{"a@example.com", "用户@example.com"}, []string{"a@localhost", "Name <a@example.com>", "a..b@example.com", "a@", "a b@example.com"}},
		{"url", HTTPURL, []string{"https://example.com/a?q=b#c", "http://localhost:8080", "https://[2001:db8::1]/", "https://user@example.com"}, []string{"/relative", "ftp://example.com", "https://", "https://example.com/%xx"}},
		{"ipv4", IPv4, []string{"0.0.0.0", "255.255.255.255", "192.0.2.1", "::ffff:192.0.2.1"}, []string{"01.2.3.4", "256.1.1.1", "1.18446744073709551617.1.1"}},
		{"ipv6", IPv6, []string{"::1", "2001:db8::1"}, []string{"2001:::1", "::ffff:192.0.2.1", "fe80::1%en0"}},
		{"date", Date, []string{"2000-02-29", "0000-02-29", "9999-12-31"}, []string{"1900-02-29", "2025-02-29", "2026-1-02", "2026-04-31"}},
		{"datetime=RFC3339", func(s string) bool { return DateTimeLayout(s, time.RFC3339) }, []string{"2026-09-23T12:34:56Z", "2026-09-23T12:34:56.123+05:30"}, []string{"2026-09-23T24:00:00Z", "invalid"}},
	} {
		t.Run(tt.name, func(t *testing.T) { checkStrings(t, tt.check, tt.valid, tt.invalid) })
	}
}

// checkStrings checks that check accepts each valid string and rejects each
// invalid string.
func checkStrings(t *testing.T, check func(string) bool, valid, invalid []string) {
	t.Helper()
	for _, s := range valid {
		if !check(s) {
			t.Errorf("rejected %q", s)
		}
	}
	for _, s := range invalid {
		if check(s) {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestRuneLength(t *testing.T) {
	for _, tt := range []struct {
		s string
		n int
	}{{"", 0}, {"e\u0301", 2}, {"🙂界a", 3}, {"x\xff", -1}} {
		if got := RuneLength(tt.s); got != tt.n {
			t.Errorf("RuneLength(%q)=%d", tt.s, got)
		}
	}
}

func TestFinite(t *testing.T) {
	for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if Finite(n) {
			t.Fatal("accepted nonfinite")
		}
	}
	if !Finite(0) || !Finite(math.MaxFloat64) {
		t.Fatal("rejected finite")
	}
}

func TestUnique(t *testing.T) {
	for n := range 300 {
		p := make([]int, n)
		for i := range p {
			p[i] = i
		}
		before := slices.Clone(p)
		if !Unique(p) || !slices.Equal(p, before) {
			t.Fatal("unique input changed or rejected")
		}
		if n > 1 {
			p[n-1] = p[0]
			if Unique(p) {
				t.Fatal("duplicate accepted")
			}
		}
	}
}

func TestUniquePointers(t *testing.T) {
	zero, one, nan := 0.0, 1.0, math.NaN()
	for _, tc := range []struct {
		values []*float64
		unique bool
	}{
		{nil, true}, {[]*float64{nil, &zero}, true}, {[]*float64{&nan, &nan}, true},
		{[]*float64{nil, nil}, false}, {[]*float64{&zero, &one, new(0.0)}, false},
	} {
		long := slices.Clone(tc.values)
		for i := range 40 {
			long = append(long, new(float64(i+2)))
		}
		if UniquePointers(tc.values) != tc.unique || UniquePointers(long) != tc.unique {
			t.Fatalf("UniquePointers(%v)", tc.values)
		}
	}
}

func FuzzPredicates(f *testing.F) {
	alnum := regexp.MustCompile(`^[A-Za-z0-9]*$`)
	hex := regexp.MustCompile(`^[a-fA-F0-9]+$`)
	slug := regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	for _, s := range []string{"", "User0001", "2024-02-29", "1900-02-29", "go-validator-1", "🙂", "abc\xff", strings.Repeat("f", 65)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if ASCIIAlnum(s) != alnum.MatchString(s) || Hex(s) != hex.MatchString(s) || Slug(s) != slug.MatchString(s) {
			t.Fatalf("character mismatch %q", s)
		}
	})
}
