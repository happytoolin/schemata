// Package ecmaregex compiles and runs ECMA-262 regular expressions with the u
// flag, the dialect of JSON Schema patterns.
//
// Go regexp runs each pattern that RE2 can express. A backtracking engine with
// a step limit and a memory limit runs the other patterns, such as a
// lookaround or a backreference.
package ecmaregex

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// Compile compiles a JSON Schema pattern. JSON Schema patterns use the
// ECMA-262 dialect with the u flag. Compile translates each construct to an
// RE2 form with the same meaning, and returns an error for a pattern that is
// not valid ECMA-262. The flags of a modifier group change the translation: Go
// regexp folds case as ECMA-262 does with the u flag, and the translation
// handles the m and s flags itself. A pattern that RE2 cannot express, such as
// a lookaround or a backreference, compiles to a backtracking program.
func Compile(pattern string) (Pattern, error) {
	var out strings.Builder
	p := parser{src: pattern, out: &out}
	if err := p.parse(); err != nil {
		return Pattern{}, err
	}
	if !p.unsupported {
		if re, err := regexp.Compile(out.String()); err == nil {
			return Pattern{source: pattern, re: re}, nil
		}
	}
	prog, err := compileECMAProgram(pattern)
	if err != nil {
		return Pattern{}, err
	}
	return Pattern{source: pattern, prog: prog}, nil
}

// Valid reports whether s is a valid ECMA-262 pattern with the u flag. It
// checks only the syntax and the early errors, so every construct is valid,
// including the constructs that RE2 cannot express.
func Valid(s string) bool {
	p := parser{src: s}
	return p.parse() == nil
}

// syntaxError is a syntax error. A constant message needs no allocation.
type syntaxError string

func (e syntaxError) Error() string { return string(e) }

// span is a group name in the source, as byte offsets. The name can hold
// \u escapes.
type span struct{ start, end int }

// frame is an open group.
type frame struct {
	lookaround bool
	flags      uint8 // The modifier flags inside the group.
	nameStart  int   // The number of names when the group opened.
	altStart   int   // The number of names when the current alternative started.
}

// Modifier flags, in the bit order of "ims".
const (
	flagIgnoreCase uint8 = 1 << iota
	flagMultiline
	flagDotAll
)

// parser reads the Pattern grammar of ECMA-262 2025 with the u flag. It
// reads the source left to right with an explicit group stack, so the work is
// linear in the pattern length for any nesting depth.
type parser struct {
	src string
	i   int
	// out receives the RE2 translation. With out nil, the parser checks only
	// the syntax.
	out *strings.Builder
	// unsupported reports a valid construct that RE2 cannot express.
	unsupported bool
	// b receives each construct for the backtracking engine. It needs out,
	// because it reads each character set from its RE2 form.
	b   *builder
	ref bool // The last escape was a backreference.

	groups  int                // Capturing groups.
	backref int                // The largest decimal escape, such as 2 for \2.
	frames  inlineStack[frame] // Open groups. The first frame is the pattern.
	names   inlineStack[span]  // Group names in source order.
	refs    inlineStack[span]  // \k names that no earlier group declares.
	// byName maps each decoded group name to its last index in names. It is
	// built only for patterns with many group names.
	byName map[string]int
}

// inlineStack holds its first entries in place, so that a typical pattern
// needs no allocation. A slice in the struct must not point into the struct
// itself, because that moves the parser to the heap.
type inlineStack[T any] struct {
	n     int
	first [8]T
	more  []T
}

func (s *inlineStack[T]) push(v T) {
	if s.n < len(s.first) {
		s.first[s.n] = v
	} else {
		s.more = append(s.more[:s.n-len(s.first)], v)
	}
	s.n++
}

func (s *inlineStack[T]) at(i int) *T {
	if i < len(s.first) {
		return &s.first[i]
	}
	return &s.more[i-len(s.first)]
}

