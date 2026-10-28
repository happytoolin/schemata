package velo

import (
	"fmt"
	"iter"
	"math"
	"net/mail"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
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
		{"email", Email, []string{"a@example.com", "a@localhost", "用户@example.com"}, []string{"Name <a@example.com>", "a..b@example.com", "a@", "a b@example.com"}},
		{"url", HTTPURL, []string{"https://example.com/a?q=b#c", "http://localhost:8080", "https://[2001:db8::1]/"}, []string{"/relative", "ftp://example.com", "https://", "https://user@example.com", "https://example.com/%xx"}},
		{"ipv4", IPv4, []string{"0.0.0.0", "255.255.255.255", "192.0.2.1"}, []string{"01.2.3.4", "256.1.1.1", "::ffff:192.0.2.1", "1.18446744073709551617.1.1"}},
		{"ipv6", IPv6, []string{"::1", "2001:db8::1"}, []string{"2001:::1", "::ffff:192.0.2.1", "fe80::1%en0"}},
		{"date", Date, []string{"2000-02-29", "0000-02-29", "9999-12-31"}, []string{"1900-02-29", "2025-02-29", "2026-1-02", "2026-04-31"}},
		{"datetime", DateTime, []string{"2026-09-23T12:34:56Z", "2026-09-23T12:34:56.123+05:30"}, []string{"2026-09-23T24:00:00Z", "invalid"}},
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

// TestDateParity compares Date with time.Parse over a calendar sample and
// over each byte at each position of a date.
func TestDateParity(t *testing.T) {
	for y := 0; y <= 9999; y += 37 {
		for m := range 14 {
			for _, d := range []int{0, 1, 28, 29, 30, 31, 32} {
				s := fmt.Sprintf("%04d-%02d-%02d", y, m, d)
				_, err := time.Parse(time.DateOnly, s)
				if Date(s) != (err == nil) {
					t.Fatal(s)
				}
			}
		}
	}
	for i := range 10 {
		p := []byte("2024-02-29")
		for v := range 256 {
			p[i] = byte(v)
			_, err := time.Parse(time.DateOnly, string(p))
			if Date(string(p)) != (err == nil) {
				t.Fatalf("Date(%q)", p)
			}
		}
	}
}

// TestWordParity compares ASCIIAlnum and Hex with regular expressions for
// each byte at each position, in strings with lengths near multiples of 8.
func TestWordParity(t *testing.T) {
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

func TestEmailParity(t *testing.T) {
	parts := []string{""}
	for length := range 4 {
		if length == 0 {
			continue
		}
		for n := range 1 << (2 * length) {
			v := n
			var part [4]byte
			for i := range length {
				part[i] = "aA0."[v&3]
				v >>= 2
			}
			parts = append(parts, string(part[:length]))
		}
	}
	for _, local := range parts {
		for _, domain := range parts {
			s := local + "@" + domain
			checkEmailParity(t, s)
		}
	}
	for _, s := range []string{"first.last@example.com", "user+tag@example.com", "a@localhost", "用户@example.com", "Name <a@example.com>", "a..b@example.com", "a@example-.com", "a@a_b", "a@a@b", "a\xff@example.com"} {
		checkEmailParity(t, s)
	}
}

func FuzzEmailParity(f *testing.F) {
	for _, s := range []string{"user@example.com", "first.last@example.com", "user+tag@example-domain.com", "a@localhost", "用户@example.com", "उपयोगकर्ता@उदाहरण.कॉम", "Name <a@example.com>", "a..b@example.com", "a\xff@example.com", "a@[127.0.0.1]", "a@[::1]", "a@[IPv6:::1]", "a@[IPv6:127.0.0.1]", `"a b"@example.com`, "a@example.com.", "a@example.com (comment)"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkEmailParity(t, s)
	})
}

func TestEmailSyntaxParity(t *testing.T) {
	for _, local := range []string{"a", "a.b", "a..b", "a.", "a b", `"a"`, `"a b"`, `"a\"b"`, "用户", "a\xff"} {
		for _, domain := range []string{"example.com", "localhost", ".example", "example.", "a..b", "[127.0.0.1]", "[::1]", "[IPv6:::1]", "[IPv6:127.0.0.1]", "[IPv6:::ffff:127.0.0.1]", "[IPv6:fe80::1%en0]"} {
			for _, form := range []string{"%s", " %s", "%s ", "<%s>", `"" <%s>`, "Name <%s>", "%s (comment)", "group:%s;"} {
				s := fmt.Sprintf(form, local+"@"+domain)
				checkEmailParity(t, s)
			}
		}
	}
}

func TestHTTPURLParity(t *testing.T) {
	for _, scheme := range []string{"http://", "https://", "HTTP://", "httpſ://", "httPſ://", "ftp://"} {
		for _, host := range []string{"a", "localhost", "example.com", "A0.b2", "192.0.2.1", "a..b", ".a", "a.", "a-b", "a_b", "例子.广告", "a\xff", "a:80", "a:", "a:00000", "a:-1", "a:-", "a:.", "a:80:80", "user@a", "[::1]", "[::1]:80", "a%25", ""} {
			for _, path := range []string{"", "/", "/hook", "/a-b_0.~", "/a/b", "/a?x=1", "?q=%xx", "/a#fragment", "#%xx", "#\n", "/%xx", "/a\n", "/a b\\c", "/a?q=%2F#b", "?a#b?c", "#a#b", "#%", "?\n", "?\x7f", "?\x7f#a"} {
				s := scheme + host + path
				checkHTTPURLParity(t, s)
			}
		}
	}
}

func FuzzHTTPURLParity(f *testing.F) {
	for _, s := range []string{"https://example.com/hook", "HTTP://localhost:3000", "httpſ://example.com", "https://example.com/a?q=b#c", "https://example.com?q=%xx", "https://user@example.com", "https://[2001:db8::1]/", "https://example.com/%xx", "https://例子.广告/", "https://example.com#\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkHTTPURLParity(t, s)
	})
}

