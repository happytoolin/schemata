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
}

// checkECMASyntax compares the parser with the expected validity of pattern.
// compileECMA must report a syntax error exactly for an invalid pattern.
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
	if errors.As(err, &syntax) == valid {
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

// FuzzECMARegex checks that the parser does not panic, that the syntax check
// and the translation agree, and that a translated pattern is valid.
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
		if errors.As(err, &syntax) == valid {
			t.Fatalf("pattern %q: formatRegex %v; compileECMA %v", pattern, valid, err)
		}
	})
}
