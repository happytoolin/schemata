package velo

import (
	"bufio"
	"bytes"
	json "encoding/json/v2"
	"errors"
	"math/rand/v2"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// ecmaRegexCorpus is testdata/ecma-regex-corpus.json, which
// scripts/ecma-regex-corpus.mjs writes from the results of Node.
type ecmaRegexCorpus struct {
	Versions struct{ Node, V8, Unicode string }
	Patterns []struct {
		Pattern string
		Valid   bool
	}
	Matches []struct {
		Pattern, Input string
		Match          bool
	}
}

// ecmaSpecDifferences lists the patterns where ECMA-262 2025 and the corpus
// Node release disagree, with the result of the specification.
var ecmaSpecDifferences = map[string]bool{
	// V8 caps a count at 2^31-1 before it compares the two counts.
	"a{99999999999999999999,99999999999999999998}": false,
	// PropertyValueAliases.txt lists Hrkt as a Script value. V8 rejects it,
	// because no code point has it.
	`\p{sc=Hrkt}`:                 true,
	`\p{sc=Katakana_Or_Hiragana}`: true,
	// Two groups with the same name after a first alternative, each in an inner
	// disjunction, can both participate. V8 does not see it.
	`()|(?:x|(?<a>y))(?:z|(?<a>w))`: false,
}

// ecmaMatchDifferences lists the match results where ECMA-262 2025 and the
// corpus Node release disagree, with the result of the specification. In a
// modifier group with i, V8 does not match these literals with the code points
// of their simple case folding class. The i flag and a class do match them.
var ecmaMatchDifferences = map[[2]string]bool{
	{`^(?i:\u{212A})$`, "K"}: true,
	{`^(?i:\u{212A})$`, "k"}: true,
	{`^(?i:\u017F)$`, "S"}:   true,
	{`^(?i:\u017F)$`, "s"}:   true,
	{`^(?i:\u039C)$`, "µ"}:   true,
	{`^(?i:\u03BC)$`, "µ"}:   true,
	{`^(?i:\u212B)$`, "Å"}:   true,
	{`^(?i:\u212B)$`, "å"}:   true,
	{`^(?i:\u{1E9E})$`, "ß"}: true,
	{`^(?i:\u0178)$`, "ÿ"}:   true,
	// V8 gives \w and \W after a modifier group with i the word characters
	// of the i flag.
	{`^(?i:a)\W$`, "aſ"}:      true,
	{`^(?i:a)\W$`, "a\u212a"}: true,
	{`^(?i:a)\w$`, "a\u212a"}: false,
	// V8 also tries a match between the two halves of a surrogate pair.
	{`\B`, "a\U0001F600a"}: false,
	// V8 does not find this match after a code point outside the BMP.
	{`(?i:\p{L}é)|\p{L}\Sé`, "\U0001F600sÉ"}: true,
}

// checkECMASyntax compares the parser with the expected validity of pattern.
// compileECMA must compile each valid pattern, and report a syntax error for
// each invalid one.
func checkECMASyntax(t *testing.T, pattern string, valid bool) {
	t.Helper()
	if want, ok := ecmaSpecDifferences[pattern]; ok {
		valid = want
	}
	if got := formatRegex(pattern); got != valid {
		t.Errorf("formatRegex(%q) = %v; want %v", pattern, got, valid)
	}
	_, err := compileECMA(pattern)
	var syntax ecmaError
	if valid && err != nil || !valid && !errors.As(err, &syntax) {
		t.Errorf("compileECMA(%q): %v; want a syntax error: %v", pattern, err, !valid)
	}
}

// TestECMARegexCorpus checks each pattern of the corpus against the result of
// new RegExp(pattern, "u") in Node.
func TestECMARegexCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/ecma-regex-corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpus ecmaRegexCorpus
	if err := json.Unmarshal(raw, &corpus, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ecmaUnicodeVersion, corpus.Versions.Unicode+".") {
		t.Errorf("corpus Unicode %s; property tables %s", corpus.Versions.Unicode, ecmaUnicodeVersion)
	}
	if len(corpus.Patterns) < 500 {
		t.Fatalf("corpus has %d patterns", len(corpus.Patterns))
	}
	for _, e := range corpus.Patterns {
		checkECMASyntax(t, e.Pattern, e.Valid)
	}
	if len(corpus.Matches) < 300 {
		t.Fatalf("corpus has %d matches", len(corpus.Matches))
	}
	for _, e := range corpus.Matches {
		want := e.Match
		if spec, ok := ecmaMatchDifferences[[2]string{e.Pattern, e.Input}]; ok {
			want = spec
		}
		re, err := compileECMA(e.Pattern)
		if err != nil {
			t.Errorf("%s: %v", e.Pattern, err)
			continue
		}
		if matched, limited := re.match(e.Input); limited || matched != want {
			t.Errorf("%s with %q: %v, limited %v; want %v", e.Pattern, e.Input, matched, limited, want)
		}
	}
}

