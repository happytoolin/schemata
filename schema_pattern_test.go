package velo

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSchemaPatternKeywords(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []Issue
	}{
		{`{"pattern":"^a+$"}`, `"aa"`, nil},
		{`{"pattern":"^a+$"}`, `"ab"`, []Issue{{"", "pattern"}}},
		{`{"pattern":"^a+$"}`, `1`, nil},
		{`{"pattern":"b"}`, `"abc"`, nil},
		// Scalar rules are in keyword name order: bounds, then pattern.
		{`{"pattern":"^a","minLength":3,"enum":["c"]}`, `"b"`, []Issue{{"", "enum"}, {"", "minLength"}, {"", "pattern"}}},
		{`{"properties":{"x":{"pattern":"^\\d$"}}}`, `{"x":"٣"}`, []Issue{{"/x", "pattern"}}},
		{`{"patternProperties":{"^a":{"type":"integer"}}}`, `{"ab":"x","b":"x"}`, []Issue{{"/ab", "type"}}},
		{`{"patternProperties":{"^a":{"type":"integer"}},"additionalProperties":false}`, `{"ab":1,"b":1}`, []Issue{{"/b", "additionalProperties"}}},
		// A member that matches more than one schema gets the properties
		// schema first, then each pattern in byte order of the pattern.
		{`{"properties":{"ab":{"maximum":1}},"patternProperties":{"b$":{"minimum":5},"^a":{"type":"string"}}}`, `{"ab":3}`, []Issue{{"/ab", "maximum"}, {"/ab", "type"}, {"/ab", "minimum"}}},
		{`{"patternProperties":{"^a":{"type":"string"},"b$":{"minimum":5}}}`, `{"x":{"ab":3}}`, nil},
		{`{"properties":{"x":{"patternProperties":{"^a":{"type":"string"},"b":{"minimum":5}}}}}`, `{"x":{"ab":3}}`, []Issue{{"/x/ab", "type"}, {"/x/ab", "minimum"}}},
		{`{"patternProperties":{"":{"required":["v"]},"x":{"$ref":"#"}}}`, `{"x":{"x":{}}}`, []Issue{{"/x/v", "required"}, {"/x/x/v", "required"}}},
		// propertyNames comes before additionalProperties and the member value.
		{`{"propertyNames":{"maxLength":2},"additionalProperties":false,"properties":{"abc":{"type":"string"}}}`, `{"abc":1,"de":2}`, []Issue{{"/abc", "propertyNames"}, {"/abc", "type"}, {"/de", "additionalProperties"}}},
		{`{"propertyNames":false}`, `{}`, nil},
		{`{"propertyNames":false}`, `{"a":1}`, []Issue{{"/a", "propertyNames"}}},
		{`{"propertyNames":{"pattern":"^[a-z]+$"}}`, `{"a\"b":1,"ok":2,"a/b":3}`, []Issue{{"/a\"b", "propertyNames"}, {"/a~1b", "propertyNames"}}},
		{`{"propertyNames":{"const":"a"}}`, `["b"]`, nil},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		if referenceCovers(s) {
			r := jsonResult{}
			evaluateReference(s, []byte(tc.body), &r)
			if !slices.Equal(got, r.issues) {
				t.Errorf("schema %s body %s: reference %v; streaming %v", tc.schema, tc.body, r.issues, got)
			}
		}
	}
}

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
	} {
		re, err := compileECMA(tc.pattern)
		if err != nil {
			t.Errorf("%s: %v", tc.pattern, err)
			continue
		}
		for _, s := range tc.match {
			if !re.MatchString(s) {
				t.Errorf("%s does not match %q", tc.pattern, s)
			}
		}
		for _, s := range tc.other {
			if re.MatchString(s) {
				t.Errorf("%s matches %q", tc.pattern, s)
			}
		}
	}
	for _, pattern := range []string{
		// Not valid ECMA-262 with the u flag.
		`(`, `)`, `[`, `a{`, `{1}`, `a**`, `\a`, `\-`, `\u12`, `\u{110000}`, `\c1`, `[b-a]`, `[\d-z]`, `(?<1>a)`, `(?<n>a)(?<n>b)`, `\p{Foo}`, `\p{Script=Foo}`, `\p`, `^*`, `(?i)a`,
		// Valid, but not supported.
		`(?=a)`, `(?!a)`, `(?<=a)`, `(?<!a)`, `(?<n>a)\k<n>`, `(a)\1`, `a{1001}`, `(?m:^)`, `(?m:$)`, `(?i:\b)`, `(?i:\B)`,
	} {
		if _, err := compileECMA(pattern); err == nil {
			t.Errorf("compiled %s", pattern)
		}
	}
	if _, err := compileECMA(strings.Repeat("(", 1001) + strings.Repeat(")", 1001)); err == nil {
		t.Error("compiled groups that nest deeper than 1000")
	}
}

var leadingZero = regexp.MustCompile(`[{,]0[0-9]`)

// FuzzECMAPattern compares the translation with Go regexp on the subset where
// Go and ECMA-262 syntax have the same meaning: ASCII literals, groups,
// alternation, quantifiers, anchors, classes, and \d, \D, \w, \W.
func FuzzECMAPattern(f *testing.F) {
	for _, seed := range [][2]string{{`^a+$`, "aa"}, {`[^\d]\w*`, "x1"}, {`(a|b){2,3}?c`, "abc"}, {`^[a-z-]+$`, "a-b"}, {`^\p{L}\s.$`, "é  "}, {`^\u{1F600}?[\s\S]`, "😀"}} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, pattern, input string) {
		re, err := compileECMA(pattern)
		if err != nil || !utf8.ValidString(input) {
			return
		}
		matched := re.MatchString(input)
		for i := 0; i < len(pattern); i++ {
			c := pattern[i]
			switch {
			case c == '\\' && i+1 < len(pattern) && strings.IndexByte("dDwW", pattern[i+1]) >= 0:
				i++
			case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', strings.IndexByte(" _-,^$|()*+?{}[]", c) >= 0:
			default:
				return
			}
		}
		// An empty class is valid only in ECMA-262. Go reads a count with a
		// leading zero, such as {01}, as literal text.
		if strings.Contains(pattern, "[]") || strings.Contains(pattern, "[^]") || leadingZero.MatchString(pattern) {
			return
		}
		shared, err := regexp.Compile(pattern)
		if err != nil {
			t.Fatalf("translated %q; Go regexp rejects it: %v", pattern, err)
		}
		if shared.MatchString(input) != matched {
			t.Fatalf("pattern %q, input %q: translation %v; Go regexp %v", pattern, input, matched, !matched)
		}
	})
}
