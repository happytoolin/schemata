package velo

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// compileECMA compiles a JSON Schema pattern. JSON Schema patterns use the
// ECMA-262 dialect with the u flag. compileECMA translates each construct to an
// RE2 form with the same meaning, and returns an error for a construct that is
// not valid ECMA-262 or that RE2 cannot express, such as a lookaround or a
// backreference.
func compileECMA(pattern string) (*regexp.Regexp, error) {
	var out strings.Builder
	p := ecmaParser{src: pattern, out: &out}
	if err := p.parse(); err != nil {
		return nil, err
	}
	if p.unsupported != "" {
		return nil, errors.New(p.unsupported)
	}
	return regexp.Compile(out.String())
}

// formatRegex reports whether s is a valid ECMA-262 pattern with the u flag.
// It checks only the syntax and the early errors, so every construct is valid,
// including the constructs that compileECMA cannot translate.
func formatRegex(s string) bool {
	p := ecmaParser{src: s}
	return p.parse() == nil
}

// ecmaError is a syntax error. A constant message needs no allocation.
type ecmaError string

func (e ecmaError) Error() string { return string(e) }

// ecmaSpan is a group name in the source, as byte offsets. The name can hold
// \u escapes.
type ecmaSpan struct{ start, end int }

// ecmaFrame is an open group.
type ecmaFrame struct {
	lookaround bool
	nameStart  int // The number of names when the group opened.
	altStart   int // The number of names when the current alternative started.
}

// ecmaParser reads the Pattern grammar of ECMA-262 2025 with the u flag. It
// reads the source left to right with an explicit group stack, so the work is
// linear in the pattern length for any nesting depth.
type ecmaParser struct {
	src string
	i   int
	// out receives the RE2 translation. With out nil, the parser checks only
	// the syntax.
	out *strings.Builder
	// unsupported is the first valid construct that RE2 cannot express. It is
	// set only when out is not nil.
	unsupported string

	groups  int                  // Capturing groups.
	backref int                  // The largest decimal escape, such as 2 for \2.
	frames  ecmaStack[ecmaFrame] // Open groups. The first frame is the pattern.
	names   ecmaStack[ecmaSpan]  // Group names in source order.
	refs    ecmaStack[ecmaSpan]  // \k names that no earlier group declares.
	// byName maps each decoded group name to its last index in names. It is
	// built only for patterns with many group names.
	byName map[string]int
}

// ecmaStack holds its first entries in place, so that a typical pattern
// needs no allocation. A slice in the struct must not point into the struct
// itself, because that moves the parser to the heap.
type ecmaStack[T any] struct {
	n     int
	first [8]T
	more  []T
}

func (s *ecmaStack[T]) push(v T) {
	if s.n < len(s.first) {
		s.first[s.n] = v
	} else {
		s.more = append(s.more[:s.n-len(s.first)], v)
	}
	s.n++
}

func (s *ecmaStack[T]) at(i int) *T {
	if i < len(s.first) {
		return &s.first[i]
	}
	return &s.more[i-len(s.first)]
}

// ECMA-262 WhiteSpace and LineTerminator code points, which \s matches.
const (
	ecmaSpace    = `\t\n\x{b}\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`
	ecmaNotSpace = "[^" + ecmaSpace + "]"
)

const ecmaUnsupportedGroup = "lookaround assertions and group modifiers are not supported"

func (p *ecmaParser) peek(offset int) rune {
	if p.i+offset < len(p.src) {
		return rune(p.src[p.i+offset])
	}
	return -1
}

func (p *ecmaParser) write(s string) {
	if p.out != nil {
		p.out.WriteString(s)
	}
}

func (p *ecmaParser) unsupport(message string) {
	if p.out != nil && p.unsupported == "" {
		p.unsupported = message
	}
}