// ECMA-262 WhiteSpace and LineTerminator code points, which \s matches, and
// the other code points as a class body.
const (
	space      = `\t\n\x{b}\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`
	notSpace   = "[^" + space + "]"
	otherSpace = `\x{0}-\x{8}\x{e}-\x{1f}\x{21}-\x{9f}\x{a1}-\x{167f}\x{1681}-\x{1fff}\x{200b}-\x{2027}\x{202a}-\x{202e}\x{2030}-\x{205e}\x{2060}-\x{2fff}\x{3001}-\x{fefe}\x{ff00}-\x{10ffff}`
)

func (p *parser) peek(offset int) rune {
	if p.i+offset < len(p.src) {
		return rune(p.src[p.i+offset])
	}
	return -1
}

func (p *parser) write(s string) {
	if p.out != nil {
		p.out.WriteString(s)
	}
}

// flags returns the modifier flags of the innermost group.
func (p *parser) flags() uint8 {
	return p.frames.at(p.frames.n - 1).flags
}

func (p *parser) parse() error {
	p.frames.push(frame{})
	for p.i < len(p.src) {
		c := p.src[p.i]
		quantifiable, atom, start := true, true, 0
		if p.b != nil {
			start = p.out.Len()
		}
		switch c {
		case '|':
			p.i++
			p.frames.at(p.frames.n - 1).altStart = p.names.n
			p.write("|")
			if p.b != nil {
				p.b.alternate()
			}
			continue
		case '(':
			if err := p.group(); err != nil {
				return err
			}
			continue
		case ')':
			if p.frames.n == 1 {
				return syntaxError("unmatched )")
			}
			p.i++
			quantifiable, atom = !p.frames.at(p.frames.n-1).lookaround, false
			p.frames.n--
			p.write(")")
			if p.b != nil {
				p.b.close()
			}
		case '^', '$':
			// With the m flag, ^ and $ also match at \r, U+2028, and U+2029.
			if p.flags()&flagMultiline != 0 {
				p.unsupported = true
			}
			p.i++
			p.write(p.src[p.i-1 : p.i])
			quantifiable, atom = false, false
			if p.b != nil {
				p.b.assert(c, p.flags())
			}
		case '\\':
			if b := p.peek(1); b == 'b' || b == 'B' {
				// With the i flag, \b also treats U+017F and U+212A as word
				// characters.
				if p.flags()&flagIgnoreCase != 0 {
					p.unsupported = true
				}
				p.i += 2
				p.write(p.src[p.i-2 : p.i])
				quantifiable, atom = false, false
				if p.b != nil {
					p.b.assert(byte(b), p.flags())
				}
				break
			}
			p.i++
			isSet, set, cp, err := p.escape(false)
			if err != nil {
				return err
			}
			switch {
			case p.ref:
				p.ref, atom = false, false
			case isSet:
				p.write(set)
			default:
				p.literal(cp)
			}
		case '[':
			if err := p.class(); err != nil {
				return err
			}
		case '.':
			p.i++
			if p.flags()&flagDotAll != 0 {
				p.write(`[\x{0}-\x{10ffff}]`)
			} else {
				p.write(`[^\n\r\x{2028}\x{2029}]`)
			}
		case '*', '+', '?', '{':
			return syntaxError("nothing to repeat")
		case '}', ']':
			return syntaxError("lone ] or }")
		default:
			r, size := utf8.DecodeRuneInString(p.src[p.i:])
			p.i += size
			p.literal(r)
		}
		if p.b != nil && atom {
			p.b.atom(p.out.String()[start:], p.flags()&flagIgnoreCase != 0)
		}
		if err := p.quantifier(quantifiable); err != nil {
			return err
		}
	}
	if p.frames.n > 1 {
		return syntaxError("missing )")
	}
	if p.backref > p.groups {
		return syntaxError("backreference to a missing group")
	}
	for i := range p.refs.n {
		if p.lastName(*p.refs.at(i)) < 0 {
			return syntaxError("backreference to a missing group name")
		}
	}
	return nil
}

