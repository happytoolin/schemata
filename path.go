package velo

import "strings"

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
	return strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
}
