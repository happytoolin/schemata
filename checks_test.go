package velo

import (
	"fmt"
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
		{"slug", Slug, []string{"a", "go-validator-2"}, []string{"", "-a", "a-", "a--b", "A", "a_b"}},
		{"uuid", UUIDv4, []string{"550e8400-e29b-41d4-a716-446655440000", "550E8400-E29B-41D4-B716-446655440000"}, []string{"550e8400-e29b-11d4-a716-446655440000", "550e8400-e29b-41d4-c716-446655440000", "{550e8400-e29b-41d4-a716-446655440000}"}},
		{"email", Email, []string{"a@example.com", "a@localhost", "用户@example.com"}, []string{"Name <a@example.com>", "a..b@example.com", "a@", "a b@example.com"}},
		{"url", HTTPURL, []string{"https://example.com/a?q=b#c", "http://localhost:8080", "https://[2001:db8::1]/"}, []string{"/relative", "ftp://example.com", "https://", "https://user@example.com", "https://example.com/%xx"}},
		{"ipv4", IPv4, []string{"0.0.0.0", "255.255.255.255", "192.0.2.1"}, []string{"01.2.3.4", "256.1.1.1", "::ffff:192.0.2.1"}},
		{"ipv6", IPv6, []string{"::1", "2001:db8::1"}, []string{"2001:::1", "::ffff:192.0.2.1", "fe80::1%en0"}},
		{"date", Date, []string{"2000-02-29", "0000-02-29", "9999-12-31"}, []string{"1900-02-29", "2025-02-29", "2026-1-02", "2026-04-31"}},
		{"datetime", DateTime, []string{"2026-09-23T12:34:56Z", "2026-09-23T12:34:56.123+05:30"}, []string{"2026-09-23T24:00:00Z", "invalid"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, s := range tt.valid {
				if !tt.check(s) {
					t.Errorf("rejected %q", s)
				}
			}
			for _, s := range tt.invalid {
				if tt.check(s) {
					t.Errorf("accepted %q", s)
				}
			}
		})
	}
	for _, tt := range []struct {
		s string
		n int
	}{{"", 0}, {"e\u0301", 2}, {"🙂界a", 3}, {"x\xff", -1}} {
		if got := RuneLength(tt.s); got != tt.n {
			t.Errorf("RuneLength(%q)=%d", tt.s, got)
		}
	}
	for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if Finite(n) {
			t.Fatal("accepted nonfinite")
		}
	}
	if !Finite(0) || !Finite(math.MaxFloat64) {
		t.Fatal("rejected finite")
	}
	for n := 0; n < 300; n++ {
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
	// Differential calendar and all-byte word-boundary checks.
	for y := 0; y <= 9999; y += 37 {
		for m := 0; m <= 13; m++ {
			for _, d := range []int{0, 1, 28, 29, 30, 31, 32} {
				s := fmt.Sprintf("%04d-%02d-%02d", y, m, d)
				_, err := time.Parse(time.DateOnly, s)
				if Date(s) != (err == nil) {
					t.Fatal(s)
				}
			}
		}
	}
	alnum := regexp.MustCompile(`^[A-Za-z0-9]*$`)
	hex := regexp.MustCompile(`^[a-fA-F0-9]+$`)
	for _, n := range []int{1, 7, 8, 9, 15, 16, 17, 63, 64, 65} {
		p := []byte(strings.Repeat("a", n))
		for i := range p {
			for v := range 256 {
				p[i] = byte(v)
				s := string(p)
				if ASCIIAlnum(s) != alnum.MatchString(s) || Hex(s) != hex.MatchString(s) {
					t.Fatalf("word mismatch length=%d offset=%d byte=%d", n, i, v)
				}
			}
			p[i] = 'a'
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
		_, err := time.Parse(time.DateOnly, s)
		want := len(s) == 10 && err == nil
		if Date(s) != want {
			t.Fatalf("date mismatch %q", s)
		}
	})
}