func TestHTTPURLSchemeParity(t *testing.T) {
	for _, base := range []string{"http", "https"} {
		for _, scheme := range caseVariants(base) {
			checkHTTPURLParity(t, scheme+"://example.com/path?query#fragment")
		}
	}
}

// caseVariants returns each spelling of s that uses a case variant of each
// letter under Unicode simple case folding, such as "httpſ" for "https".
func caseVariants(s string) []string {
	spellings := []string{""}
	for _, letter := range s {
		variants := []rune{letter}
		for r := unicode.SimpleFold(letter); r != letter; r = unicode.SimpleFold(r) {
			variants = append(variants, r)
		}
		var next []string
		for _, prefix := range spellings {
			for _, r := range variants {
				next = append(next, prefix+string(r))
			}
		}
		spellings = next
	}
	return spellings
}

func TestAddressByteParity(t *testing.T) {
	for _, s := range []string{"a.b@example.com", "用户@例子.广告", "a@[127.0.0.1]", "a@[::1]", "a@[IPv6:::1]"} {
		for input := range byteChanges(s) {
			checkEmailParity(t, input)
		}
	}
	for _, s := range []string{"http://a-b.c:80/path?query=%xx#fragment", "HTTPS://例子.广告/a", "https://[::1]:80/", "https://a/%20?q=%xx#%20"} {
		for input := range byteChanges(s) {
			checkHTTPURLParity(t, input)
		}
	}
}

// byteChanges yields each string that has one byte of s set to each of the
// 256 byte values, including the string s itself.
func byteChanges(s string) iter.Seq[string] {
	return func(yield func(string) bool) {
		p := []byte(s)
		for i := range p {
			original := p[i]
			for v := range 256 {
				p[i] = byte(v)
				if !yield(string(p)) {
					return
				}
			}
			p[i] = original
		}
	}
}

// checkEmailParity checks that Email accepts s exactly when mail.ParseAddress
// returns s as an address without a display name.
func checkEmailParity(t *testing.T, s string) {
	t.Helper()
	a, err := mail.ParseAddress(s)
	want := err == nil && a.Name == "" && a.Address == s
	if got := Email(s); got != want {
		t.Fatalf("Email(%q)=%t, mail.ParseAddress=%t", s, got, want)
	}
}

// checkHTTPURLParity checks that HTTPURL accepts s exactly when url.Parse
// returns an http or https URL with a hostname and no user.
func checkHTTPURLParity(t *testing.T, s string) {
	t.Helper()
	u, err := url.Parse(s)
	want := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
	if got := HTTPURL(s); got != want {
		t.Fatalf("HTTPURL(%q)=%t, url.Parse=%t", s, got, want)
	}
}

func FuzzRuneLengthParity(f *testing.F) {
	for _, s := range []string{"", "User0001", "東京チーム", "🙂界a", "abc\xffdef", "a\x80", "\x7f\x80", strings.Repeat("a", 64), strings.Repeat("a", 65), strings.Repeat("界", 256)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		want := -1
		if utf8.ValidString(s) {
			want = utf8.RuneCountInString(s)
		}
		if got := RuneLength(s); got != want {
			t.Fatalf("RuneLength(%q)=%d, want %d", s, got, want)
		}
	})
}

func TestIPv4Parity(t *testing.T) {
	parts := []string{"", "0", "1", "9", "10", "99", "100", "255", "256", "00", "01", "001", "-1", "+1", "999", "1000"}
	for _, a := range parts {
		for _, b := range parts {
			for _, c := range parts {
				for _, d := range parts {
					s := a + "." + b + "." + c + "." + d
					addr, err := netip.ParseAddr(s)
					want := err == nil && addr.Is4()
					if got := IPv4(s); got != want {
						t.Fatalf("IPv4(%q)=%t, netip.ParseAddr=%t", s, got, want)
					}
				}
			}
		}
	}
	for _, s := range []string{"192.0.2.1", "0.0.0.0", "255.255.255.255", "::ffff:192.0.2.1", "1.2.3.4:80", "1.2.3.4%zone", "1.2.3.4\n", "1.2.3.\xff",
		"1", "1.2", "1.2.3", "1x2.3.4", "1.2x3.4", "1.2.3x4", "1.2.3.4.5", "1.18446744073709551617.1.1"} {
		addr, err := netip.ParseAddr(s)
		want := err == nil && addr.Is4()
		if got := IPv4(s); got != want {
			t.Fatalf("IPv4(%q)=%t, netip.ParseAddr=%t", s, got, want)
		}
	}
}

func FuzzIPv4Parity(f *testing.F) {
	for _, s := range []string{"192.0.2.1", "0.0.0.0", "255.255.255.255", "01.2.3.4", "256.1.1.1", "::ffff:192.0.2.1", "1.2.3.4:80"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		addr, err := netip.ParseAddr(s)
		want := err == nil && addr.Is4()
		if got := IPv4(s); got != want {
			t.Fatalf("IPv4(%q)=%t, netip.ParseAddr=%t", s, got, want)
		}
	})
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
