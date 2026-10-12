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

// ReuseIssuePath joins escaped fragments without changing dst.
// It reuses an identical path in dst's next unused slot when available.
func ReuseIssuePath(dst []Issue, parts ...string) string {
	if len(dst) < cap(dst) {
		cached := dst[:len(dst)+1][len(dst)].Path
		rest := cached
		for _, part := range parts {
			suffix, ok := strings.CutPrefix(rest, part)
			if !ok {
				return strings.Join(parts, "")
			}
			rest = suffix
		}
		if rest == "" {
			return cached
		}
	}
	return strings.Join(parts, "")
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
