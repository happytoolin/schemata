package velo

import "net/mail"

// The checks in this file follow go-playground/validator v10.30.5.

// Email accepts text that mail.ParseAddress parses and that go-playground's
// email pattern matches. This does not verify that the mailbox exists.
func Email(s string) bool {
	if !emailRegex.MatchString(s) {
		return false
	}
	// mail.ParseAddress accepts each such address, so it does not need to run.
	// Most addresses have this form, and the parser allocates.
	if plainAddressRegex.MatchString(s) {
		return true
	}
	_, err := mail.ParseAddress(s)
	return err == nil
}

// emailAtom is the atext of RFC 5322 in ASCII, as net/mail reads it.
const emailAtom = "[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+"

// plainAddressRegex matches a dot-atom, @, and a dot-atom.
var plainAddressRegex = &lazyRegexp{expr: "^" + emailAtom + `(?:\.` + emailAtom + ")*@" + emailAtom + `(?:\.` + emailAtom + ")*$"}

// HTTPURL accepts a URL that URL accepts, with the http or https scheme and a
// host. User information is allowed. It does not perform network checks.
func HTTPURL(s string) bool {
	u, ok := parseURL(s)
	return ok && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}