// group reads the start of a group after the "(" and opens its frame.
func (p *parser) group() error {
	p.i++
	lookaround := false
	flags := p.flags()
	switch {
	case p.peek(0) != '?':
		p.groups++
		p.write("(?:")
		if p.b != nil {
			p.b.open(nodeCapture, "")
		}
	case p.peek(1) == ':':
		p.i += 2
		p.write("(?:")
		if p.b != nil {
			p.b.open(nodeGroup, "")
		}
	case p.peek(1) == '=' || p.peek(1) == '!':
		p.i += 2
		lookaround = true
		p.unsupported = true // RE2 has no lookaround.
		if p.b != nil {
			p.b.openLook(p.src[p.i-1] == '!', false)
		}
	case p.peek(1) == '<' && (p.peek(2) == '=' || p.peek(2) == '!'):
		p.i += 3
		lookaround = true
		p.unsupported = true // RE2 has no lookaround.
		if p.b != nil {
			p.b.openLook(p.src[p.i-1] == '!', true)
		}
	case p.peek(1) == '<':
		p.i++
		name, err := p.groupName()
		if err != nil {
			return err
		}
		if err := p.declare(name); err != nil {
			return err
		}
		p.groups++
		// Captures do not change whether a pattern matches.
		p.write("(?:")
		if p.b != nil {
			p.b.open(nodeCapture, p.nameKey(name))
		}
	default:
		p.i++
		add, remove, err := p.modifiers()
		if err != nil {
			return err
		}
		outer := flags
		flags = (flags | add) &^ remove
		// Go regexp folds case as ECMA-262 does with the u flag, so only the
		// i flag needs an RE2 flag.
		switch {
		case flags&flagIgnoreCase > outer&flagIgnoreCase:
			p.write("(?i:")
		case flags&flagIgnoreCase < outer&flagIgnoreCase:
			p.write("(?-i:")
		default:
			p.write("(?:")
		}
		if p.b != nil {
			p.b.open(nodeGroup, "")
		}
	}
	if p.frames.n > 1000 {
		p.unsupported = true // Go regexp allows 1000 levels.
	}
	p.frames.push(frame{lookaround: lookaround, flags: flags, nameStart: p.names.n, altStart: p.names.n})
	return nil
}

// modifiers reads the flags of a modifier group, such as "i-m:" in "(?i-m:a)",
// and returns the flags to add and to remove. Each of i, m, and s can occur
// once. At least one flag is required.
func (p *parser) modifiers() (add, remove uint8, err error) {
	var seen [2]uint8
	list := 0
	for {
		c := p.peek(0)
		switch c {
		case 'i', 'm', 's':
			bit := uint8(1) << strings.IndexByte("ims", byte(c))
			if (seen[0]|seen[1])&bit != 0 {
				return 0, 0, syntaxError("repeated modifier")
			}
			seen[list] |= bit
		case '-':
			if list == 1 {
				return 0, 0, syntaxError("invalid group")
			}
			list = 1
		case ':':
			if seen[0]|seen[1] == 0 {
				return 0, 0, syntaxError("invalid group")
			}
			p.i++
			return seen[0], seen[1], nil
		default:
			return 0, 0, syntaxError("invalid group")
		}
		p.i++
	}
}

// groupName reads "<name>" at p.i.
func (p *parser) groupName() (span, error) {
	if p.peek(0) != '<' {
		return span{}, syntaxError("invalid group name")
	}
	p.i++
	start := p.i
	for first := true; ; first = false {
		if p.i < len(p.src) && p.src[p.i] == '>' && !first {
			p.i++
			return span{start, p.i - 1}, nil
		}
		r, next := nameRune(p.src, p.i)
		if next < 0 || !(first && idStart(r) || !first && idPart(r)) {
			return span{}, syntaxError("invalid group name")
		}
		p.i = next
	}
}

// nameRune decodes the group name code point at s[i], which can be a \u
// escape. It returns a negative next offset at the end of s or for an invalid
// escape.
func nameRune(s string, i int) (cp rune, end int) {
	if i >= len(s) {
		return 0, -1
	}
	if s[i] != '\\' {
		r, size := utf8.DecodeRuneInString(s[i:])
		return r, i + size
	}
	if i+1 >= len(s) || s[i+1] != 'u' {
		return 0, -1
	}
	if i+2 < len(s) && s[i+2] == '{' {
		v, end := hexValue(s, i+3, len(s))
		if end == i+3 || end >= len(s) || s[end] != '}' || v > unicode.MaxRune {
			return 0, -1
		}
		return rune(v), end + 1
	}
	v, end := hexValue(s, i+2, i+6)
	if end != i+6 {
		return 0, -1
	}
	if utf16.IsSurrogate(rune(v)) && v < 0xdc00 && strings.HasPrefix(s[end:], `\u`) {
		if low, lowEnd := hexValue(s, end+2, end+6); lowEnd == end+6 && low >= 0xdc00 && low <= 0xdfff {
			return utf16.DecodeRune(rune(v), rune(low)), lowEnd
		}
	}
	return rune(v), end
}

