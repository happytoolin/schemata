package velo

import "net/mail"

// The checks in this file follow go-playground/validator v10.30.5.

// Email accepts text that mail.ParseAddress parses and that go-playground's
// email pattern matches. This does not verify that the mailbox exists.
func Email(s string) bool {
	if !emailRegex().MatchString(s) {
		return false
	}
	_, err := mail.ParseAddress(s)
	return err == nil
}

// HTTPURL accepts a URL that URL accepts, with the http or https scheme and a
// host. User information is allowed. It does not perform network checks.
func HTTPURL(s string) bool {
	u, ok := parseURL(s)
	return ok && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}
