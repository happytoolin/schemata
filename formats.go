package velo

import (
	"encoding/json"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// The checks in this file match go-playground/validator v10.30.5. They use
// no regular expressions and do not perform network lookups.

// URL accepts a URL with a scheme, as url.Parse reads its lowercase form.
// A file URL needs a path. Another URL needs a host, a fragment, or opaque data.
func URL(s string) bool {
	u, ok := lowerURL(s)
	if !ok {
		return false
	}
	if u.Scheme == "file" {
		return u.Path != "" && u.Path != "/"
	}
	return u.Host != "" || u.Fragment != "" || u.Opaque != ""
}

// HTTPSURL accepts a URL that URL accepts, with the https scheme and a host.
func HTTPSURL(s string) bool {
	u, ok := lowerURL(s)
	return ok && u.Scheme == "https" && u.Host != ""
}

func lowerURL(s string) (*url.URL, bool) {
	if s == "" {
		return nil, false
	}
	u, err := url.Parse(strings.ToLower(s))
	return u, err == nil && u.Scheme != ""
}

// URI accepts text before the first # that url.ParseRequestURI accepts.
func URI(s string) bool {
	s, _, _ = strings.Cut(s, "#")
	if s == "" {
		return false
	}
	_, err := url.ParseRequestURI(s)
	return err == nil
}

// JSON accepts text that encoding/json.Valid accepts.
func JSON(s string) bool { return json.Valid([]byte(s)) }

// JSONBytes accepts bytes that encoding/json.Valid accepts.
func JSONBytes(b []byte) bool { return json.Valid(b) }

// UUID accepts a hyphenated UUID of any version or variant, in either case.
func UUID(s string) bool { return uuidText(s, 0, false, true) }

// UUID3 accepts a lowercase version 3 UUID of any variant.
func UUID3(s string) bool { return uuidText(s, '3', false, false) }

// UUID4 accepts a lowercase version 4 UUID with the RFC 4122 variant.
func UUID4(s string) bool { return uuidText(s, '4', true, false) }

// UUID5 accepts a lowercase version 5 UUID with the RFC 4122 variant.
func UUID5(s string) bool { return uuidText(s, '5', true, false) }

// UUID3RFC4122 accepts a version 3 UUID of any variant, in either case.
func UUID3RFC4122(s string) bool { return uuidText(s, '3', false, true) }

// UUID4RFC4122 accepts a version 4 UUID with the RFC 4122 variant, in either case.
func UUID4RFC4122(s string) bool { return uuidText(s, '4', true, true) }

// UUID5RFC4122 accepts a version 5 UUID with the RFC 4122 variant, in either case.
func UUID5RFC4122(s string) bool { return uuidText(s, '5', true, true) }

func uuidText(s string, version byte, variant, upper bool) bool {
	if len(s) != 36 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		switch {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return false
			}
		case c >= '0' && c <= '9' || c >= 'a' && c <= 'f':
		case upper && c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	if version != 0 && s[14] != version {
		return false
	}
	// The loop already rejected uppercase letters when upper is false.
	return !variant || strings.IndexByte("89ab", s[19]|0x20) >= 0
}

// ULID accepts 26 Crockford base32 characters in either case. It does not
// check that the timestamp fits in 48 bits. As in go-playground, case folding
// also accepts the Kelvin sign for K and the long s for S.
func ULID(s string) bool {
	n := 0
	for _, r := range s {
		c := byte(r) | 0x20
		switch {
		case r == '\u212a' || r == '\u017f':
		case r >= utf8.RuneSelf:
			return false
		case r >= '0' && r <= '9':
		case c < 'a' || c > 'z' || c == 'i' || c == 'l' || c == 'o' || c == 'u':
			return false
		}
		n++
	}
	return n == 26
}

// E164 accepts an optional plus sign and 8 to 15 digits, with no leading zero.
func E164(s string) bool {
	s = strings.TrimPrefix(s, "+")
	if len(s) < 8 || len(s) > 15 || s[0] == '0' {
		return false
	}
	return digits(s)
}

func digits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Semver accepts a Semantic Versioning 2.0.0 version, such as 1.2.3-rc.1+build.5.
func Semver(s string) bool {
	core, build, hasBuild := strings.Cut(s, "+")
	core, pre, hasPre := strings.Cut(core, "-")
	n := 0
	for part := range strings.SplitSeq(core, ".") {
		if n == 3 || !digits(part) || !numericIdentifier(part) {
			return false
		}
		n++
	}
	if n != 3 {
		return false
	}
	if hasPre && !identifiers(pre, true) {
		return false
	}
	return !hasBuild || identifiers(build, false)
}

// numericIdentifier rejects a leading zero in a nonempty run of digits.
func numericIdentifier(s string) bool { return s != "" && (s == "0" || s[0] != '0') }

// identifiers checks dot-separated identifiers of letters, digits, and
// hyphens. A prerelease identifier of only digits has no leading zero.
func identifiers(s string, prerelease bool) bool {
	for part := range strings.SplitSeq(s, ".") {
		if part == "" {
			return false
		}
		for i := range len(part) {
			if !hostnameChar(part[i]) {
				return false
			}
		}
		if prerelease && digits(part) && !numericIdentifier(part) {
			return false
		}
	}
	return true
}

func hostnameChar(c byte) bool {
	return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z' || c == '-'
}

func letter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

// Hostname accepts an RFC 952 host name: dot-separated labels of 1 to 63
// letters, digits, or hyphens, with no hyphen at either end. The first
// label starts with a letter. A trailing dot is not accepted.
func Hostname(s string) bool { return s != "" && letter(s[0]) && HostnameRFC1123(s) }

// HostnameRFC1123 accepts a host name as Hostname does, but the first label
// can also start with a digit.
func HostnameRFC1123(s string) bool {
	if s == "" {
		return false
	}
	for label := range strings.SplitSeq(s, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			if !hostnameChar(label[i]) {
				return false
			}
		}
	}
	return true
}

