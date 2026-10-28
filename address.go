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
	if !mailDotAtom(local) {
		return false
	}
	if mailDotAtom(domain) {
		return true
	}
	if domain[0] != '[' || domain[len(domain)-1] != ']' {
		return false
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
		if alnum(c) {
			i++
			previousDot = false
			continue
		}
		if c >= utf8.RuneSelf {
			_, size := utf8.DecodeRuneInString(s[i:])
			if size == 1 {
				return false
			}
			i += size
			previousDot = false
			continue
		}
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
		previousDot = false
	}
	return true
}

// alnum reports whether c is an ASCII letter or digit.
func alnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// HTTPURL follows net/url.Parse acceptance for http or https URLs with a
// nonempty hostname and no user credentials. It does not perform network checks.
func HTTPURL(s string) bool {
	rest, found := strings.CutPrefix(s, "http://")
	if !found {
		rest, found = strings.CutPrefix(s, "https://")
	}
	if !found {
		var scheme string
		scheme, rest, found = strings.Cut(s, "://")
		// EqualFold also matches Unicode long s. URL schemes contain only ASCII.
		if !found || !(len(scheme) == 4 && strings.EqualFold(scheme, "http") || len(scheme) == 5 && strings.EqualFold(scheme, "https")) {
			return false
		}
	}
	if tail, ok := plainURLAuthority(rest); ok {
		if tail == "" {
			return true
		}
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
func plainURLAuthority(rest string) (tail string, ok bool) {
	i := 0
	for i < len(rest) {
		c := rest[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_' || c >= utf8.RuneSelf) {
			break
		}
		i++
	}
	if i == 0 {
		return "", false
	}
	tail = rest[i:]
	if port, hasPort := strings.CutPrefix(tail, ":"); hasPort {
		i = 0
		for i < len(port) && port[i] >= '0' && port[i] <= '9' {
			i++
		}
		tail = port[i:]
	}
	return tail, tail == "" || tail[0] == '/' || tail[0] == '?' || tail[0] == '#'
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
