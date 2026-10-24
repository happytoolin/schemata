package velo

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

// compileECMA compiles a JSON Schema pattern. JSON Schema patterns use the
// ECMA-262 dialect with the u flag. compileECMA translates each construct to an
// RE2 form with the same meaning, and returns an error for a construct that is
// not valid ECMA-262 or that RE2 cannot express, such as a lookaround or a
// backreference.
func compileECMA(pattern string) (*regexp.Regexp, error) {
	t := ecmaTranslator{src: []rune(pattern)}
	if err := t.disjunction(0); err != nil {
		return nil, err
	}
	if t.i < len(t.src) {
		return nil, errors.New("unmatched )")
	}
	return regexp.Compile(t.out.String())
}

type ecmaTranslator struct {
	src   []rune
	i     int
	out   strings.Builder
	names map[string]bool
}

// ECMA-262 WhiteSpace and LineTerminator code points, which \s matches.
const ecmaSpace = `\t\n\x{b}\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

func (t *ecmaTranslator) peek(offset int) rune {
	if t.i+offset < len(t.src) {
		return t.src[t.i+offset]
	}
	return -1
}

func (t *ecmaTranslator) disjunction(depth int) error {
	for {
		if err := t.alternative(depth); err != nil {
			return err
		}
		if t.peek(0) != '|' {
			return nil
		}
		t.out.WriteByte('|')
		t.i++
	}
}

func (t *ecmaTranslator) alternative(depth int) error {
	for t.i < len(t.src) {
		c := t.src[t.i]
		switch {
		case c == '|' || c == ')' && depth > 0:
			return nil
		case c == '^' || c == '$' || c == '\\' && (t.peek(1) == 'b' || t.peek(1) == 'B'):
			if c == '\\' {
				t.out.WriteByte('\\')
				c = t.peek(1)
				t.i++
			}
			t.out.WriteRune(c)
			t.i++
			if strings.ContainsRune("*+?{", t.peek(0)) {
				return errors.New("quantifier after an assertion")
			}
			continue
		}
		if err := t.atom(depth); err != nil {
			return err
		}
		if err := t.quantifier(); err != nil {
			return err
		}
	}
	return nil
}

func (t *ecmaTranslator) atom(depth int) error {
	c := t.src[t.i]
	switch c {
	case '.':
		t.out.WriteString(`[^\n\r\x{2028}\x{2029}]`)
		t.i++
	case '(':
		if depth >= 1000 {
			return errors.New("groups nest deeper than 1000")
		}
		t.i++
		if t.peek(0) == '?' {
			switch {
			case t.peek(1) == ':':
				t.i += 2
			case t.peek(1) == '<' && t.peek(2) != '=' && t.peek(2) != '!':
				end := t.i + 2
				for end < len(t.src) && t.src[end] != '>' {
					end++
				}
				name := string(t.src[t.i+2 : min(end, len(t.src))])
				if end == len(t.src) || !ecmaGroupName(name) || t.names[name] {
					return fmt.Errorf("invalid group name %q", name)
				}
				if t.names == nil {
					t.names = map[string]bool{}
				}
				t.names[name] = true
				t.i = end + 1
			default:
				return errors.New("lookaround assertions and group modifiers are not supported")
			}
		}
		// Captures do not change whether a pattern matches.
		t.out.WriteString("(?:")
		if err := t.disjunction(depth + 1); err != nil {
			return err
		}
		if t.peek(0) != ')' {
			return errors.New("missing )")
		}
		t.out.WriteByte(')')
		t.i++
	case '[':
		return t.class()
	case '\\':
		t.i++
		set, cp, err := t.escape(false)
		if err != nil {
			return err
		}
		if set != "" {
			t.out.WriteString(set)
		} else {
			writeLiteral(&t.out, cp)
		}
	case '*', '+', '?', '{', '}', ']', ')':
		return fmt.Errorf("unexpected %q", c)
	default:
		writeLiteral(&t.out, c)
		t.i++
	}
	return nil
}

func ecmaGroupName(name string) bool {
	for i, r := range name {
		if !(r == '_' || r == '$' || unicode.IsLetter(r) || i > 0 && (unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Pc, r))) {
			return false
		}
	}
	return name != ""
}

func (t *ecmaTranslator) quantifier() error {
	switch t.peek(0) {
	case '*', '+', '?':
		t.out.WriteRune(t.src[t.i])
		t.i++
	case '{':
		end := t.i + 1
		for end < len(t.src) && t.src[end] != '}' {
			end++
		}
		if end == len(t.src) {
			return errors.New("lone {")
		}
		body := string(t.src[t.i+1 : end])
		low, high, hasComma := strings.Cut(body, ",")
		n, err := strconv.Atoi(low)
		m := n
		if err == nil && hasComma {
			m = -1
			if high != "" {
				m, err = strconv.Atoi(high)
			}
		}
		if err != nil || strings.ContainsAny(body, "+- ") || n < 0 || m >= 0 && m < n {
			return fmt.Errorf("invalid quantifier {%s}", body)
		}
		if n > 1000 || m > 1000 {
			return fmt.Errorf("quantifier {%s} exceeds 1000", body)
		}
		switch {
		case !hasComma:
			fmt.Fprintf(&t.out, "{%d}", n)
		case m < 0:
			fmt.Fprintf(&t.out, "{%d,}", n)
		default:
			fmt.Fprintf(&t.out, "{%d,%d}", n, m)
		}
		t.i = end + 1
	default:
		return nil
	}
	if t.peek(0) == '?' {
		t.out.WriteByte('?')
		t.i++
	}
	if strings.ContainsRune("*+?{", t.peek(0)) {
		return errors.New("nothing to repeat")
	}
	return nil
}

// escape reads an escape after the backslash. It returns an RE2 set, or one
// code point when set is empty.
func (t *ecmaTranslator) escape(inClass bool) (set string, cp rune, err error) {
	c := t.peek(0)
	t.i++
	switch c {
	case 'd', 'D', 'w', 'W':
		return `\` + string(c), 0, nil
	case 's':
		if inClass {
			return ecmaSpace, 0, nil
		}
		return "[" + ecmaSpace + "]", 0, nil
	case 'S':
		if inClass {
			return "", 0, errors.New(`\S in a class is not supported`)
		}
		return "[^" + ecmaSpace + "]", 0, nil
	case 'f':
		return "", '\f', nil
	case 'n':
		return "", '\n', nil
	case 'r':
		return "", '\r', nil
	case 't':
		return "", '\t', nil
	case 'v':
		return "", '\v', nil
	case 'b':
		if inClass {
			return "", '\b', nil
		}
	case '-':
		if inClass {
			return "", '-', nil
		}
	case 'c':
		if l := t.peek(0); l >= 'a' && l <= 'z' || l >= 'A' && l <= 'Z' {
			t.i++
			return "", l % 32, nil
		}
	case '0':
		if d := t.peek(0); d < '0' || d > '9' {
			return "", 0, nil
		}
	case 'x':
		if v, ok := t.hex(2); ok {
			return "", v, nil
		}
	case 'u':
		return t.unicodeEscape()
	case 'p', 'P':
		return t.property(c == 'P', inClass)
	case '1', '2', '3', '4', '5', '6', '7', '8', '9', 'k':
		return "", 0, errors.New("backreferences are not supported")
	case '^', '$', '\\', '.', '*', '+', '?', '(', ')', '[', ']', '{', '}', '|', '/':
		return "", c, nil
	}
	return "", 0, fmt.Errorf(`invalid escape \%c`, c)
}

func (t *ecmaTranslator) hex(n int) (rune, bool) {
	if t.i+n > len(t.src) {
		return 0, false
	}
	v, err := strconv.ParseUint(string(t.src[t.i:t.i+n]), 16, 32)
	if err != nil || strings.ContainsAny(string(t.src[t.i:t.i+n]), "+-") {
		return 0, false
	}
	t.i += n
	return rune(v), true
}

func (t *ecmaTranslator) unicodeEscape() (string, rune, error) {
	if t.peek(0) == '{' {
		end := t.i + 1
		for end < len(t.src) && t.src[end] != '}' {
			end++
		}
		digits := string(t.src[t.i+1 : min(end, len(t.src))])
		v, err := strconv.ParseUint(digits, 16, 32)
		if end == len(t.src) || err != nil || strings.ContainsAny(digits, "+-") || v > unicode.MaxRune {
			return "", 0, errors.New(`invalid \u{...} escape`)
		}
		t.i = end + 1
		return t.scalar(rune(v))
	}
	v, ok := t.hex(4)
	if !ok {
		return "", 0, errors.New(`invalid \u escape`)
	}
	if utf16.IsSurrogate(v) && v < 0xdc00 && t.peek(0) == '\\' && t.peek(1) == 'u' {
		start := t.i
		t.i += 2
		if low, ok := t.hex(4); ok && low >= 0xdc00 && low <= 0xdfff {
			return "", utf16.DecodeRune(v, low), nil
		}
		t.i = start
	}
	return t.scalar(v)
}

// scalar rejects a lone surrogate. Instance strings never hold one, and RE2
// cannot match one.
func (t *ecmaTranslator) scalar(v rune) (string, rune, error) {
	if utf16.IsSurrogate(v) {
		return "", 0, errors.New("lone surrogate escape")
	}
	return "", v, nil
}

// ecmaCategories maps the ECMA-262 names of general categories to Go names.
var ecmaCategories = func() map[string]string {
	m := map[string]string{}
	for _, names := range []string{
		"C Other", "Cc Control cntrl", "Cf Format", "Cn Unassigned", "Co Private_Use", "Cs Surrogate",
		"L Letter", "LC Cased_Letter", "Ll Lowercase_Letter", "Lm Modifier_Letter", "Lo Other_Letter", "Lt Titlecase_Letter", "Lu Uppercase_Letter",
		"M Mark Combining_Mark", "Mc Spacing_Mark", "Me Enclosing_Mark", "Mn Nonspacing_Mark",
		"N Number", "Nd Decimal_Number digit", "Nl Letter_Number", "No Other_Number",
		"P Punctuation punct", "Pc Connector_Punctuation", "Pd Dash_Punctuation", "Pe Close_Punctuation", "Pf Final_Punctuation", "Pi Initial_Punctuation", "Po Other_Punctuation", "Ps Open_Punctuation",
		"S Symbol", "Sc Currency_Symbol", "Sk Modifier_Symbol", "Sm Math_Symbol", "So Other_Symbol",
		"Z Separator", "Zl Line_Separator", "Zp Paragraph_Separator", "Zs Space_Separator",
	} {
		fields := strings.Fields(names)
		for _, name := range fields {
			m[name] = fields[0]
		}
	}
	return m
}()

// property translates \p{...} or \P{...}: a general category, a script, Any,
// or ASCII. Script extensions and other binary properties are not supported.
func (t *ecmaTranslator) property(negate, inClass bool) (string, rune, error) {
	end := t.i + 1
	for end < len(t.src) && t.src[end] != '}' {
		end++
	}
	if t.peek(0) != '{' || end == len(t.src) {
		return "", 0, errors.New(`invalid \p escape`)
	}
	name := string(t.src[t.i+1 : end])
	t.i = end + 1
	key, value, hasValue := strings.Cut(name, "=")
	var set string
	switch {
	case hasValue && (key == "General_Category" || key == "gc"):
		if category, ok := ecmaCategories[value]; ok {
			set = `\p{` + category + `}`
		}
	case hasValue && (key == "Script" || key == "sc"):
		if _, ok := unicode.Scripts[value]; ok {
			set = `\p{` + value + `}`
		}
	case hasValue:
	case ecmaCategories[name] != "":
		set = `\p{` + ecmaCategories[name] + `}`
	case name == "Any":
		set = `\x{0}-\x{10ffff}`
	case name == "ASCII":
		set = `\x{0}-\x{7f}`
	}
	if set == "" {
		return "", 0, fmt.Errorf(`unsupported property \p{%s}`, name)
	}
	if strings.HasPrefix(set, `\p`) {
		if negate {
			set = `\P` + set[2:]
		}
		return set, 0, nil
	}
	// Any and ASCII are ranges. RE2 has no way to subtract a range inside a class.
	switch {
	case inClass && negate:
		return "", 0, fmt.Errorf(`unsupported \P{%s} in a class`, name)
	case inClass:
		return set, 0, nil
	case negate:
		return "[^" + set + "]", 0, nil
	}
	return "[" + set + "]", 0, nil
}

func (t *ecmaTranslator) class() error {
	t.i++
	negate := t.peek(0) == '^'
	if negate {
		t.i++
	}
	var body strings.Builder
	for {
		if t.i >= len(t.src) {
			return errors.New("missing ]")
		}
		if t.src[t.i] == ']' {
			t.i++
			break
		}
		set, low, err := t.classAtom()
		if err != nil {
			return err
		}
		if t.peek(0) == '-' && t.peek(1) != ']' && t.peek(1) != -1 {
			t.i++
			highSet, high, err := t.classAtom()
			if err != nil {
				return err
			}
			if set != "" || highSet != "" || high < low {
				return errors.New("invalid class range")
			}
			fmt.Fprintf(&body, `\x{%x}-\x{%x}`, low, high)
			continue
		}
		if set != "" {
			body.WriteString(set)
		} else {
			fmt.Fprintf(&body, `\x{%x}`, low)
		}
	}
	switch {
	case body.Len() == 0 && negate:
		t.out.WriteString(`[\x{0}-\x{10ffff}]`)
	case body.Len() == 0:
		t.out.WriteString(`[^\x{0}-\x{10ffff}]`)
	case negate:
		t.out.WriteString("[^" + body.String() + "]")
	default:
		t.out.WriteString("[" + body.String() + "]")
	}
	return nil
}

func (t *ecmaTranslator) classAtom() (string, rune, error) {
	c := t.src[t.i]
	t.i++
	if c != '\\' {
		return "", c, nil
	}
	return t.escape(true)
}

func writeLiteral(b *strings.Builder, c rune) {
	if c < 0x80 && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
		b.WriteRune(c)
		return
	}
	fmt.Fprintf(b, `\x{%x}`, c)
}
