package ecmaregex

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// The expected results come from ECMAScript new RegExp(pattern, "u").test.
func TestECMAPattern(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		match   []string
		other   []string
	}{
		{`^abc$`, []string{"abc"}, []string{"abc\n", "xabc"}},
		{`.`, []string{"a", "😀", "\x00"}, []string{"", "\n", "\r", "\u2028", "\u2029"}},
		{`^.$`, []string{"😀"}, []string{"ab"}},
		{`^\d\w$`, []string{"1_", "9Z"}, []string{"٣a", "1é", "1ſ"}},
		{`^\D\W$`, []string{"٣é"}, []string{"1é", "a_"}},
		{`^\s+$`, []string{" \t\n\v\f\r\u00a0\u1680\u2000\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"}, []string{"\u180e", "\u200b", "\x1c"}},
		{`^\S$`, []string{"a", "\u200b"}, []string{" ", "\ufeff"}},
		{`^[\s\d]+$`, []string{" 1\ufeff"}, []string{"a"}},
		{`\bb\B`, []string{"a bc"}, []string{"ab c", "a b"}},
		{`^\p{Lu}\p{Letter}\P{L}$`, []string{"Ωé1", "Ab!"}, []string{"ab1", "Abc"}},
		{`^\p{digit}+$`, []string{"٣4"}, []string{"a"}},
		{`^\p{Script=Greek}\p{sc=Latin}$`, []string{"Ωa"}, []string{"aΩ"}},
		{`^[\p{ASCII}é]+$`, []string{"aé~"}, []string{"Ω"}},
		{`^\P{ASCII}$`, []string{"é"}, []string{"a"}},
		{`^[^]$`, []string{"\n", "😀"}, []string{""}},
		// Go regexp reads [^\n] as one operation, not as a class.
		{`^[^\n](?i:[^\n])$`, []string{"a😀", "\r "}, []string{"\na", "a\n", "a"}},
		{`^[]$`, nil, []string{"", "a"}},
		{`^\u{1F600}😀A\x41\cA\0$`, []string{"😀😀AA\x01\x00"}, []string{"😀😀AA\x01"}},
		{`^🐲*$`, []string{"", "🐲🐲"}, []string{"🐉"}},
		{`^(?<n>a|b)(?:c){2,3}\/$`, []string{"acc/", "bccc/"}, []string{"ac/", "acccc/"}},
		{`^[\w-]+$`, []string{"a-b_"}, []string{"a.b"}},
		{`^[\b]$`, []string{"\b"}, []string{"b"}},
		{`a{2}?$`, []string{"aa"}, []string{"a"}},
		// A script alias, and a group name in two alternatives.
		{`^\p{sc=Grek}\P{Script=Latn}$`, []string{"Ω1"}, []string{"Ωa", "aΩ"}},
		{`^(?:(?<n>a)|(?<n>b))(?<\u{6d}>c)$`, []string{"ac", "bc"}, []string{"cc"}},
		// Modifiers. Case folding is simple case folding, so İ folds to
		// nothing and ẞ folds to ß. Node 25 does not match ß, which is a
		// V8 defect for a literal in a modifier group.
		{`^(?i:a)b$`, []string{"ab", "Ab"}, []string{"aB"}},
		{`^(?i:[a-c]\w)$`, []string{"Bſ", "b\u212a"}, []string{"d1"}},
		{`^(?i:\W)$`, []string{"!"}, []string{"ſ", "\u212a", "s"}},
		{`^(?i:a(?-i:b))$`, []string{"Ab"}, []string{"AB"}},
		{`^(?i:\u0130)$`, []string{"İ"}, []string{"i", "I"}},
		{`^(?i:\u{1E9E})$`, []string{"ß", "ẞ"}, []string{"ss"}},
		{`^(?i:σ)$`, []string{"Σ", "ς"}, []string{"s"}},
		{`^(?s:a.b)$`, []string{"a\nb", "a\u2028b"}, nil},
		{`^(?s:(?-s:.))$`, []string{"a"}, []string{"\n"}},
		// A property escape under i matches each code point that folds to a
		// code point of the set. \P takes the complement before the fold.
		{`^(?i:\p{Lu})$`, []string{"a", "A"}, []string{"1"}},
		{`^(?i:\P{Lu})$`, []string{"a", "A", "1"}, []string{"ϒ"}},
		{`^(?i:[^\P{Ll}])$`, []string{"ĸ"}, []string{"a", "A", "1"}},
		{`^(?i:\p{LC})$`, []string{"\u0345", "a"}, []string{"1"}},
		{`^\p{LC}$`, []string{"a"}, []string{"\u0345"}},
		// Binary properties, Script_Extensions, and the empty and full sets.
		{`^\p{White_Space}+$`, []string{" \u3000\u2029"}, []string{"a", "\u200b"}},
		{`^\p{Emoji}\p{RI}$`, []string{"😀🇦"}, []string{"a🇦"}},
		{`^\p{scx=Hira}$`, []string{"ー", "あ"}, []string{"a"}},
		{`^\p{sc=Hira}$`, []string{"あ"}, []string{"ー"}},
		{`^\P{scx=Hira}$`, []string{"a"}, []string{"ー"}},
		{`^\p{sc=Unknown}\p{scx=Zzzz}$`, []string{"\u0378\u0378"}, []string{"a\u0378"}},
		{`^\p{sc=Hrkt}?$`, []string{""}, []string{"a", "ー"}},
		{`^[\S]$`, []string{"a", "\u200b"}, []string{" ", "\ufeff"}},
		{`^[\P{Any}]$`, nil, []string{"a", ""}},
		{`^[^\P{Any}]$`, []string{"a", "\U0010ffff"}, []string{""}},
		{`^[\P{ASCII}a]$`, []string{"é", "a"}, []string{"b"}},
		{`^\P{Any}?$`, []string{""}, []string{"a"}},
		{`^[^\S\s]?$`, []string{""}, []string{"a"}},
		// A lone surrogate matches no code point of a valid string.
		{`^[\uD83D]?$`, []string{""}, []string{"a", "😀"}},
		{`^\uD83D\uDE00$`, []string{"😀"}, []string{"a"}},
		// The backtracking engine runs these patterns.
		{`(?=a)`, []string{"a", "ba"}, []string{"", "b"}},
		{`(?<!a)b`, []string{"b", "cb"}, []string{"ab"}},
		{`^(?<n>a)\k<n>$`, []string{"aa"}, []string{"ab", "a"}},
		{`^(a)\1$`, []string{"aa"}, []string{"a"}},
		{`^(?:(a)|b)+\1$`, []string{"ab", "aa"}, []string{"aba"}},
		{`^a{1001}$`, []string{strings.Repeat("a", 1001)}, []string{strings.Repeat("a", 1000)}},
		{`(?m:^b)`, []string{"a\nb", "a\rb", "a\u2028b"}, []string{"ab"}},
		{`(?m:a$)`, []string{"a\nb", "a"}, []string{"ab"}},
		{`^(?i:a\B\w)$`, []string{"aſ", "a\u212a"}, []string{"a!"}},
		{`^(?i:\w\b)$`, []string{"\u212a", "k"}, []string{"!"}},
		{strings.Repeat("(", 1001) + "a" + strings.Repeat(")", 1001), []string{"a"}, []string{"b"}},
	} {
		checkECMAPattern(t, tc.pattern, tc.match, tc.other)
	}
	// Not valid ECMA-262 with the u flag.
	for _, pattern := range []string{`(`, `)`, `[`, `a{`, `{1}`, `a**`, `\a`, `\-`, `\u12`, `\u{110000}`, `\c1`, `[b-a]`, `[\d-z]`, `(?<1>a)`, `(?<n>a)(?<n>b)`, `\p{Foo}`, `\p{Script=Foo}`, `\p`, `^*`, `(?i)a`, `(?=a)*`, `\2(a)`} {
		if _, err := Compile(pattern); err == nil {
			t.Errorf("compiled %s", pattern)
		}
	}
	// RE2 runs each pattern that it can express.
	for _, pattern := range []string{`^a{1000}$`, `(?i:\p{Lu}\P{Ll})`, `[\S\p{scx=Hira}]`, `(?s:.)`, `(a)`, `^\b$`, strings.Repeat("(", 500) + strings.Repeat(")", 500)} {
		if re, err := Compile(pattern); err != nil || re.re == nil {
			t.Errorf("%s: no RE2 translation: %v", pattern, err)
		}
	}
	for _, pattern := range []string{`(?=a)`, `(?!a)`, `(?<=a)`, `(?<!a)`, `(?<n>a)\k<n>`, `(a)\1`, `a{1001}`, `(?:a{2}){600}`, `(?m:^)`, `(?m:$)`, `(?i:\b)`, `(?i:\B)`, strings.Repeat("(", 1001) + strings.Repeat(")", 1001)} {
		if re, err := Compile(pattern); err != nil || re.prog == nil {
			t.Errorf("%s: no backtracking program: %v", pattern, err)
		}
	}
}