// TestECMAPropertyTables checks that the property names are those of the
// Unicode version of the unicode package, so that a translated \p{...} has the
// meaning of its name.
func TestECMAPropertyTables(t *testing.T) {
	if ecmaUnicodeVersion != unicode.Version {
		t.Fatalf("property tables use Unicode %s; package unicode uses %s; update benchmarks/schema/cmd/ecma-property-tables/testdata", ecmaUnicodeVersion, unicode.Version)
	}
	for name := range unicode.Scripts {
		if ecmaScript(name) != name {
			t.Errorf("script %s: ecmaScript returns %q", name, ecmaScript(name))
		}
	}
	for name := range unicode.Categories {
		if ecmaGeneralCategory(name) != name {
			t.Errorf("category %s: ecmaGeneralCategory returns %q", name, ecmaGeneralCategory(name))
		}
	}
	for _, name := range []string{"Script_Extensions", "scx"} {
		if ecmaNonbinaryProperty(name) != "Script_Extensions" {
			t.Errorf("ecmaNonbinaryProperty(%q) = %q", name, ecmaNonbinaryProperty(name))
		}
	}
	if ecmaBinaryProperty("space") != "White_Space" || ecmaBinaryProperty("Hyphen") != "" {
		t.Error("binary property table differs from ECMA-262 table 68")
	}
}

func TestECMARegexSyntax(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		valid   bool
	}{
		// Each early error of the specification.
		{`\k<x>`, false},
		{`(?<x>a)\k<x>`, true},
		{`\k<x>(?<x>a)`, true},
		{`(a)\2`, false},
		{`(a)(b)\2`, true},
		{`\2(a)(b)`, true},
		{`a{2,1}`, false},
		{`a{99999999999999999999,99999999999999999998}`, false},
		{`[b-a]`, false},
		{`[\d-a]`, false},
		{`(?<x>a)(?<x>b)`, false},
		{`(?<x>a)|(?<x>b)`, true},
		{`\p{Foo}`, false},
		{`\p{Script=Foo}`, false},
		{`\p{Script_Extensions=Latn}`, true},
		{`{`, false},
		{`}`, false},
		{`(?ii:a)`, false},
		{`(?-:a)`, false},
		{`(?<\uD835>a)`, false},
		// Valid constructs that RE2 cannot express.
		{`(?<=a+)b`, true},
		{`(?i:a)`, true},
		{`\p{White_Space}\P{scx=Latin}`, true},
		{`[\S\P{Any}]\uD83D`, true},
		{`a{1001}`, true},
		{strings.Repeat("(", 5000) + strings.Repeat(")", 5000), true},
		{strings.Repeat("(", 5000) + strings.Repeat(")", 4999), false},
	} {
		checkECMASyntax(t, tc.pattern, tc.valid)
	}
}

