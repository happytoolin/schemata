package velo

import (
	"strconv"
	"strings"
)

var pointerTokenEscaper = strings.NewReplacer("~", "~0", "/", "~1")

// EscapePointerToken escapes a JSON Pointer token and preserves other bytes.
func EscapePointerToken(token string) string { return pointerTokenEscaper.Replace(token) }

// PointerIndexPair formats first/second between escaped path fragments.
// The prefix includes the separator before first; suffix follows second.
func PointerIndexPair(prefix, suffix string, first, second int) string {
	return prefix + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
}