func (p *ecmaParser) parse() error {
	p.frames.push(ecmaFrame{})
	for p.i < len(p.src) {
		c := p.src[p.i]
		quantifiable := true
		switch c {
		case '|':
			p.i++
			p.frames.at(p.frames.n - 1).altStart = p.names.n
			p.write("|")
			continue
		case '(':
			if err := p.group(); err != nil {
				return err
			}
			continue
		case ')':
			if p.frames.n == 1 {
				return ecmaError("unmatched )")
			}
			p.i++
			quantifiable = !p.frames.at(p.frames.n - 1).lookaround
			p.frames.n--
			p.write(")")
		case '^', '$':
			p.i++
			p.write(p.src[p.i-1 : p.i])
			quantifiable = false
		case '\\':
			if b := p.peek(1); b == 'b' || b == 'B' {
				p.i += 2
				p.write(p.src[p.i-2 : p.i])
				quantifiable = false
				break
			}
			p.i++
			isSet, set, cp, err := p.escape(false)
			if err != nil {
				return err
			}
			if isSet {
				p.write(set)
			} else {
				p.literal(cp)
			}
		case '[':
			if err := p.class(); err != nil {
				return err
			}
		case '.':
			p.i++
			p.write(`[^\n\r\x{2028}\x{2029}]`)
		case '*', '+', '?', '{':
			return ecmaError("nothing to repeat")
		case '}', ']':
			return ecmaError("lone ] or }")
		default:
			r, size := utf8.DecodeRuneInString(p.src[p.i:])
			p.i += size
			p.literal(r)
		}
		if err := p.quantifier(quantifiable); err != nil {
			return err
		}
	}
	if p.frames.n > 1 {
		return ecmaError("missing )")
	}
	if p.backref > p.groups {
		return ecmaError("backreference to a missing group")
	}
	for i := range p.refs.n {
		if p.lastName(*p.refs.at(i)) < 0 {
			return ecmaError("backreference to a missing group name")
		}
	}
	return nil
}

// group reads the start of a group after the "(" and opens its frame.
func (p *ecmaParser) group() error {
	p.i++
	lookaround := false
	switch {
	case p.peek(0) != '?':
		p.groups++
		p.write("(?:")
	case p.peek(1) == ':':
		p.i += 2
		p.write("(?:")
	case p.peek(1) == '=' || p.peek(1) == '!':
		p.i += 2
		lookaround = true
		p.unsupport(ecmaUnsupportedGroup)
	case p.peek(1) == '<' && (p.peek(2) == '=' || p.peek(2) == '!'):
		p.i += 3
		lookaround = true
		p.unsupport(ecmaUnsupportedGroup)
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
	default:
		p.i++
		if err := p.modifiers(); err != nil {
			return err
		}
		p.unsupport(ecmaUnsupportedGroup)
	}
	if p.frames.n > 1000 {
		p.unsupport("groups nest deeper than 1000")
	}
	p.frames.push(ecmaFrame{lookaround: lookaround, nameStart: p.names.n, altStart: p.names.n})
	return nil
}

// modifiers reads the flags of a modifier group, such as "i-m:" in "(?i-m:a)".
// Each of i, m, and s can occur once. At least one flag is required.
func (p *ecmaParser) modifiers() error {
	var seen [2]byte
	list := 0
	for {
		c := p.peek(0)
		switch c {
		case 'i', 'm', 's':
			bit := byte(1) << strings.IndexByte("ims", byte(c))
			if (seen[0]|seen[1])&bit != 0 {
				return ecmaError("repeated modifier")
			}
			seen[list] |= bit
		case '-':
			if list == 1 {
				return ecmaError("invalid group")
			}
			list = 1
		case ':':
			if seen[0]|seen[1] == 0 {
				return ecmaError("invalid group")
			}
			p.i++
			return nil
		default:
			return ecmaError("invalid group")
		}
		p.i++
	}
}

// groupName reads "<name>" at p.i.
func (p *ecmaParser) groupName() (ecmaSpan, error) {
	if p.peek(0) != '<' {
		return ecmaSpan{}, ecmaError("invalid group name")
	}
	p.i++
	start := p.i
	for first := true; ; first = false {
		if p.i < len(p.src) && p.src[p.i] == '>' && !first {
			p.i++
			return ecmaSpan{start, p.i - 1}, nil
		}
		r, next := ecmaNameRune(p.src, p.i)
		if next < 0 || !(first && ecmaIDStart(r) || !first && ecmaIDPart(r)) {
			return ecmaSpan{}, ecmaError("invalid group name")
		}
		p.i = next
	}
}

