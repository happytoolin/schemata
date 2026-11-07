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

// Path is the JSON Pointer of a value inside a recursive model. Generated
// helpers for recursive types pass it by value and append one part for each
// level, so a valid value builds no text. String builds the text only for an
// issue.
type Path []PathPart

// PathPart is one part of a Path. Make it with PathText, PathIndex, PathKey,
// PathInt, PathUint, or PathBool.
type PathPart struct {
	text string
	num  uint64
	kind pathKind
}

type pathKind uint8

const (
	pathText  pathKind = iota // text holds escaped tokens with their separators.
	pathIndex                 // num holds a slice or array index.
	pathKey                   // text holds a map key to escape.
	pathInt                   // num holds an int64 map key.
	pathUint                  // num holds a uint64 map key.
)

// PathText returns a part of escaped JSON Pointer tokens, each with its "/"
// separator, such as "/children".
func PathText(text string) PathPart { return PathPart{text: text} }

// PathIndex, PathKey, PathInt, PathUint, and PathBool each write their "/"
// separator.

// PathIndex returns the part of a slice or array index.
func PathIndex(i int) PathPart { return PathPart{num: uint64(i), kind: pathIndex} }

// PathKey returns the part of a string map key. String escapes the key.
func PathKey(key string) PathPart { return PathPart{text: key, kind: pathKey} }

// PathInt returns the part of a signed integer map key.
func PathInt(key int64) PathPart { return PathPart{num: uint64(key), kind: pathInt} }

// PathUint returns the part of an unsigned integer map key.
func PathUint(key uint64) PathPart { return PathPart{num: key, kind: pathUint} }

// PathBool returns the part of a bool map key.
func PathBool(key bool) PathPart { return PathPart{text: "/" + strconv.FormatBool(key)} }

// String returns the JSON Pointer text of p.
func (p Path) String() string {
	var b []byte
	for _, part := range p {
		switch part.kind {
		case pathText:
			b = append(b, part.text...)
		case pathIndex, pathUint:
			b = strconv.AppendUint(append(b, '/'), part.num, 10)
		case pathInt:
			b = strconv.AppendInt(append(b, '/'), int64(part.num), 10)
		case pathKey:
			b = append(append(b, '/'), EscapePointerToken(part.text)...)
		}
	}
	return string(b)
}
