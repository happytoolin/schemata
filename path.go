package velo

import (
	"strconv"
	"strings"
)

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

// JoinPointerPath concatenates escaped path fragments without adding separators.
func JoinPointerPath(parts ...string) string {
	for len(parts) > 0 && parts[0] == "" {
		parts = parts[1:]
	}
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) == 1 {
		return parts[0]
	}
	var buf [32]byte
	n := 0
	for _, part := range parts {
		if len(part) > len(buf)-n {
			return strings.Join(parts, "")
		}
		n += copy(buf[n:], part)
	}
	return string(buf[:n])
}

// PointerIndexPair formats first/second between escaped path fragments.
// The prefix includes the separator before first; suffix follows second.
func PointerIndexPair(prefix, suffix string, first, second int) string {
	if uint(first) < 10 && uint(second) < 10 {
		indices := [3]byte{byte('0' + first), '/', byte('0' + second)}
		var buf [16]byte
		if len(prefix) <= len(buf)-len(indices)-len(suffix) {
			n := copy(buf[:], prefix)
			n += copy(buf[n:], indices[:])
			n += copy(buf[n:], suffix)
			return string(buf[:n])
		}
		return prefix + string(indices[:]) + suffix
	}
	return prefix + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
}
