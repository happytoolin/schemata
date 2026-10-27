package ecmaregex

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// runeRange is an inclusive range of code points.
type runeRange struct{ lo, hi rune }

// runeSet is a set of code points: sorted ranges that neither overlap nor
// touch.
type runeSet []runeRange

// decodeRanges reads a range list of tables.go: for each
// range, the gap after the previous range and the length minus one, as
// unsigned varints.
func decodeRanges(data string) runeSet {
	var s runeSet
	next := rune(0)
	for i := 0; i < len(data); {
		var gap, length uint64
		gap, i = uvarint(data, i)
		length, i = uvarint(data, i)
		lo := next + rune(gap)
		next = lo + rune(length) + 1
		s = append(s, runeRange{lo, next - 1})
	}
	return s
}

// uvarint reads the unsigned varint at s[i]. It returns the value and the
// offset after it.
func uvarint(s string, i int) (uint64, int) {
	var v uint64
	for shift := 0; ; shift += 7 {
		c := s[i]
		i++
		v |= uint64(c&0x7f) << shift
		if c < 0x80 {
			return v, i
		}
	}
}

// tableSet returns the code points of t.
func tableSet(t *unicode.RangeTable) runeSet {
	var s runeSet
	add := func(lo, hi, stride uint32) {
		if stride == 1 {
			s = append(s, runeRange{rune(lo), rune(hi)})
			return
		}
		for c := lo; c <= hi; c += stride {
			s = append(s, runeRange{rune(c), rune(c)})
		}
	}
	for _, r := range t.R16 {
		add(uint32(r.Lo), uint32(r.Hi), uint32(r.Stride))
	}
	for _, r := range t.R32 {
		add(r.Lo, r.Hi, r.Stride)
	}
	return s.normalize()
}

// normalize sorts s and merges the ranges that overlap or touch. It reuses
// the storage of s.
func (s runeSet) normalize() runeSet {
	slices.SortFunc(s, func(a, b runeRange) int { return int(a.lo - b.lo) })
	out := s[:0]
	for _, r := range s {
		if n := len(out); n > 0 && r.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, r.hi)
			continue
		}
		out = append(out, r)
	}
	return out
}

// complement returns the code points that are not in s.
func (s runeSet) complement() runeSet {
	var out runeSet
	next := rune(0)
	for _, r := range s {
		if r.lo > next {
			out = append(out, runeRange{next, r.lo - 1})
		}
		next = r.hi + 1
	}
	if next <= unicode.MaxRune {
		out = append(out, runeRange{next, unicode.MaxRune})
	}
	return out
}

// re2 returns s as RE2 syntax: a class body inside a class, or else a class
// that matches s, or its complement when negate is true. An empty class body
// has no code points.
func (s runeSet) re2(negate, inClass bool) string {
	var b strings.Builder
	for _, r := range s {
		if r.lo == r.hi {
			fmt.Fprintf(&b, `\x{%x}`, r.lo)
		} else {
			fmt.Fprintf(&b, `\x{%x}-\x{%x}`, r.lo, r.hi)
		}
	}
	body := b.String()
	switch {
	case inClass:
		return body
	case body == "" && negate:
		return `[\x{0}-\x{10ffff}]`
	case body == "":
		return `[^\x{0}-\x{10ffff}]`
	case negate:
		return "[^" + body + "]"
	}
	return "[" + body + "]"
}

// propertySet returns the code points of \p{body}. The parser accepted
// body.
func propertySet(body string) runeSet {
	if name, value, ok := strings.Cut(body, "="); ok {
		switch nonbinaryProperty(name) {
		case "General_Category":
			return tableSet(unicode.Categories[generalCategory(value)])
		case "Script":
			return scriptSet(scriptName(value), false)
		}
		return scriptSet(scriptName(value), true)
	}
	if category := generalCategory(body); category != "" {
		return tableSet(unicode.Categories[category])
	}
	switch name := binaryProperty(body); name {
	case "Any":
		return runeSet{{0, unicode.MaxRune}}
	case "ASCII":
		return runeSet{{0, 0x7f}}
	case "Assigned":
		return tableSet(unicode.Categories["Cn"]).complement()
	default:
		return decodeRanges(binaryRanges(name))
	}
}

// scriptSet returns the code points with the Script value name, or with
// name in Script_Extensions when extensions is true. No code point has the
// value Katakana_Or_Hiragana. Unknown is the code points that no script has.
func scriptSet(name string, extensions bool) runeSet {
	var s runeSet
	switch name {
	case "Katakana_Or_Hiragana":
	case "Unknown":
		for _, t := range unicode.Scripts {
			s = append(s, tableSet(t)...)
		}
		s = s.normalize().complement()
	default:
		s = tableSet(unicode.Scripts[name])
	}
	if !extensions {
		return s
	}
	// A code point in ScriptExtensions.txt has the scripts of its range there,
	// instead of its Script value.
	var listed, with runeSet
	next := rune(0)
	for i := 0; i < len(scriptExtensions); {
		var gap, length uint64
		gap, i = uvarint(scriptExtensions, i)
		length, i = uvarint(scriptExtensions, i)
		r := runeRange{next + rune(gap), next + rune(gap+length)}
		next = r.hi + 1
		count := int(scriptExtensions[i])
		i++
		listed = append(listed, r)
		for range count {
			if extensionScripts[scriptExtensions[i]] == name {
				with = append(with, r)
			}
			i++
		}
	}
	return intersect(s, listed.complement()).union(with)
}

// union returns the code points in s or t.
func (s runeSet) union(t runeSet) runeSet {
	return append(slices.Clone(s), t...).normalize()
}

// intersect returns the code points in both s and t.
func intersect(s, t runeSet) runeSet {
	var out runeSet
	for i, j := 0, 0; i < len(s) && j < len(t); {
		lo, hi := max(s[i].lo, t[j].lo), min(s[i].hi, t[j].hi)
		if lo <= hi {
			out = append(out, runeRange{lo, hi})
		}
		if s[i].hi < t[j].hi {
			i++
		} else {
			j++
		}
	}
	return out
}
