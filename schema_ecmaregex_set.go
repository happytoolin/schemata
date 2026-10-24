package velo

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// ecmaRange is an inclusive range of code points.
type ecmaRange struct{ lo, hi rune }

// ecmaSet is a set of code points: sorted ranges that neither overlap nor
// touch.
type ecmaSet []ecmaRange

// ecmaDecodeRanges reads a range list of schema_ecmaregex_tables.go: for each
// range, the gap after the previous range and the length minus one, as
// unsigned varints.
func ecmaDecodeRanges(data string) ecmaSet {
	var s ecmaSet
	next := rune(0)
	for i := 0; i < len(data); {
		var gap, length uint64
		gap, i = ecmaUvarint(data, i)
		length, i = ecmaUvarint(data, i)
		lo := next + rune(gap)
		next = lo + rune(length) + 1
		s = append(s, ecmaRange{lo, next - 1})
	}
	return s
}

// ecmaUvarint reads the unsigned varint at s[i]. It returns the value and the
// offset after it.
func ecmaUvarint(s string, i int) (uint64, int) {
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

// ecmaTableSet returns the code points of t.
func ecmaTableSet(t *unicode.RangeTable) ecmaSet {
	var s ecmaSet
	add := func(lo, hi, stride uint32) {
		if stride == 1 {
			s = append(s, ecmaRange{rune(lo), rune(hi)})
			return
		}
		for c := lo; c <= hi; c += stride {
			s = append(s, ecmaRange{rune(c), rune(c)})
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
func (s ecmaSet) normalize() ecmaSet {
	slices.SortFunc(s, func(a, b ecmaRange) int { return int(a.lo - b.lo) })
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
func (s ecmaSet) complement() ecmaSet {
	var out ecmaSet
	next := rune(0)
	for _, r := range s {
		if r.lo > next {
			out = append(out, ecmaRange{next, r.lo - 1})
		}
		next = r.hi + 1
	}
	if next <= unicode.MaxRune {
		out = append(out, ecmaRange{next, unicode.MaxRune})
	}
	return out
}

// re2 returns s as RE2 syntax: a class body inside a class, or else a class
// that matches s, or its complement when negate is true. An empty class body
// has no code points.
func (s ecmaSet) re2(negate, inClass bool) string {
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

// ecmaPropertySet returns the code points of \p{body}. The parser accepted
// body.
func ecmaPropertySet(body string) ecmaSet {
	if name, value, ok := strings.Cut(body, "="); ok {
		switch ecmaNonbinaryProperty(name) {
		case "General_Category":
			return ecmaTableSet(unicode.Categories[ecmaGeneralCategory(value)])
		case "Script":
			return ecmaScriptSet(ecmaScript(value), false)
		}
		return ecmaScriptSet(ecmaScript(value), true)
	}
	if category := ecmaGeneralCategory(body); category != "" {
		return ecmaTableSet(unicode.Categories[category])
	}
	switch name := ecmaBinaryProperty(body); name {
	case "Any":
		return ecmaSet{{0, unicode.MaxRune}}
	case "ASCII":
		return ecmaSet{{0, 0x7f}}
	case "Assigned":
		return ecmaTableSet(unicode.Categories["Cn"]).complement()
	default:
		return ecmaDecodeRanges(ecmaBinaryRanges(name))
	}
}

// ecmaScriptSet returns the code points with the Script value name, or with
// name in Script_Extensions when extensions is true. No code point has the
// value Katakana_Or_Hiragana. Unknown is the code points that no script has.
func ecmaScriptSet(name string, extensions bool) ecmaSet {
	var s ecmaSet
	switch name {
	case "Katakana_Or_Hiragana":
	case "Unknown":
		for _, t := range unicode.Scripts {
			s = append(s, ecmaTableSet(t)...)
		}
		s = s.normalize().complement()
	default:
		s = ecmaTableSet(unicode.Scripts[name])
	}
	if !extensions {
		return s
	}
	// A code point in ScriptExtensions.txt has the scripts of its range there,
	// instead of its Script value.
	var listed, with ecmaSet
	next := rune(0)
	for i := 0; i < len(ecmaScriptExtensions); {
		var gap, length uint64
		gap, i = ecmaUvarint(ecmaScriptExtensions, i)
		length, i = ecmaUvarint(ecmaScriptExtensions, i)
		r := ecmaRange{next + rune(gap), next + rune(gap+length)}
		next = r.hi + 1
		count := int(ecmaScriptExtensions[i])
		i++
		listed = append(listed, r)
		for range count {
			if ecmaExtensionScripts[ecmaScriptExtensions[i]] == name {
				with = append(with, r)
			}
			i++
		}
	}
	return ecmaIntersect(s, listed.complement()).union(with)
}

// union returns the code points in s or t.
func (s ecmaSet) union(t ecmaSet) ecmaSet {
	return append(slices.Clone(s), t...).normalize()
}

// ecmaIntersect returns the code points in both s and t.
func ecmaIntersect(s, t ecmaSet) ecmaSet {
	var out ecmaSet
	for i, j := 0, 0; i < len(s) && j < len(t); {
		lo, hi := max(s[i].lo, t[j].lo), min(s[i].hi, t[j].hi)
		if lo <= hi {
			out = append(out, ecmaRange{lo, hi})
		}
		if s[i].hi < t[j].hi {
			i++
		} else {
			j++
		}
	}
	return out
}