// TestECMARegexManyNames checks group names past the size where the parser
// uses a map.
func TestECMARegexManyNames(t *testing.T) {
	var alternatives, sequence []string
	for i := range 100 {
		name := "n" + strings.Repeat("x", i)
		alternatives = append(alternatives, "(?<"+name+">a)|(?<"+name+">b)")
		sequence = append(sequence, "(?<"+name+">a)")
	}
	pattern := "(?:" + strings.Join(alternatives, ")(?:") + ")"
	checkECMASyntax(t, pattern, true)
	checkECMASyntax(t, pattern+`\k<nxx>`, true)
	checkECMASyntax(t, pattern+`\k<nyy>`, false)
	checkECMASyntax(t, strings.Join(sequence, ""), true)
	checkECMASyntax(t, strings.Join(sequence, "")+`(?<n\u0078>c)`, false)
	checkECMASyntax(t, strings.Join(sequence, "|")+`|(?<nx>c)`, true)
}

// TestECMARegexAllocations checks that formatRegex needs no allocation for
// a typical pattern.
func TestECMARegexAllocations(t *testing.T) {
	for _, pattern := range []string{
		`^(?<year>\d{4})-(?<month>\d{2})$`,
		`(?<=\p{sc=Greek})(?:\k<a>|[^\s\uD83D])*(?<a>x)|(?<a>y)`,
		`(a]`,
		`\p{Foo}`,
	} {
		if got := testing.AllocsPerRun(100, func() { formatRegex(pattern) }); got != 0 {
			t.Errorf("formatRegex(%q): %v allocations", pattern, got)
		}
	}
}

// TestECMARegexMetaSchema checks the regex format of the 2020-12 meta-schema
// on pattern and on the names in patternProperties.
func TestECMARegexMetaSchema(t *testing.T) {
	s, err := assertFormat.Compile([]byte(`{"$ref":"https://json-schema.org/draft/2020-12/schema"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"pattern":"(?<=a)\\1(b)"}`, `{"patternProperties":{"^\\p{sc=Hrkt}":{}}}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`{"pattern":"(a"}`, `{"patternProperties":{"\\a":{}}}`, `{"properties":{"a":{"pattern":"(?i)a"}}}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
}

// ecmaRandomPattern returns a short pattern from the syntax characters, escapes,
// and group heads of the grammar.
func ecmaRandomPattern(r *rand.Rand) string {
	parts := []string{
		"a", "b", "0", "1", "_", "é", "😀", ".", "^", "$", "|", "(", ")", "(?:", "(?=", "(?!", "(?<=",
		"(?<!", "(?<a>", "(?<b>", "(?<\\u0061>", "(?i:", "(?-m:", "(?i-s:", "(?", "[", "[^", "]", "-",
		"{", "}", "{1}", "{1,}", "{1,2}", "{2,1}", ",", "*", "+", "?", "\\", "\\d", "\\s", "\\b", "\\B",
		"\\k<a>", "\\k<b>", "\\1", "\\2", "\\0", "\\c", "\\cA", "\\x4", "\\x41", "\\u004", "\\u0041",
		"\\uD83D", "\\uDE00", "\\u{1F600}", "\\u{110000}", "\\p{L}", "\\p{Lu}", "\\p{sc=Grek}",
		"\\p{scx=Latn}", "\\p{Foo}", "\\P{Any}", "\\p{White_Space}", "\\-", "\\/", "\\a", "<", ">", "=",
	}
	var b strings.Builder
	for range 1 + r.IntN(8) {
		b.WriteString(parts[r.IntN(len(parts))])
	}
	return b.String()
}

// TestECMARegexNode compares random patterns with Node when node is on PATH.
// It also compares the group name code points at every code point.
func TestECMARegexNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH")
	}
	r := rand.New(rand.NewPCG(1, 2))
	var patterns []string
	for range 20000 {
		patterns = append(patterns, ecmaRandomPattern(r))
	}
	input, err := json.Marshal(patterns)
	if err != nil {
		t.Fatal(err)
	}
	const script = `
const patterns = JSON.parse(require("fs").readFileSync(0, "utf8"));
const out = [];
for (const p of patterns) {
  try { new RegExp(p, "u"); out.push(1); } catch { out.push(0); }
}
// Code points that can start a group name, and that can continue one. The
// grammar names ID_Start and ID_Continue, which the property escapes test
// faster than one RegExp for each code point.
const ranges = (set) => {
  const re = new RegExp("^[" + set + "]$", "u");
  const list = [];
  let start = -1;
  for (let c = 0; c <= 0x110000; c++) {
    const ok = c < 0x110000 && re.test(String.fromCodePoint(c));
    if (ok && start < 0) start = c;
    if (!ok && start >= 0) { list.push([start, c - 1]); start = -1; }
  }
  return list;
};
console.log(out.join(""));
console.log(JSON.stringify(ranges("$_\\p{ID_Start}")));
console.log(JSON.stringify(ranges("$\\u200c\\u200d\\p{ID_Continue}")));
`
	cmd := exec.Command(node, "-e", script)
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(nil, 1<<24)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if len(lines) != 3 || len(lines[0]) != len(patterns) {
		t.Fatalf("node output: %d lines", len(lines))
	}
	for i, pattern := range patterns {
		checkECMASyntax(t, pattern, lines[0][i] == '1')
	}
	for i, isPart := range []bool{false, true} {
		var ranges [][2]rune
		if err := json.Unmarshal([]byte(lines[1+i]), &ranges); err != nil {
			t.Fatal(err)
		}
		next := rune(0)
		for _, rg := range append(ranges, [2]rune{utf8.MaxRune + 1, utf8.MaxRune + 1}) {
			for c := next; c <= min(rg[1], utf8.MaxRune); c++ {
				inside := c >= rg[0]
				if utf8.ValidRune(c) && (isPart && ecmaIDPart(c) || !isPart && ecmaIDStart(c)) != inside {
					t.Errorf("group name code point %U (continue %v): Node %v", c, isPart, inside)
				}
			}
			next = rg[1] + 1
		}
	}
}

