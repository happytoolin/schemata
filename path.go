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

// CachedIssuePath returns an identical path from dst's next unused slot.
// It returns an empty string on a miss and does not change dst.
func CachedIssuePath(dst []Issue, parts ...string) string {
	if len(dst) == cap(dst) {
		return ""
	}
	cached := dst[:len(dst)+1][len(dst)].Path
	offset := 0
	for _, part := range parts {
		if len(part) > len(cached)-offset || cached[offset:offset+len(part)] != part {
			return ""
		}
		offset += len(part)
	}
	if offset == len(cached) {
		return cached
	}
	return ""
}

// CachedIssuePathKey matches an escaped prefix and key in the next unused slot.
// It returns an empty string on a miss and does not change dst.
func CachedIssuePathKey(dst []Issue, prefix, key string) string {
	if len(dst) == cap(dst) {
		return ""
	}
	cached := dst[:len(dst)+1][len(dst)].Path
	if len(cached) >= len(prefix) && len(cached)-len(prefix) == len(key) &&
		cached[:len(prefix)] == prefix && cached[len(prefix):] == key {
		return cached
	}
	return ""
}

// CachedIssuePathPair matches five fragments in dst's next unused slot.
// It returns an empty string on a miss and does not change dst.
func CachedIssuePathPair(dst []Issue, prefix, first, middle, second, suffix string) string {
	if len(dst) == cap(dst) {
		return ""
	}
	cached := dst[:len(dst)+1][len(dst)].Path
	rest, ok := strings.CutPrefix(cached, prefix)
	if !ok {
		return ""
	}
	rest, ok = strings.CutPrefix(rest, first)
	if !ok {
		return ""
	}
	rest, ok = strings.CutPrefix(rest, middle)
	if !ok {
		return ""
	}
	rest, ok = strings.CutPrefix(rest, second)
	if ok && rest == suffix {
		return cached
	}
	return ""
}

// PointerIndexPair formats first/second between escaped path fragments.
// The prefix includes the separator before first; suffix follows second.
func PointerIndexPair(prefix, suffix string, first, second int) string {
	if uint(first) < 10 && uint(second) < 10 {
		var buf [16]byte
		if len(prefix) <= len(buf)-3-len(suffix) {
			n := copy(buf[:], prefix)
			buf[n], buf[n+1], buf[n+2] = byte('0'+first), '/', byte('0'+second)
			n += 3
			n += copy(buf[n:], suffix)
			return string(buf[:n])
		}
		indices := [3]byte{byte('0' + first), '/', byte('0' + second)}
		return prefix + string(indices[:]) + suffix
	}
	return prefix + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
}

// ReusePointerIndexPair formats first/second and reuses a matching path
// from dst's next unused slot for single-digit indices. It does not change dst.
func ReusePointerIndexPair(dst []Issue, prefix, suffix string, first, second int) string {
	if uint(first) < 10 && uint(second) < 10 && len(dst) < cap(dst) {
		cached := dst[:len(dst)+1][len(dst)].Path
		n := len(prefix)
		if len(cached) >= 3 && n <= len(cached)-3 && len(suffix) == len(cached)-3-n &&
			cached[n] == byte('0'+first) && cached[n+1] == '/' && cached[n+2] == byte('0'+second) &&
			cached[:n] == prefix && cached[n+3:] == suffix {
			return cached
		}
	}
	return PointerIndexPair(prefix, suffix, first, second)
}