// checkECMAPattern checks that pattern matches each string of match and no
// string of other. The backtracking program must agree with the RE2
// translation.
func checkECMAPattern(t *testing.T, pattern string, match, other []string) {
	t.Helper()
	re, err := Compile(pattern)
	if err != nil {
		t.Errorf("%s: %v", pattern, err)
		return
	}
	prog, err := compileECMAProgram(pattern)
	if err != nil {
		t.Errorf("%s: %v", pattern, err)
		return
	}
	for _, s := range match {
		checkPatternMatch(t, &re, prog, s, true)
	}
	for _, s := range other {
		checkPatternMatch(t, &re, prog, s, false)
	}
}

// checkPatternMatch checks the result of re and of its backtracking program
// prog with s.
func checkPatternMatch(t *testing.T, re *Pattern, prog *program, s string, want bool) {
	t.Helper()
	if matched, limited := re.Match(s); limited || matched != want {
		t.Errorf("%s with %q: %v, limited %v; want %v", re.Source(), s, matched, limited, want)
	}
	if matched, limited := prog.match(s, stepLimit); limited || matched != want {
		t.Errorf("program %s with %q: %v, limited %v; want %v", re.Source(), s, matched, limited, want)
	}
}

var leadingZero = regexp.MustCompile(`[{,]0[0-9]`)

