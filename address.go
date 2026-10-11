package velo

import (
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Email accepts mail.ParseAddress input with no display name and an address
// equal to the input. Local domains and international addresses may pass.
// This does not verify that the mailbox exists.
func Email(s string) bool {
	local, domain, found := strings.Cut(s, "@")
	if !found || local == "" || domain == "" {
		return false
	}
	if mailDotAtom(local) && mailDotAtom(domain) {
		return true
	}
	a, err := mail.ParseAddress(s)
	return err == nil && a.Name == "" && a.Address == s
}

// Unquoted dot-atoms are preserved by mail.ParseAddress on both sides of @.
// Its RFC 6532 extension accepts every valid multibyte UTF-8 character.
func mailDotAtom(s string) bool {
	if s[0] == '.' || s[len(s)-1] == '.' {
		return false
	}
	previousDot := false
	for i := 0; i < len(s); {
		c := s[i]
		if c >= utf8.RuneSelf {
			_, size := utf8.DecodeRuneInString(s[i:])
			if size == 1 {
				return false
			}
			i += size
		} else {
			if c == '.' {
				if previousDot {
					return false
				}
				previousDot = true
				i++
				continue
			}
			if c < '!' || c > '~' {
				return false
			}
			switch c {
			case '(', ')', '<', '>', '[', ']', ':', ';', '@', '\\', ',', '"':
				return false
			}
			i++
		}
		previousDot = false
	}
	return true
}

// HTTPURL follows net/url.Parse acceptance for http or https URLs with a
// nonempty hostname and no user credentials. It does not perform network checks.
func HTTPURL(s string) bool {
	scheme, rest, found := strings.Cut(s, "://")
	if !found || !(strings.EqualFold(scheme, "http") || strings.EqualFold(scheme, "https")) {
		return false
	}
	authority, tail := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority, tail = rest[:i], rest[i:]
	}
	if strings.Contains(authority, "@") {
		return false
	}
	host, port, hasPort := strings.Cut(authority, ":")
	if plainURLHost(host) && (!hasPort || port == "" || Number(port)) {
		beforeFragment, fragment, _ := strings.Cut(tail, "#")
		path, query, _ := strings.Cut(beforeFragment, "?")
		if plainURLText(path, false) && plainURLText(query, true) && plainURLText(fragment, false) {
			return true
		}
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

// Leave bracketed hosts, host escapes and other punctuation to net/url.
func plainURLHost(host string) bool {
	if host == "" {
		return false
	}
	for i := range len(host) {
		c := host[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_' || c >= utf8.RuneSelf) {
			return false
		}
	}
	return true
}

// Raw query escapes are not parsed by url.Parse. Path and fragment escapes are.
func plainURLText(s string, query bool) bool {
	for i := range len(s) {
		if s[i] < ' ' || s[i] == 0x7f || s[i] == '%' && !query {
			return false
		}
	}
	return true
}
