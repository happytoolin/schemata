package velo

import "strings"

var pointerTokenEscaper = strings.NewReplacer("~", "~0", "/", "~1")

// EscapePointerToken escapes a JSON Pointer token and preserves other bytes.
func EscapePointerToken(token string) string {
	tilde, slash := strings.IndexByte(token, '~'), strings.IndexByte(token, '/')
	if tilde < 0 && slash < 0 {
		return token
	}
	if tilde < 0 {
		return strings.ReplaceAll(token, "/", "~1")
	}
	if slash < 0 {
		return strings.ReplaceAll(token, "~", "~0")
	}
	return pointerTokenEscaper.Replace(token)
}
