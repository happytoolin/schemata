package velo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math"
	"math/rand/v2"
	"regexp"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/happytoolin/velo/internal/regexdfa"
)

// regexExprs returns the string constants of regexes.go and the postcode
// patterns.
func regexExprs(t testing.TB) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "regexes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var exprs []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Values) != 1 {
			return true
		}
		if lit, ok := spec.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			expr, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			exprs = append(exprs, expr)
		}
		return true
	})
	if len(exprs) < 50 {
		t.Fatalf("found %d expressions", len(exprs))
	}
	return slices.Concat(exprs, slices.Sorted(maps.Values(postcodePatterns)))
}

// regexMatcher pairs the matcher of an expression with regexp.
type regexMatcher struct {
	expr string
	lazy *lazyRegexp
	re   *regexp.Regexp
}

func regexMatchers(t testing.TB) []regexMatcher {
	t.Helper()
	var matchers []regexMatcher
	for _, expr := range regexExprs(t) {
		matchers = append(matchers, regexMatcher{expr, &lazyRegexp{expr: expr}, regexp.MustCompile(expr)})
	}
	return matchers
}

// generate walks prog at random, so most results match.
func generate(rng *rand.Rand, prog *syntax.Prog) string {
	var b strings.Builder
	pc := uint32(prog.Start)
	for range 300 {
		in := &prog.Inst[pc]
		switch in.Op {
		case syntax.InstMatch, syntax.InstFail:
			return b.String()
		case syntax.InstAlt, syntax.InstAltMatch:
			pc = in.Out
			if rng.IntN(2) == 0 {
				pc = in.Arg
			}
		case syntax.InstRune, syntax.InstRune1, syntax.InstRuneAny, syntax.InstRuneAnyNotNL:
			if len(in.Rune) == 1 {
				b.WriteRune(in.Rune[0])
			} else if len(in.Rune) > 1 {
				i := rng.IntN(len(in.Rune)/2) * 2
				b.WriteRune(in.Rune[i] + rune(rng.IntN(int(in.Rune[i+1]-in.Rune[i])+1)))
			}
			pc = in.Out
		default:
			pc = in.Out
		}
	}
	return b.String()
}

func TestRegexMatchesAgreeWithRegexp(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	mutations := []string{"a", "Z", "0", "-", ".", "@", " ", "\n", "\x00", "\x80", "\xc3", "\xff", "é", "�", "中", "😀", "K", "ſ"}
	for _, m := range regexMatchers(t) {
		parsed, err := syntax.Parse(m.expr, syntax.Perl)
		if err != nil {
			t.Fatal(err)
		}
		prog, err := syntax.Compile(parsed.Simplify())
		if err != nil {
			t.Fatal(err)
		}
		for range 3000 {
			s := generate(rng, prog)
			switch i := rng.IntN(max(len(s), 1)); rng.IntN(4) {
			case 0:
				s = s[:i] + mutations[rng.IntN(len(mutations))] + s[min(i+1, len(s)):]
			case 1:
				s = s[:i]
			case 2:
				s += mutations[rng.IntN(len(mutations))]
			}
			if got, want := m.lazy.MatchString(s), m.re.MatchString(s); got != want {
				t.Fatalf("%s on %q: got %v, want %v", m.expr, s, got, want)
			}
		}
	}
}

// A few expressions use regexp, because an alternative of each is not anchored
// at the start of the text.
func TestRegexFallbacks(t *testing.T) {
	fallbacks := 0
	for _, expr := range regexExprs(t) {
		if _, err := regexdfa.Compile(expr, maxRegexStates, math.MaxInt); err != nil {
			fallbacks++
		}
	}
	if fallbacks > 6 {
		t.Errorf("%d expressions use regexp", fallbacks)
	}
}

func FuzzRegexMatches(f *testing.F) {
	for _, s := range []string{"", "abc", "a@b.c", "a987fbc9-4bed-3078-cf07-9141ba07c9f3", "é\xff中", "0x52908400098527886E0F7030069857D2E4169EE7"} {
		f.Add(s)
	}
	matchers := regexMatchers(f)
	f.Fuzz(func(t *testing.T, s string) {
		for _, m := range matchers {
			if got, want := m.lazy.MatchString(s), m.re.MatchString(s); got != want {
				t.Fatalf("%s on %q: got %v, want %v", m.expr, s, got, want)
			}
		}
	})
}