// ecmaRandomMatchPattern returns a pattern that is valid in most cases, with
// groups that nest at most depth deep. It has no i modifier: see
// TestECMAMatchNode.
func ecmaRandomMatchPattern(r *rand.Rand, depth int) string {
	atoms := []string{
		"a", "b", "A", "é", "k", "s", "😀", ".", "\\d", "\\D", "\\w", "\\W", "\\s", "\\S", "[ab]", "[^a]",
		"[a-zA-Z]", "[\\w-]", "[^\\s]", "[\\S\\d]", "[é-ω]", "[]", "[^]", "\\p{L}", "\\P{Ll}", "\\p{Lu}",
		"\\p{sc=Greek}", "\\p{scx=Latn}", "\\p{White_Space}", "[\\P{ASCII}]", "\\u{1F600}", "\\x41", "\\n",
		"\\1", "\\k<n>",
	}
	assertions := []string{"^", "$", "\\b", "\\B"}
	groups := []string{"(", "(?:", "(?<n>", "(?s:", "(?m:", "(?-s:"}
	lookarounds := []string{"(?=", "(?!", "(?<=", "(?<!"}
	quantifiers := []string{"*", "+", "?", "{2}", "{1,3}", "{0,}", "*?", "+?", "??", "{0,2}?"}
	var b strings.Builder
	for i := range 1 + r.IntN(2) {
		if i > 0 {
			b.WriteByte('|')
		}
		for range 1 + r.IntN(3) {
			switch n := r.IntN(12); {
			case n < 1:
				b.WriteString(assertions[r.IntN(len(assertions))])
				continue
			case depth > 0 && n < 2:
				b.WriteString(lookarounds[r.IntN(len(lookarounds))] + ecmaRandomMatchPattern(r, depth-1) + ")")
				continue
			case depth > 0 && n < 4:
				b.WriteString(groups[r.IntN(len(groups))] + ecmaRandomMatchPattern(r, depth-1) + ")")
			default:
				b.WriteString(atoms[r.IntN(len(atoms))])
			}
			if r.IntN(3) == 0 {
				b.WriteString(quantifiers[r.IntN(len(quantifiers))])
			}
		}
	}
	return b.String()
}