func TestPatternTable(t *testing.T) {
	inputs := []string{"", "a", "b", "ab", "ba", "xaby", "a\nb", "\na", "é", "aé", "Grüße", "2026-10-30", "x2026-10-30y"}
	for _, c := range []struct {
		pattern string
		table   bool
	}{
		{`a`, true},
		{`^a`, true},
		{`a$`, true},
		{`^a$`, true},
		{`a|^b`, true},
		{`(?:)`, true},
		{`a.b`, true},
		{`[^a]`, true},
		{`\p{L}+`, true},
		{`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`, true},
		{`\ba`, false},
		{`(?m:^a)`, false},
		{`(a|b)*a(a|b){30}x`, false},
	} {
		p, err := Compile(c.pattern)
		if err != nil {
			t.Fatalf("%q: %v", c.pattern, err)
		}
		if got := p.dfa != nil; got != c.table {
			t.Errorf("%q: table %v, want %v", c.pattern, got, c.table)
		}
		for _, input := range inputs {
			if p.re == nil {
				break
			}
			if got, _ := p.Match(input); got != p.re.MatchString(input) {
				t.Errorf("%q on %q: table %v, regexp %v", c.pattern, input, got, !got)
			}
		}
	}
}

// FuzzECMAPattern compares the translation with Go regexp on the subset where
// Go and ECMA-262 syntax have the same meaning: ASCII literals, groups,
// alternation, quantifiers, anchors, classes, and \d, \D, \w, \W.
func FuzzECMAPattern(f *testing.F) {
	for _, seed := range [][2]string{{`^a+$`, "aa"}, {`[^\d]\w*`, "x1"}, {`(a|b){2,3}?c`, "abc"}, {`^[a-z-]+$`, "a-b"}, {`^\p{L}\s.$`, "é  "}, {`^\u{1F600}?[\s\S]`, "😀"}} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, pattern, input string) {
		re, err := Compile(pattern)
		if err != nil || !utf8.ValidString(input) {
			return
		}
		matched, limited := re.Match(input)
		if re.dfa != nil && re.re.MatchString(input) != matched {
			t.Fatalf("pattern %q, input %q: table %v; regexp %v", pattern, input, matched, !matched)
		}
		if limited || !sharedSyntax(pattern) {
			return
		}
		shared, err := regexp.Compile(pattern)
		if err != nil && re.re != nil {
			t.Fatalf("translated %q; Go regexp rejects it: %v", pattern, err)
		}
		if err != nil {
			return
		}
		if shared.MatchString(input) != matched {
			t.Fatalf("pattern %q, input %q: translation %v; Go regexp %v", pattern, input, matched, !matched)
		}
	})
}

// sharedSyntax reports whether pattern has only the syntax that FuzzECMAPattern
// compares with Go regexp.
func sharedSyntax(pattern string) bool {
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == '\\' && i+1 < len(pattern) && strings.IndexByte("dDwW", pattern[i+1]) >= 0:
			i++
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', strings.IndexByte(" _-,^$|()*+?{}[]", c) >= 0:
		default:
			return false
		}
	}
	// An empty class is valid only in ECMA-262. Go reads a count with a
	// leading zero, such as {01}, as literal text.
	return !strings.Contains(pattern, "[]") && !strings.Contains(pattern, "[^]") && !leadingZero.MatchString(pattern)
}
