package ecmaregex

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"os/exec"
	"regexp/syntax"
	"runtime"
	"slices"
	"sync"
	"testing"
	"unicode"
)

// binaryNames are the canonical names of table 68 of ECMA-262 2025.
var binaryNames = []string{
	"ASCII", "ASCII_Hex_Digit", "Alphabetic", "Any", "Assigned", "Bidi_Control", "Bidi_Mirrored",
	"Case_Ignorable", "Cased", "Changes_When_Casefolded", "Changes_When_Casemapped",
	"Changes_When_Lowercased", "Changes_When_NFKC_Casefolded", "Changes_When_Titlecased",
	"Changes_When_Uppercased", "Dash", "Default_Ignorable_Code_Point", "Deprecated", "Diacritic",
	"Emoji", "Emoji_Component", "Emoji_Modifier", "Emoji_Modifier_Base", "Emoji_Presentation",
	"Extended_Pictographic", "Extender", "Grapheme_Base", "Grapheme_Extend", "Hex_Digit",
	"IDS_Binary_Operator", "IDS_Trinary_Operator", "ID_Continue", "ID_Start", "Ideographic",
	"Join_Control", "Logical_Order_Exception", "Lowercase", "Math", "Noncharacter_Code_Point",
	"Pattern_Syntax", "Pattern_White_Space", "Quotation_Mark", "Radical", "Regional_Indicator",
	"Sentence_Terminal", "Soft_Dotted", "Terminal_Punctuation", "Unified_Ideograph", "Uppercase",
	"Variation_Selector", "White_Space", "XID_Continue", "XID_Start",
}

// scalars is every code point except the surrogates, which no valid
// string holds.
var scalars = runeSet{{0, 0xd7ff}, {0xe000, unicode.MaxRune}}

// translatedSet returns the code points of a valid string that the
// translation of a one-code-point pattern matches.
func translatedSet(pattern string) (runeSet, error) {
	re, err := Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", pattern, err)
	}
	if re.re == nil {
		return nil, fmt.Errorf("%s: no RE2 translation", pattern)
	}
	tree, err := syntax.Parse(re.re.String(), syntax.Perl)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", pattern, err)
	}
	tree = tree.Simplify()
	var set runeSet
	switch tree.Op {
	case syntax.OpCharClass:
		for i := 0; i+1 < len(tree.Rune); i += 2 {
			set = append(set, runeRange{tree.Rune[i], tree.Rune[i+1]})
		}
	case syntax.OpLiteral:
		if len(tree.Rune) != 1 {
			return nil, fmt.Errorf("%s: translation %s is not one code point", pattern, re.re)
		}
		c := tree.Rune[0]
		set = append(set, runeRange{c, c})
		for f := unicode.SimpleFold(c); tree.Flags&syntax.FoldCase != 0 && f != c; f = unicode.SimpleFold(f) {
			set = append(set, runeRange{f, f})
		}
	case syntax.OpAnyChar:
		set = runeSet{{0, unicode.MaxRune}}
	case syntax.OpNoMatch:
	default:
		return nil, fmt.Errorf("%s: translation %s is not one class", pattern, re.re)
	}
	set = intersect(set.normalize(), scalars)
	// The backtracking program must read the same set.
	prog, err := compileECMAProgram(pattern)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", pattern, err)
	}
	if len(prog.sets) != 1 || !slices.Equal(intersect(prog.sets[0].ranges(), scalars), set) {
		return nil, fmt.Errorf("%s: the program set is not the translated set", pattern)
	}
	return set, nil
}

// ranges returns the code points of s.
func (s *charSet) ranges() runeSet {
	var set runeSet
	for c := range rune(0x80) {
		if s.has(c) {
			set = append(set, runeRange{c, c})
		}
	}
	return append(set, s.more...).normalize()
}

// setCase is a pattern for one code point and a pattern for the other code
// points, with the flags for Node, and the code points of the first pattern.
type setCase struct {
	Pattern, Complement, Flags string
	Inside, Outside            [][2]rune
}

// newSetCase returns the case for a pattern and its complement. With fold,
// Schemata reads each pattern in a modifier group with i, and Node uses the i flag.
func newSetCase(pattern, complement string, fold bool) (setCase, error) {
	c := setCase{Pattern: pattern, Complement: complement, Flags: "u"}
	if fold {
		pattern, complement, c.Flags = "(?i:"+pattern+")", "(?i:"+complement+")", "iu"
	}
	inside, err := translatedSet(pattern)
	if err != nil {
		return c, err
	}
	outside, err := translatedSet(complement)
	if err != nil {
		return c, err
	}
	if !slices.Equal(outside, intersect(inside.complement(), scalars)) {
		return c, fmt.Errorf("%s and %s: the translations are not complements", pattern, complement)
	}
	for _, r := range inside {
		c.Inside = append(c.Inside, [2]rune{r.lo, r.hi})
	}
	for _, r := range outside {
		c.Outside = append(c.Outside, [2]rune{r.lo, r.hi})
	}
	return c, nil
}

