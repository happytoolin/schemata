package velo

import (
	"net"
	"strings"
	"testing"
)

func TestFormatChecks(t *testing.T) {
	label := strings.Repeat("a", 63)
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"url", URL, []string{"https://example.com", "HTTP://EXAMPLE.COM/a", "mailto:a@b.c", "file:///tmp/x", "a:#frag", "ftp://x"}, []string{"", "example.com", "/path", "file://", "file:///", "http://", "http://%zz", ":x"}},
		{"https_url", HTTPSURL, []string{"https://example.com", "HTTPS://Example.com/x?y"}, []string{"", "http://example.com", "https://", "https:/x", "https:x"}},
		{"uri", URI, []string{"/path", "https://example.com", "x:y", "/a#%zz"}, []string{"", "#x", "path", "http://%zz"}},
		{"json", JSON, []string{"{}", `{"a":[1,true,null]}`, " 1 ", `"é"`}, []string{"", "{", "{a:1}", "[1,]", "01"}},
		{"json bytes", func(s string) bool { return JSONBytes([]byte(s)) }, []string{"{}", "null", " 1 "}, []string{"", "{", "\xff"}},
		{"uuid", UUID, []string{"a987fbc9-4bed-3078-cf07-9141ba07c9f3", "A987FBC9-4BED-3078-CF07-9141BA07C9F3"}, []string{"", "a987fbc94bed3078cf079141ba07c9f3", "a987fbc9-4bed-3078-cf07-9141ba07c9f", "g987fbc9-4bed-3078-cf07-9141ba07c9f3"}},
		{"uuid3", UUID3, []string{"a987fbc9-4bed-3078-cf07-9141ba07c9f3"}, []string{"A987FBC9-4BED-3078-CF07-9141BA07C9F3", "a987fbc9-4bed-4078-8f07-9141ba07c9f3"}},
		{"uuid5", UUID5, []string{"987fbc97-4bed-5078-9f07-9141ba07c9f3"}, []string{"987fbc97-4bed-5078-cf07-9141ba07c9f3", "987FBC97-4BED-5078-AF07-9141BA07C9F3"}},
		{"uuid3_rfc4122", UUID3RFC4122, []string{"A987FBC9-4BED-3078-CF07-9141BA07C9F3"}, []string{"a987fbc9-4bed-4078-8f07-9141ba07c9f3"}},
		{"uuid5_rfc4122", UUID5RFC4122, []string{"987FBC97-4BED-5078-AF07-9141BA07C9F3"}, []string{"987fbc97-4bed-5078-cf07-9141ba07c9f3"}},
		{"ulid", ULID, []string{"01G65Z755AFWAKHE12NY0CQ9FH", "01g65z755afwakhe12ny0cq9fh", "01G65Z755AFWAKHE12NY0CQ9FK"}, []string{"", "01G65Z755AFWAKHE12NY0CQ9FI", "01G65Z755AFWAKHE12NY0CQ9F", "01G65Z755AFWAKHE12NY0CQ9FHH", "01G65Z755AFWAKHE12NY0CQ9F\xff"}},
		{"e164", E164, []string{"+12025550123", "12025550", "+123456789012345"}, []string{"", "+1234567", "+1234567890123456", "+02025550123", "++12025550123", "+1-202-555-0123"}},
		{"semver", Semver, []string{"0.0.0", "1.2.3-rc.1+build.5", "1.0.0-0.3.7", "1.0.0-x-y-z.--", "1.0.0+0005"}, []string{"", "1.2", "1.2.3.4", "1.2.3.", "01.2.3", "1.2.3-01", "1.2.3-", "1.2.3+", "1.2.3-a..b", "v1.2.3", "1.2.3+a+b"}},
		{"hostname", Hostname, []string{"a", "example.com", "a-b.c1", label + ".x"}, []string{"", "1a", "-a", "a-", "a..b", "a.", "a_b", label + "a", "é"}},
		{"hostname_rfc1123", HostnameRFC1123, []string{"1a", "123.456", "a.b-c"}, []string{"", "a.", ".a", "a.-b"}},
		{"fqdn", FQDN, []string{"example.com", "example.com.", "a-.b", "1.a2", label + ".a"}, []string{"", ".", "com", "a.1", "a.b..", "-a.b", "a." + label + "b", strings.Repeat("a.", 127) + "aa"}},
		{"ip", IP, []string{"1.2.3.4", "::1", "::ffff:1.2.3.4", "2001:db8::1"}, []string{"", "1.2.3", "01.2.3.4", "fe80::1%eth0", "1.2.3.4 "}},
		{"cidr", CIDR, []string{"1.2.3.4/24", "1.2.3.4/024", "::/0", "2001:db8::1/64"}, []string{"", "1.2.3.4", "1.2.3.4/", "1.2.3.4/+24", "1.2.3.4/33", "::/129", "fe80::1%eth0/64", "1.2.3/0", "/0"}},
		{"cidrv4", CIDRv4, []string{"10.0.0.0/8", "1.2.3.4/32", "::ffff:1.2.3.0/120"}, []string{"1.2.3.4/24", "::/0"}},
		{"cidrv6", CIDRv6, []string{"2001:db8::1/64", "::1.2.3.4/96"}, []string{"10.0.0.0/8", "::ffff:1.2.3.0/120"}},
		{"latitude", Latitude, []string{"0", "-90", "+90.000", "89.999", "-0.5", "9"}, []string{"", "90.001", "91", "05", "-", ".5", "1.", "+-1", "1e1"}},
		{"longitude", Longitude, []string{"0", "-180", "180.0", "179.9999", "99"}, []string{"", "180.1", "181", "099", "1000"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, s := range tc.valid {
				if !tc.check(s) {
					t.Errorf("rejected %q", s)
				}
			}
			for _, s := range tc.invalid {
				if tc.check(s) {
					t.Errorf("accepted %q", s)
				}
			}
		})
	}
}

func TestIPMatchesParseIP(t *testing.T) {
	for _, s := range []string{
		"", "1.2.3.4", "01.2.3.4", "1.2.3", "1.2.3.256", "::", "::1", "2001:db8::1", "::ffff:1.2.3.4", "::ffff:102:304",
		"fe80::1%eth0", "1.2.3.4%eth0", "::ffff:1.2.3.4%eth0", "[::1]", "1.2.3.4 ", "a", "::g",
	} {
		ip := net.ParseIP(s)
		if got, want := IP(s), ip != nil; got != want {
			t.Errorf("IP(%q) = %v, want %v", s, got, want)
		}
		if got, want := IPv4(s), ip != nil && ip.To4() != nil; got != want {
			t.Errorf("IPv4(%q) = %v, want %v", s, got, want)
		}
		if got, want := IPv6(s), ip != nil && ip.To4() == nil; got != want {
			t.Errorf("IPv6(%q) = %v, want %v", s, got, want)
		}
	}
}