// TestECMAMatchNode compares the match results of random patterns and inputs
// with Node when node is on PATH.
//
// Node 25 gives wrong results for some patterns with an i modifier, and in a
// long run the results also depend on the timing. So for half of the patterns,
// Node uses the i flag, which has the same meaning as a modifier group around
// the whole pattern. The corpus holds the modifier cases.
func TestECMAMatchNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH")
	}
	alphabet := []string{
		"a", "b", "A", "B", "é", "É", "k", "K", "\u212a", "s", "S", "\u017f", "0", "1", "_", "-", " ", "\n", "\r",
		"\u2028", "😀", "Ω", "ω", "σ", "ς",
	}
	type pair struct{ Pattern, Flags, Input string }
	r := rand.New(rand.NewPCG(5, 6))
	var pairs []pair
	for range 5000 {
		pattern, flags := ecmaRandomMatchPattern(r, 2), "uy"
		if r.IntN(2) == 0 {
			flags = "iuy"
		}
		for range 6 {
			var b strings.Builder
			for range r.IntN(7) {
				b.WriteString(alphabet[r.IntN(len(alphabet))])
			}
			pairs = append(pairs, pair{pattern, flags, b.String()})
		}
	}
	input, err := json.Marshal(pairs)
	if err != nil {
		t.Fatal(err)
	}
	// For each pair, Node prints 1 for a match, 0 for no match, and - for an
	// invalid pattern. RegExp.prototype.test tries each code point index in
	// turn. V8 also tries the index between the two halves of a surrogate
	// pair, so the script uses the sticky flag at each code point index.
	const script = `
const pairs = JSON.parse(require("fs").readFileSync(0, "utf8"));
const out = [];
for (const { Pattern, Flags, Input: s } of pairs) {
  let re;
  try { re = new RegExp(Pattern, Flags); } catch { out.push("-"); continue; }
  let match = false;
  for (let i = 0; !match && i <= s.length; i += s.codePointAt(i) > 0xffff ? 2 : 1) {
    re.lastIndex = i;
    match = re.test(s);
  }
  out.push(match ? "1" : "0");
}
console.log(out.join(""));
`
	cmd := exec.Command(node, "-e", script)
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	results := strings.TrimSpace(string(out))
	if len(results) != len(pairs) {
		t.Fatalf("node returned %d results for %d pairs", len(results), len(pairs))
	}
	checked, skipped := 0, 0
	var re ecmaPattern
	last := ""
	for i, p := range pairs {
		if results[i] == '-' {
			continue
		}
		pattern := p.Pattern
		if p.Flags == "iuy" {
			pattern = "(?i:" + pattern + ")"
		}
		// V8 accepts some duplicate group names that the specification
		// rejects. See ecmaSpecDifferences.
		if !formatRegex(pattern) {
			skipped++
			continue
		}
		if pattern != last {
			if re, err = compileECMA(pattern); err != nil {
				t.Fatalf("%s: %v", pattern, err)
			}
			last = pattern
		}
		checked++
		want := results[i] == '1'
		if matched, limited := re.match(p.Input); limited || matched != want {
			t.Errorf("%s with %q: %v, limited %v; Node %v", pattern, p.Input, matched, limited, want)
		}
	}
	t.Logf("%d pairs checked; %d pairs with a pattern that only V8 accepts", checked, skipped)
}

// FuzzECMARegex checks that the parser does not panic, and that compileECMA
// compiles each pattern that the syntax check accepts.
func FuzzECMARegex(f *testing.F) {
	raw, err := os.ReadFile("testdata/ecma-regex-corpus.json")
	if err != nil {
		f.Fatal(err)
	}
	var corpus ecmaRegexCorpus
	if err := json.Unmarshal(raw, &corpus, json.MatchCaseInsensitiveNames(true)); err != nil {
		f.Fatal(err)
	}
	for _, e := range corpus.Patterns {
		f.Add(e.Pattern)
	}
	f.Fuzz(func(t *testing.T, pattern string) {
		valid := formatRegex(pattern)
		if formatRegex(pattern) != valid {
			t.Fatalf("formatRegex(%q) is not stable", pattern)
		}
		_, err := compileECMA(pattern)
		var syntax ecmaError
		if valid && err != nil || !valid && !errors.As(err, &syntax) {
			t.Fatalf("pattern %q: formatRegex %v; compileECMA %v", pattern, valid, err)
		}
	})
}