// TestECMAPropertySetsNode checks the translation of each property escape,
// alone, negated, and in a modifier group with i, against Node when node is on
// PATH. Node matches each code point of the set with the pattern, and each
// other code point with the complement pattern. Node uses the i flag instead
// of the modifier, because V8 has defects with the modifier.
func TestECMAPropertySetsNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH")
	}
	jobs := propertySetJobs(t)
	// The translations and the Node runs share the work among the CPUs.
	workers := runtime.GOMAXPROCS(0)
	cases := make([]setCase, len(jobs))
	errs := make([]error, len(jobs))
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(jobs); i += workers {
				cases[i], errs[i] = newSetCase(jobs[i].pattern, jobs[i].complement, jobs[i].fold)
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	results := make([][][2]rune, workers)
	for w := range workers {
		wg.Go(func() {
			results[w], errs[w] = nodeSetResults(node, cases[w*len(cases)/workers:(w+1)*len(cases)/workers])
		})
	}
	wg.Wait()
	for w := range workers {
		if errs[w] != nil {
			t.Fatal(errs[w])
		}
		for i, r := range results[w] {
			switch c := cases[w*len(cases)/workers+i]; {
			case r[0] == -2:
				t.Errorf("%s (flags %s): Node rejects the pattern", c.Pattern, c.Flags)
			case r[0] >= 0:
				t.Errorf("%s (flags %s) matches %U; Node does not", c.Pattern, c.Flags, r[0])
			case r[1] >= 0:
				t.Errorf("%s (flags %s) does not match %U; Node does", c.Pattern, c.Flags, r[1])
			}
		}
	}
	t.Logf("%d property sets", len(cases))
}

// setJob holds the arguments of newSetCase.
type setJob struct {
	pattern, complement string
	fold                bool
}

// propertySetJobs returns the jobs of TestECMAPropertySetsNode: each property
// escape, alone, negated, and in a modifier group with i.
func propertySetJobs(t *testing.T) []setJob {
	t.Helper()
	var names []string
	for _, name := range binaryNames {
		if binaryProperty(name) != name {
			t.Errorf("binaryProperty(%q) = %q", name, binaryProperty(name))
		}
		names = append(names, name)
	}
	names = append(names, "LC")
	for name := range unicode.Categories {
		names = append(names, "gc="+name)
	}
	scripts := []string{"Unknown"}
	for name := range unicode.Scripts {
		scripts = append(scripts, name)
	}
	slices.Sort(names)
	slices.Sort(scripts)
	var jobs []setJob
	// Under i, [^A] matches the code points that do not fold to a code point
	// of A, which is the complement of A under i.
	for _, name := range names {
		p, n := `\p{`+name+`}`, `\P{`+name+`}`
		jobs = append(jobs, setJob{p, n, false}, setJob{n, p, false}, setJob{p, `[^` + p + `]`, true}, setJob{n, `[^` + n + `]`, true})
	}
	for _, name := range scripts {
		sc, scx := `\p{sc=`+name+`}`, `\p{scx=`+name+`}`
		jobs = append(jobs,
			setJob{sc, `[\P{sc=` + name + `}]`, false}, setJob{sc, `[^` + sc + `]`, true},
			setJob{scx, `[^` + scx + `]`, false}, setJob{`\P{scx=` + name + `}`, `[^\P{scx=` + name + `}]`, true})
	}
	return jobs
}

// nodeSetResults returns, for each case, the first code point that the
// pattern does not match in Node, then the first code point that the
// complement does not match, or -1. It returns -2 for a pattern that Node
// rejects.
func nodeSetResults(node string, cases []setCase) ([][2]rune, error) {
	input, err := json.Marshal(cases)
	if err != nil {
		return nil, err
	}
	// Each loop has one class, so V8 does not backtrack.
	const script = `
const cases = JSON.parse(require("fs").readFileSync(0, "utf8"));
const text = (ranges) => {
  const parts = [];
  let chunk = [];
  for (const [lo, hi] of ranges) {
    for (let c = lo; c <= hi; c++) {
      chunk.push(c);
      if (chunk.length === 4096) { parts.push(String.fromCodePoint(...chunk)); chunk = []; }
    }
  }
  parts.push(String.fromCodePoint(...chunk));
  return parts.join("");
};
const first = (pattern, flags, s) => {
  const n = new RegExp("^(?:" + pattern + ")*", flags).exec(s)[0].length;
  return n === s.length ? -1 : s.codePointAt(n);
};
const out = [];
for (const c of cases) {
  try {
    out.push([first(c.Pattern, c.Flags, text(c.Inside)), first(c.Complement, c.Flags, text(c.Outside))]);
  } catch (e) {
    out.push([-2, -2]);
  }
}
console.log(JSON.stringify(out));
`
	cmd := exec.Command(node, "-e", script)
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var results [][2]rune
	if err := json.Unmarshal(out, &results); err != nil {
		return nil, err
	}
	if len(results) != len(cases) {
		return nil, fmt.Errorf("node returned %d results for %d cases", len(results), len(cases))
	}
	return results, nil
}

// TestECMAOtherSpace checks that otherSpace, the class body of \S, holds
// exactly the code points that space does not.
func TestECMAOtherSpace(t *testing.T) {
	var sets []runeSet
	for _, pattern := range []string{`[\s]`, `[\S]`, `\S`} {
		set, err := translatedSet(pattern)
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, set)
	}
	if !slices.Equal(sets[1], intersect(sets[0].complement(), scalars)) {
		t.Error(`[\S] is not the complement of [\s]`)
	}
	if !slices.Equal(sets[1], sets[2]) {
		t.Error(`[\S] differs from \S`)
	}
}