// hexDigit reports whether c is an ASCII hexadecimal digit.
func hexDigit(c byte) bool { return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'f' }

// hexValue reads hex digits in s[i:limit]. It returns the value, capped
// above unicode.MaxRune, and the offset after the last digit.
func hexValue(s string, i, limit int) (value, end int) {
	v := 0
	for ; i < limit && i < len(s) && hexDigit(s[i]); i++ {
		d := int(s[i] - '0')
		if s[i] > '9' {
			d = int(s[i]|0x20-'a') + 10
		}
		v = min(v*16+d, unicode.MaxRune+1)
	}
	return v, i
}

// idStart reports whether r can start a group name: ID_Start, $, or _.
func idStart(r rune) bool {
	return r == '$' || r == '_' || unicodeIDStart(r)
}

// idPart reports whether r can continue a group name: ID_Continue, $, ZWNJ,
// or ZWJ.
func idPart(r rune) bool {
	return r == '$' || r == '\u200c' || r == '\u200d' || unicodeIDStart(r) ||
		unicode.In(r, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc, unicode.Other_ID_Continue) && !unicode.In(r, unicode.Pattern_Syntax, unicode.Pattern_White_Space)
}

// unicodeIDStart derives the ID_Start property as DerivedCoreProperties.txt
// defines it.
func unicodeIDStart(r rune) bool {
	return unicode.In(r, unicode.L, unicode.Nl, unicode.Other_ID_Start) && !unicode.In(r, unicode.Pattern_Syntax, unicode.Pattern_White_Space)
}

// declare adds a group name. Two groups can have the same name only when they
// are in different alternatives of a disjunction, so that at most one of them
// can participate in a match.
func (p *parser) declare(name span) error {
	// After each accepted name, every earlier group with the same name is
	// hidden, and it becomes visible again only together with the later
	// groups. So only the last group with the same name needs a check.
	if last := p.lastName(name); last >= 0 && p.visible(last) {
		return syntaxError("duplicate group name")
	}
	p.names.push(name)
	// A map key is a copy, so that the source string does not escape.
	switch {
	case p.byName != nil:
		p.byName[strings.Clone(p.nameKey(name))] = p.names.n - 1
	case p.names.n > 16:
		p.byName = make(map[string]int, 2*p.names.n)
		for i := range p.names.n {
			p.byName[strings.Clone(p.nameKey(*p.names.at(i)))] = i
		}
	}
	return nil
}

// visible reports whether the group name at index j is in the current
// alternative of each group that was open when it was declared.
func (p *parser) visible(j int) bool {
	// Find the last frame that opened at or before name j.
	low, high := 0, p.frames.n
	for high-low > 1 {
		mid := (low + high) / 2
		if p.frames.at(mid).nameStart <= j {
			low = mid
		} else {
			high = mid
		}
	}
	return j >= p.frames.at(low).altStart
}

// lastName returns the index of the last group with the same name, or -1.
func (p *parser) lastName(name span) int {
	if p.byName != nil {
		if i, ok := p.byName[p.nameKey(name)]; ok {
			return i
		}
		return -1
	}
	for i := p.names.n - 1; i >= 0; i-- {
		if nameEqual(p.src, *p.names.at(i), name) {
			return i
		}
	}
	return -1
}