// ecmaNameRune decodes the group name code point at s[i], which can be a \u
// escape. It returns a negative next offset at the end of s or for an invalid
// escape.
func ecmaNameRune(s string, i int) (rune, int) {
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
		v, end := ecmaHexValue(s, i+3, len(s))
		if end == i+3 || end >= len(s) || s[end] != '}' || v > unicode.MaxRune {
			return 0, -1
		}
		return rune(v), end + 1
	}
	v, end := ecmaHexValue(s, i+2, i+6)
	if end != i+6 {
		return 0, -1
	}
	if utf16.IsSurrogate(rune(v)) && v < 0xdc00 && strings.HasPrefix(s[end:], `\u`) {
		if low, lowEnd := ecmaHexValue(s, end+2, end+6); lowEnd == end+6 && low >= 0xdc00 && low <= 0xdfff {
			return utf16.DecodeRune(rune(v), rune(low)), lowEnd
		}
	}
	return rune(v), end
}

// ecmaHexValue reads hex digits in s[i:limit]. It returns the value, capped
// above unicode.MaxRune, and the offset after the last digit.
func ecmaHexValue(s string, i, limit int) (int, int) {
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

// ecmaIDStart reports whether r can start a group name: ID_Start, $, or _.
func ecmaIDStart(r rune) bool {
	return r == '$' || r == '_' || unicodeIDStart(r)
}

// ecmaIDPart reports whether r can continue a group name: ID_Continue, $, ZWNJ,
// or ZWJ.
func ecmaIDPart(r rune) bool {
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
func (p *ecmaParser) declare(name ecmaSpan) error {
	// After each accepted name, every earlier group with the same name is
	// hidden, and it becomes visible again only together with the later
	// groups. So only the last group with the same name needs a check.
	if last := p.lastName(name); last >= 0 && p.visible(last) {
		return ecmaError("duplicate group name")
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
func (p *ecmaParser) visible(j int) bool {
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
func (p *ecmaParser) lastName(name ecmaSpan) int {
	if p.byName != nil {
		if i, ok := p.byName[p.nameKey(name)]; ok {
			return i
		}
		return -1
	}
	for i := p.names.n - 1; i >= 0; i-- {
		if ecmaNameEqual(p.src, *p.names.at(i), name) {
			return i
		}
	}
	return -1
}

// nameKey returns the decoded name.
func (p *ecmaParser) nameKey(name ecmaSpan) string {
	raw := p.src[name.start:name.end]
	if !strings.Contains(raw, `\`) {
		return raw
	}
	var b strings.Builder
	for i := name.start; i < name.end; {
		var r rune
		r, i = ecmaNameRune(p.src, i)
		b.WriteRune(r)
	}
	return b.String()
}

func ecmaNameEqual(s string, a, b ecmaSpan) bool {
	if !strings.Contains(s[a.start:a.end], `\`) && !strings.Contains(s[b.start:b.end], `\`) {
		return s[a.start:a.end] == s[b.start:b.end]
	}
	i, j := a.start, b.start
	for i < a.end && j < b.end {
		var x, y rune
		x, i = ecmaNameRune(s, i)
		y, j = ecmaNameRune(s, j)
		if x != y {
			return false
		}
	}
	return i == a.end && j == b.end
}

// quantifier reads an optional quantifier after an atom or assertion.
func (p *ecmaParser) quantifier(quantifiable bool) error {
	switch p.peek(0) {
	case '*', '+', '?':
		if !quantifiable {
			return ecmaError("nothing to repeat")
		}
		p.i++
		p.write(p.src[p.i-1 : p.i])
	case '{':
		lowStart := p.i + 1
		lowEnd := ecmaDigits(p.src, lowStart)
		high, hasComma, end := p.src[lowStart:lowEnd], false, lowEnd
		if end < len(p.src) && p.src[end] == ',' {
			hasComma = true
			end = ecmaDigits(p.src, end+1)
			high = p.src[lowEnd+1 : end]
		}
		if lowEnd == lowStart || end >= len(p.src) || p.src[end] != '}' {
			return ecmaError("incomplete quantifier")
		}
		low := p.src[lowStart:lowEnd]
		if high != "" && ecmaDecimalLess(high, low) {
			return ecmaError("numbers out of order in {} quantifier")
		}
		if !quantifiable {
			return ecmaError("nothing to repeat")
		}
		p.i = end + 1
		if p.out != nil {
			n, m := ecmaNumber(low, 1001), ecmaNumber(high, 1001)
			switch {
			case n > 1000 || m > 1000:
				p.unsupport(fmt.Sprintf("quantifier {%s} exceeds 1000", p.src[lowStart:end]))
			case !hasComma:
				fmt.Fprintf(p.out, "{%d}", n)
			case high == "":
				fmt.Fprintf(p.out, "{%d,}", n)
			default:
				fmt.Fprintf(p.out, "{%d,%d}", n, m)
			}
		}
	default:
		return nil
	}
	if p.peek(0) == '?' {
		p.i++
		p.write("?")
	}
	if c := p.peek(0); c == '*' || c == '+' || c == '?' || c == '{' {
		return ecmaError("nothing to repeat")
	}
	return nil
}

// ecmaDigits returns the offset after the ASCII digits at s[i:].
func ecmaDigits(s string, i int) int {
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		i++
	}
	return i
}

// ecmaDecimalLess compares two digit strings by value.
func ecmaDecimalLess(a, b string) bool {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// ecmaNumber returns the value of a digit string, capped at limit.
func ecmaNumber(s string, limit int) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = min(n*10+int(s[i]-'0'), limit)
	}
	return n
}

// escape reads an escape after the backslash. It returns a set, or one code
// point when isSet is false. With out set, set is an RE2 class body inside a
// class or a complete RE2 expression outside one.
func (p *ecmaParser) escape(inClass bool) (isSet bool, set string, cp rune, err error) {
	if p.i >= len(p.src) {
		return false, "", 0, ecmaError(`\ at end of pattern`)
	}
	c := p.src[p.i]
	p.i++
	switch c {
	case 'd', 'D', 'w', 'W':
		return true, p.src[p.i-2 : p.i], 0, nil
	case 's':
		if inClass {
			return true, ecmaSpace, 0, nil
		}
		return true, "[" + ecmaSpace + "]", 0, nil
	case 'S':
		if inClass {
			p.unsupport(`\S in a class is not supported`)
		}
		return true, ecmaNotSpace, 0, nil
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
			p.i = ecmaDigits(p.src, p.i)
			// A pattern has fewer groups than bytes, so the cap keeps the
			// comparison with the group count exact.
			p.backref = max(p.backref, ecmaNumber(p.src[start:p.i], len(p.src)))
			p.unsupport("backreferences are not supported")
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
			p.unsupport("backreferences are not supported")
			return false, "", 0, nil
		}
	case 'x':
		if v, end := ecmaHexValue(p.src, p.i, p.i+2); end == p.i+2 {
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
	return false, "", 0, ecmaError("invalid escape")
}

// unicodeEscape reads \u{...}, \uHHHH, or a surrogate pair of \uHHHH escapes
// after the u.
func (p *ecmaParser) unicodeEscape() (bool, string, rune, error) {
	if p.peek(0) == '{' {
		v, end := ecmaHexValue(p.src, p.i+1, len(p.src))
		if end == p.i+1 || end >= len(p.src) || p.src[end] != '}' || v > unicode.MaxRune {
			return false, "", 0, ecmaError(`invalid \u{...} escape`)
		}
		p.i = end + 1
		return p.scalar(rune(v))
	}
	v, end := ecmaHexValue(p.src, p.i, p.i+4)
	if end != p.i+4 {
		return false, "", 0, ecmaError(`invalid \u escape`)
	}
	p.i = end
	if utf16.IsSurrogate(rune(v)) && v < 0xdc00 && strings.HasPrefix(p.src[p.i:], `\u`) {
		if low, lowEnd := ecmaHexValue(p.src, p.i+2, p.i+6); lowEnd == p.i+6 && low >= 0xdc00 && low <= 0xdfff {
			p.i = lowEnd
			return false, "", utf16.DecodeRune(rune(v), rune(low)), nil
		}
	}
	return p.scalar(rune(v))
}

// scalar returns one code point. A lone surrogate is valid ECMA-262, but
// instance strings never hold one, and RE2 cannot match one.
func (p *ecmaParser) scalar(v rune) (bool, string, rune, error) {
	if utf16.IsSurrogate(v) {
		p.unsupport("lone surrogate escape")
	}
	return false, "", v, nil
}

// property reads the {...} of \p{...} or \P{...}: a general category, a script
// or script extension, or a binary property of ECMA-262 table 68. The
// translation supports a general category, a script, Any, and ASCII.
func (p *ecmaParser) property(negate, inClass bool) (bool, string, rune, error) {
	if p.peek(0) != '{' {
		return false, "", 0, ecmaError(`invalid \p escape`)
	}
	start := p.i + 1
	end := strings.IndexByte(p.src[start:], '}')
	if end < 0 {
		return false, "", 0, ecmaError(`invalid \p escape`)
	}
	end += start
	p.i = end + 1
	body := p.src[start:end]
	// The name and the value are ASCII words. Only the value can hold digits.
	name, value, hasValue := strings.Cut(body, "=")
	if hasValue && !(ecmaPropertyWord(name, false) && ecmaPropertyWord(value, true)) || !hasValue && !ecmaPropertyWord(body, true) {
		return false, "", 0, ecmaError(`invalid \p escape`)
	}
	category, script := "", ""
	if hasValue {
		switch ecmaNonbinaryProperty(name) {
		case "General_Category":
			category = ecmaGeneralCategory(value)
		case "Script":
			script = ecmaScript(value)
		case "Script_Extensions":
			if ecmaScript(value) != "" {
				p.unsupport(`unsupported property \p{` + body + `}`)
				return true, "", 0, nil
			}
		}
		if category == "" && script == "" {
			return false, "", 0, ecmaError(`invalid \p escape`)
		}
	} else if category = ecmaGeneralCategory(body); category == "" && ecmaBinaryProperty(body) == "" {
		return false, "", 0, ecmaError(`invalid \p escape`)
	}
	if p.out == nil {
		return true, "", 0, nil
	}
	set := ""
	switch {
	case category != "":
		set = `\p{` + category + `}`
	case script != "" && unicode.Scripts[script] != nil:
		set = `\p{` + script + `}`
	case body == "Any":
		set = `\x{0}-\x{10ffff}`
	case body == "ASCII":
		set = `\x{0}-\x{7f}`
	default:
		p.unsupport(`unsupported property \p{` + body + `}`)
		return true, "", 0, nil
	}
	if strings.HasPrefix(set, `\p`) {
		if negate {
			set = `\P` + set[2:]
		}
		return true, set, 0, nil
	}
	// Any and ASCII are ranges. RE2 has no way to subtract a range inside a class.
	switch {
	case inClass && negate:
		p.unsupport(`unsupported \P{` + body + `} in a class`)
		return true, "", 0, nil
	case inClass:
		return true, set, 0, nil
	case negate:
		return true, "[^" + set + "]", 0, nil
	}
	return true, "[" + set + "]", 0, nil
}

// ecmaPropertyWord reports whether s is a nonempty word of ASCII letters and
// _, and also digits when digits is true.
func ecmaPropertyWord(s string, digits bool) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_' || digits && '0' <= c && c <= '9') {
			return false
		}
	}
	return s != ""
}

func (p *ecmaParser) class() error {
	p.i++
	negate := p.peek(0) == '^'
	if negate {
		p.i++
	}
	switch {
	case p.peek(0) == ']' && negate:
		p.i++
		p.write(`[\x{0}-\x{10ffff}]`)
		return nil
	case p.peek(0) == ']':
		p.i++
		p.write(`[^\x{0}-\x{10ffff}]`)
		return nil
	case negate:
		p.write("[^")
	default:
		p.write("[")
	}
	for {
		if p.i >= len(p.src) {
			return ecmaError("missing ]")
		}
		if p.src[p.i] == ']' {
			p.i++
			p.write("]")
			return nil
		}
		isSet, set, low, err := p.classAtom()
		if err != nil {
			return err
		}
		if p.peek(0) == '-' && p.peek(1) != ']' && p.peek(1) != -1 {
			p.i++
			highSet, _, high, err := p.classAtom()
			if err != nil {
				return err
			}
			if isSet || highSet || high < low {
				return ecmaError("invalid class range")
			}
			if p.out != nil {
				fmt.Fprintf(p.out, `\x{%x}-\x{%x}`, low, high)
			}
			continue
		}
		switch {
		case isSet:
			p.write(set)
		case p.out != nil:
			fmt.Fprintf(p.out, `\x{%x}`, low)
		}
	}
}

func (p *ecmaParser) classAtom() (bool, string, rune, error) {
	if p.src[p.i] != '\\' {
		r, size := utf8.DecodeRuneInString(p.src[p.i:])
		p.i += size
		return false, "", r, nil
	}
	p.i++
	return p.escape(true)
}

func (p *ecmaParser) literal(c rune) {
	if p.out == nil {
		return
	}
	if c < 0x80 && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
		p.out.WriteRune(c)
		return
	}
	fmt.Fprintf(p.out, `\x{%x}`, c)
}
