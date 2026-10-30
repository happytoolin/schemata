package velo

import (
	"encoding/json"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// The checks in this file follow go-playground/validator v10.30.5, except
// Date, which has no go-playground form. They do not perform network lookups.

// URL accepts a URL with a scheme, as url.Parse reads its lowercase form.
// A file URL needs a path. Another URL needs a host, a fragment, or opaque data.
func URL(s string) bool {
	_, ok := parseURL(s)
	return ok
}

// parseURL returns the parsed lowercase form of s, and whether URL accepts it.
func parseURL(s string) (*url.URL, bool) {
	s = strings.ToLower(s)
	if s == "" {
		return nil, false
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" {
		return nil, false
	}
	if u.Scheme == "file" {
		return u, u.Path != "" && u.Path != "/"
	}
	return u, u.Host != "" || u.Fragment != "" || u.Opaque != ""
}

// HTTPSURL accepts a URL that URL accepts, with the https scheme and a host.
func HTTPSURL(s string) bool {
	u, ok := parseURL(s)
	return ok && u.Host != "" && u.Scheme == "https"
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
func UUID(s string) bool { return uUIDRegex().MatchString(s) }

// UUID3 accepts a lowercase version 3 UUID of any variant.
func UUID3(s string) bool { return uUID3Regex().MatchString(s) }

// UUID4 accepts a lowercase version 4 UUID with the RFC 4122 variant.
func UUID4(s string) bool { return uUID4Regex().MatchString(s) }

// UUID5 accepts a lowercase version 5 UUID with the RFC 4122 variant.
func UUID5(s string) bool { return uUID5Regex().MatchString(s) }

// UUID3RFC4122 accepts a version 3 UUID of any variant, in either case.
func UUID3RFC4122(s string) bool { return uUID3RFC4122Regex().MatchString(s) }

// UUID4RFC4122 accepts a version 4 UUID with the RFC 4122 variant, in either case.
func UUID4RFC4122(s string) bool { return uUID4RFC4122Regex().MatchString(s) }

// UUID5RFC4122 accepts a version 5 UUID with the RFC 4122 variant, in either case.
func UUID5RFC4122(s string) bool { return uUID5RFC4122Regex().MatchString(s) }

// ULID accepts 26 Crockford base32 characters in either case. It does not
// check that the timestamp fits in 48 bits.
func ULID(s string) bool { return uLIDRegex().MatchString(s) }

// E164 accepts an optional plus sign and 8 to 15 digits, with no leading zero.
func E164(s string) bool { return e164Regex().MatchString(s) }

// Semver accepts a Semantic Versioning 2.0.0 version, such as 1.2.3-rc.1+build.5.
func Semver(s string) bool { return semverRegex().MatchString(s) }

// Hostname accepts an RFC 952 host name: dot-separated labels of 1 to 63
// letters, digits, or hyphens, with no hyphen at either end. The first
// label starts with a letter.
func Hostname(s string) bool { return hostnameRegexRFC952().MatchString(s) }

// HostnameRFC1123 accepts a host name as Hostname does, but the first label
// can also start with a digit.
func HostnameRFC1123(s string) bool { return hostnameRegexRFC1123().MatchString(s) }

// FQDN accepts a fully qualified domain name of at most 253 characters,
// without a trailing dot. The last label starts with a letter. One trailing
// dot is allowed.
func FQDN(s string) bool {
	if s == "" || len(strings.TrimSuffix(s, ".")) > 253 {
		return false
	}
	return fqdnRegexRFC1123().MatchString(s)
}

// IP accepts an IPv4 or IPv6 address that net.ParseIP parses. net.ParseIP calls
// netip.ParseAddr and rejects a zone.
func IP(s string) bool {
	ip, err := netip.ParseAddr(s)
	return err == nil && ip.Zone() == ""
}

// IPv4 accepts an IPv4 address that net.ParseIP parses, including an
// IPv4-mapped IPv6 address.
func IPv4(s string) bool {
	ip, err := netip.ParseAddr(s)
	return err == nil && ip.Zone() == "" && (ip.Is4() || ip.Is4In6())
}

// IPv6 accepts an IPv6 address that net.ParseIP parses. An IPv4-mapped
// address fails.
func IPv6(s string) bool {
	ip, err := netip.ParseAddr(s)
	return err == nil && ip.Zone() == "" && ip.Is6() && !ip.Is4In6()
}

// CIDR accepts an IP address and prefix length that net.ParseCIDR parses.
// The address can have host bits.
func CIDR(s string) bool { _, _, err := net.ParseCIDR(s); return err == nil }

// CIDRv4 accepts an IPv4 network address and prefix length, such as
// 10.0.0.0/8. The address must have no host bits.
func CIDRv4(s string) bool {
	ip, network, err := net.ParseCIDR(s)
	return err == nil && ip.To4() != nil && network.IP.Equal(ip)
}

// CIDRv6 accepts an IPv6 address and prefix length. The address can have
// host bits.
func CIDRv6(s string) bool {
	ip, _, err := net.ParseCIDR(s)
	return err == nil && ip.To4() == nil
}

// Latitude accepts decimal degrees from -90 to 90, with an optional sign.
func Latitude(s string) bool { return latitudeRegex().MatchString(s) }

// Longitude accepts decimal degrees from -180 to 180, with an optional sign.
func Longitude(s string) bool { return longitudeRegex().MatchString(s) }

// Date accepts exactly YYYY-MM-DD, with Gregorian calendar checks, as
// time.Parse(time.DateOnly, s) does. Years 0000 through 9999 are supported.
func Date(s string) bool { _, err := time.Parse(time.DateOnly, s); return err == nil }

// DateTimeLayout reports whether time.Parse(layout, s) succeeds. It allocates
// when s does not match the layout.
func DateTimeLayout(s, layout string) bool { _, err := time.Parse(layout, s); return err == nil }