// nameKey returns the decoded name.
func (p *parser) nameKey(name span) string {
	raw := p.src[name.start:name.end]
	if !strings.Contains(raw, `\`) {
		return raw
	}
	var b strings.Builder
	for i := name.start; i < name.end; {
		var r rune
		r, i = nameRune(p.src, i)
		b.WriteRune(r)
	}
	return b.String()
}

func nameEqual(s string, a, b span) bool {
	if !strings.Contains(s[a.start:a.end], `\`) && !strings.Contains(s[b.start:b.end], `\`) {
		return s[a.start:a.end] == s[b.start:b.end]
	}
	i, j := a.start, b.start
	for i < a.end && j < b.end {
		var x, y rune
		x, i = nameRune(s, i)
		y, j = nameRune(s, j)
		if x != y {
			return false
		}
	}
	return i == a.end && j == b.end
}

// quantifier reads an optional quantifier after an atom or assertion.
func (p *parser) quantifier(quantifiable bool) error {
	low, high := 0, -1 // The counts for the backtracking engine.
	switch p.peek(0) {
	case '*', '+', '?':
		if !quantifiable {
			return syntaxError("nothing to repeat")
		}
		p.i++
		p.write(p.src[p.i-1 : p.i])
		switch p.src[p.i-1] {
		case '+':
			low = 1
		case '?':
			high = 1
		}
	case '{':
		lowStart := p.i + 1
		lowEnd := skipDigits(p.src, lowStart)
		highText, hasComma, end := p.src[lowStart:lowEnd], false, lowEnd
		if end < len(p.src) && p.src[end] == ',' {
			hasComma = true
			end = skipDigits(p.src, end+1)
			highText = p.src[lowEnd+1 : end]
		}
		if lowEnd == lowStart || end >= len(p.src) || p.src[end] != '}' {
			return syntaxError("incomplete quantifier")
		}
		lowText := p.src[lowStart:lowEnd]
		if highText != "" && decimalLess(highText, lowText) {
			return syntaxError("numbers out of order in {} quantifier")
		}
		if !quantifiable {
			return syntaxError("nothing to repeat")
		}
		p.i = end + 1
		if p.out != nil {
			n, m := number(lowText, 1001), number(highText, 1001)
			switch {
			case n > 1000 || m > 1000:
				p.unsupported = true // Go regexp allows counts up to 1000.
			case !hasComma:
				fmt.Fprintf(p.out, "{%d}", n)
			case highText == "":
				fmt.Fprintf(p.out, "{%d,}", n)
			default:
				fmt.Fprintf(p.out, "{%d,%d}", n, m)
			}
		}
		// A count above 2^31-1 needs more steps than the limit allows.
		low = number(lowText, math.MaxInt32)
		switch {
		case !hasComma:
			high = low
		case highText != "":
			high = number(highText, math.MaxInt32)
		}
	default:
		return nil
	}
	greedy := true
	if p.peek(0) == '?' {
		p.i++
		p.write("?")
		greedy = false
	}
	if p.b != nil {
		p.b.quantify(low, high, greedy)
	}
	if c := p.peek(0); c == '*' || c == '+' || c == '?' || c == '{' {
		return syntaxError("nothing to repeat")
	}
	return nil
}

// skipDigits returns the offset after the ASCII digits at s[i:].
func skipDigits(s string, i int) int {
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		i++
	}
	return i
}

// decimalLess compares two digit strings by value.
func decimalLess(a, b string) bool {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// number returns the value of a digit string, capped at limit.
func number(s string, limit int) int {
	n := 0
	for i := range len(s) {
		n = min(n*10+int(s[i]-'0'), limit)
	}
	return n
}

// escape reads an escape after the backslash. It returns a set, or one code
// point when isSet is false. With out set, set is an RE2 class body inside a
// class or a complete RE2 expression outside one.
func (p *parser) escape(inClass bool) (isSet bool, set string, cp rune, err error) {
	if p.i >= len(p.src) {
		return false, "", 0, syntaxError(`\ at end of pattern`)
	}
	c := p.src[p.i]
	p.i++
	switch c {
	case 'd', 'D', 'w', 'W':
		return true, p.src[p.i-2 : p.i], 0, nil
	case 's':
		if inClass {
			return true, space, 0, nil
		}
		return true, "[" + space + "]", 0, nil
	case 'S':
		if inClass {
			return true, otherSpace, 0, nil
		}
		return true, notSpace, 0, nil
	case 'f':
		return false, "", '\f', nil
	case 'n':
		return false, "", '\n', nil
	case 'r':
		return false, "", '\r', nil
	case 't':
		return false, "", '\t', nil
	case 'v':
		return false, "", '\v', nil
	case 'b':
		if inClass {
			return false, "", '\b', nil
		}
	case '-':
		if inClass {
			return false, "", '-', nil
		}
	case 'c':
		if l := p.peek(0); l >= 'a' && l <= 'z' || l >= 'A' && l <= 'Z' {
			p.i++
			return false, "", l % 32, nil
		}
	case '0':
		if d := p.peek(0); d < '0' || d > '9' {
			return false, "", 0, nil
		}
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if !inClass {
			start := p.i - 1
			p.i = skipDigits(p.src, p.i)
			// A pattern has fewer groups than bytes, so the cap keeps the
			// comparison with the group count exact.
			group := number(p.src[start:p.i], len(p.src))
			p.backref = max(p.backref, group)
			p.unsupported = true // RE2 has no backreferences.
			p.ref = true
			if p.b != nil {
				p.b.backref(group, "", p.flags())
			}
			return false, "", 0, nil
		}
	case 'k':
		if !inClass {
			name, err := p.groupName()
			if err != nil {
				return false, "", 0, err
			}
			if p.lastName(name) < 0 {
				p.refs.push(name)
			}
			p.unsupported = true // RE2 has no backreferences.
			p.ref = true
			if p.b != nil {
				p.b.backref(0, p.nameKey(name), p.flags())
			}
			return false, "", 0, nil
		}
	case 'x':
		if v, end := hexValue(p.src, p.i, p.i+2); end == p.i+2 {
			p.i = end
			return false, "", rune(v), nil
		}
	case 'u':
		return p.unicodeEscape()
	case 'p', 'P':
		return p.property(c == 'P', inClass)
	case '^', '$', '\\', '.', '*', '+', '?', '(', ')', '[', ']', '{', '}', '|', '/':
		return false, "", rune(c), nil
	}
	return false, "", 0, syntaxError("invalid escape")
}

// unicodeEscape reads \u{...}, \uHHHH, or a surrogate pair of \uHHHH escapes
// after the u.
func (p *parser) unicodeEscape() (isSet bool, set string, cp rune, err error) {
	if p.peek(0) == '{' {
		v, end := hexValue(p.src, p.i+1, len(p.src))
		if end == p.i+1 || end >= len(p.src) || p.src[end] != '}' || v > unicode.MaxRune {
			return false, "", 0, syntaxError(`invalid \u{...} escape`)
		}
		p.i = end + 1
		return scalar(rune(v))
	}
	v, end := hexValue(p.src, p.i, p.i+4)
	if end != p.i+4 {
		return false, "", 0, syntaxError(`invalid \u escape`)
	}
	p.i = end
	if utf16.IsSurrogate(rune(v)) && v < 0xdc00 && strings.HasPrefix(p.src[p.i:], `\u`) {
		if low, lowEnd := hexValue(p.src, p.i+2, p.i+6); lowEnd == p.i+6 && low >= 0xdc00 && low <= 0xdfff {
			p.i = lowEnd
			return false, "", utf16.DecodeRune(rune(v), rune(low)), nil
		}
	}
	return scalar(rune(v))
}

// scalar returns one code point. A lone surrogate is valid ECMA-262. Instance
// strings never hold one, and an RE2 surrogate never matches valid UTF-8, so
// the translation keeps it.
func scalar(v rune) (isSet bool, set string, cp rune, err error) {
	return false, "", v, nil
}

// property reads the {...} of \p{...} or \P{...}: a general category, a script
// or script extension, or a binary property of ECMA-262 table 68.
func (p *parser) property(negate, inClass bool) (isSet bool, set string, cp rune, err error) {
	if p.peek(0) != '{' {
		return false, "", 0, syntaxError(`invalid \p escape`)
	}
	start := p.i + 1
	end := strings.IndexByte(p.src[start:], '}')
	if end < 0 {
		return false, "", 0, syntaxError(`invalid \p escape`)
	}
	end += start
	p.i = end + 1
	body := p.src[start:end]
	// The name and the value are ASCII words. Only the value can hold digits.
	name, value, hasValue := strings.Cut(body, "=")
	if hasValue && !(propertyWord(name, false) && propertyWord(value, true)) || !hasValue && !propertyWord(body, true) {
		return false, "", 0, syntaxError(`invalid \p escape`)
	}
	// Go regexp knows each general category, and each script with code
	// points, by name. Named is "-" for another script value.
	named := ""
	if hasValue {
		switch property := nonbinaryProperty(name); property {
		case "General_Category":
			named = generalCategory(value)
		case "Script", "Script_Extensions":
			if script := scriptName(value); script == "" {
				break
			} else if property == "Script" && unicode.Scripts[script] != nil {
				named = script
			} else {
				named = "-"
			}
		}
		if named == "" {
			return false, "", 0, syntaxError(`invalid \p escape`)
		}
	} else if named = generalCategory(body); named == "" && binaryProperty(body) == "" {
		return false, "", 0, syntaxError(`invalid \p escape`)
	}
	if p.out == nil {
		return true, "", 0, nil
	}
	// With the i flag, ECMA-262 folds the complement of the set. Go regexp
	// complements the folded set, and it has no fold table for LC. The
	// translation lists the code points in these cases, and Go folds the list.
	fold := p.flags()&flagIgnoreCase != 0
	if named != "" && named != "-" && !(fold && (negate || named == "LC")) {
		if negate {
			return true, `\P{` + named + `}`, 0, nil
		}
		return true, `\p{` + named + `}`, 0, nil
	}
	points := propertySet(body)
	// RE2 has no way to subtract a set inside a class.
	if negate && (inClass || fold) {
		points, negate = points.complement(), false
	}
	return true, points.re2(negate, inClass), 0, nil
}

// propertyWord reports whether s is a nonempty word of ASCII letters and
// _, and also digits when digits is true.
func propertyWord(s string, digits bool) bool {
	for i := range len(s) {
		c := s[i]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_' || digits && '0' <= c && c <= '9') {
			return false
		}
	}
	return s != ""
}

func (p *parser) class() error {
	p.i++
	negate := p.peek(0) == '^'
	if negate {
		p.i++
	}
	// An empty class matches nothing, and an empty negated class matches any
	// code point.
	empty := `[^\x{0}-\x{10ffff}]`
	if negate {
		empty = `[\x{0}-\x{10ffff}]`
	}
	if p.peek(0) == ']' {
		p.i++
		p.write(empty)
		return nil
	}
	// The class opens before its first item, because an item can have no code
	// points, as in [\P{Any}].
	opened := false
	for {
		if p.i >= len(p.src) {
			return syntaxError("missing ]")
		}
		if p.src[p.i] == ']' {
			p.i++
			if opened {
				p.write("]")
			} else {
				p.write(empty)
			}
			return nil
		}
		isSet, set, low, err := p.classAtom()
		if err != nil {
			return err
		}
		isRange, high := false, low
		if p.peek(0) == '-' && p.peek(1) != ']' && p.peek(1) != -1 {
			p.i++
			var highSet bool
			highSet, _, high, err = p.classAtom()
			if err != nil {
				return err
			}
			if isSet || highSet || high < low {
				return syntaxError("invalid class range")
			}
			isRange = true
		}
		if p.out == nil || isSet && set == "" {
			continue
		}
		if !opened {
			opened = true
			if negate {
				p.write("[^")
			} else {
				p.write("[")
			}
		}
		switch {
		case isSet:
			p.write(set)
		case isRange:
			fmt.Fprintf(p.out, `\x{%x}-\x{%x}`, low, high)
		default:
			fmt.Fprintf(p.out, `\x{%x}`, low)
		}
	}
}

func (p *parser) classAtom() (isSet bool, set string, cp rune, err error) {
	if p.src[p.i] != '\\' {
		r, size := utf8.DecodeRuneInString(p.src[p.i:])
		p.i += size
		return false, "", r, nil
	}
	p.i++
	return p.escape(true)
}

func (p *parser) literal(c rune) {
	if p.out == nil {
		return
	}
	if c < 0x80 && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
		p.out.WriteRune(c)
		return
	}
	fmt.Fprintf(p.out, `\x{%x}`, c)
}