// FQDN accepts at most 253 characters, without a trailing dot, in two or
// more labels. A label has 1 to 63 letters, digits, or hyphens and starts with
// a letter or digit. The last label starts with a letter. One trailing dot is
// allowed.
func FQDN(s string) bool {
	s = strings.TrimSuffix(s, ".")
	if len(s) > 253 || !strings.Contains(s, ".") {
		return false
	}
	last := ""
	for label := range strings.SplitSeq(s, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' {
			return false
		}
		for i := range len(label) {
			if !hostnameChar(label[i]) {
				return false
			}
		}
		last = label
	}
	return letter(last[0])
}

// IP accepts an IPv4 or IPv6 address without a zone, as net.ParseIP does.
func IP(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Zone() == ""
}

// CIDR accepts an IP address and prefix length, as net.ParseCIDR does. The
// address can have host bits.
func CIDR(s string) bool {
	_, ok := prefix(s)
	return ok
}

// CIDRv4 accepts an IPv4 network address and prefix length, such as
// 10.0.0.0/8. The address must have no host bits. An IPv4-mapped IPv6 prefix
// is also accepted, as go-playground accepts it.
func CIDRv4(s string) bool {
	p, ok := prefix(s)
	return ok && (p.Addr().Is4() || p.Addr().Is4In6()) && p.Masked().Addr() == p.Addr()
}

// CIDRv6 accepts an IPv6 address and prefix length. IPv4-mapped addresses
// are not accepted. The address can have host bits.
func CIDRv6(s string) bool {
	p, ok := prefix(s)
	return ok && p.Addr().Is6() && !p.Addr().Is4In6()
}

// prefix parses s as net.ParseCIDR does. Unlike netip.ParsePrefix, it
// accepts leading zeros in the prefix length, such as 10.0.0.0/08.
func prefix(s string) (netip.Prefix, bool) {
	text, length, found := strings.Cut(s, "/")
	a, err := netip.ParseAddr(text)
	if !found || err != nil || a.Zone() != "" || length == "" {
		return netip.Prefix{}, false
	}
	bits := 0
	for i := range len(length) {
		if length[i] < '0' || length[i] > '9' {
			return netip.Prefix{}, false
		}
		if bits = bits*10 + int(length[i]-'0'); bits > a.BitLen() {
			return netip.Prefix{}, false
		}
	}
	return netip.PrefixFrom(a, bits), true
}

// Latitude accepts decimal degrees from -90 to 90, with an optional sign.
func Latitude(s string) bool { return degrees(s, 90) }

// Longitude accepts decimal degrees from -180 to 180, with an optional sign.
func Longitude(s string) bool { return degrees(s, 180) }

// degrees accepts an optional sign, an integer part without a leading zero,
// and an optional fraction. At the limit, the fraction has only zeros.
func degrees(s string, limit int) bool {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}
	whole, fraction, hasFraction := strings.Cut(s, ".")
	if !digits(whole) || !numericIdentifier(whole) || len(whole) > 3 || hasFraction && (fraction == "" || !digits(fraction)) {
		return false
	}
	value := 0
	for i := range len(whole) {
		value = value*10 + int(whole[i]-'0')
	}
	return value < limit || value == limit && strings.Trim(fraction, "0") == ""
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

// DateTimeLayout reports whether time.Parse(layout, s) succeeds. It allocates
// when s does not match the layout.
func DateTimeLayout(s, layout string) bool { _, err := time.Parse(layout, s); return err == nil }
