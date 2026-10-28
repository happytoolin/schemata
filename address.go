package velo

import (
	"net/mail"
	"net/url"
	"strings"
)

// The checks in this file follow go-playground/validator v10.30.5.

// Email accepts text that mail.ParseAddress parses and that go-playground's
// email pattern matches. This does not verify that the mailbox exists.
func Email(s string) bool {
	if _, err := mail.ParseAddress(s); err != nil {
		return false
	}
	return emailRegex().MatchString(s)
}

// HTTPURL accepts a URL that URL accepts, with the http or https scheme and a
// host. User information is allowed. It does not perform network checks.
func HTTPURL(s string) bool {
	if !URL(s) {
		return false
	}
	u, err := url.Parse(strings.ToLower(s))
	return err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}
