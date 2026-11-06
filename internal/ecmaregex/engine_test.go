package ecmaregex

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// catastrophic takes exponential time on a run of a without a b.
const catastrophic = `^(?:a+)+(?=b)`

func TestECMAEngineLimit(t *testing.T) {
	for _, tc := range []struct {
		pattern, input   string
		matched, limited bool
	}{
		{catastrophic, strings.Repeat("a", 20) + "b", true, false},
		{catastrophic, strings.Repeat("a", 40) + "!", false, true},
		// A pattern without nested choices takes linear time.
		{`^(?:(?!ab).)*$`, strings.Repeat("a", 50000), true, false},
		{`(?<=a)b`, strings.Repeat("a", 100000), false, false},
		// Empty iterations up to the minimum count each take steps.
		{`(?:){99999999999999999999}`, "", false, true},
		{`(?:){5000}`, "", true, false},
		// Each start position takes a step.
		{`(?=b)`, strings.Repeat("a", 2*StepLimit), false, true},
	} {
		re, err := Compile(tc.pattern)
		if err != nil || re.prog == nil {
			t.Fatalf("%s: no backtracking program: %v", tc.pattern, err)
		}
		if matched, limited := re.Match(tc.input); matched != tc.matched || limited != tc.limited {
			t.Errorf("%s with %d bytes: %v, limited %v; want %v, limited %v", tc.pattern, len(tc.input), matched, limited, tc.matched, tc.limited)
		}
	}
}

// TestECMAEngineDepth checks that the parser, the compiler, and the matcher
// have no recursion, so a pattern at the nesting limit does not overflow the
// stack, and that a deeper pattern is a syntax error, as in regexp/syntax.
func TestECMAEngineDepth(t *testing.T) {
	const depth = maxNesting
	for _, pattern := range []string{
		strings.Repeat("(?=", depth) + "a" + strings.Repeat(")", depth),
		strings.Repeat("(?<=", depth-1) + "(a)" + strings.Repeat(")", depth-1) + `\1`,
		strings.Repeat("(", depth) + "a" + strings.Repeat(")?", depth) + `\1`,
	} {
		re, err := Compile(pattern)
		if err != nil || re.prog == nil {
			t.Fatalf("%.20s...: no backtracking program: %v", pattern, err)
		}
		if matched, limited := re.Match("aa"); !matched || limited {
			t.Errorf("%.20s... with aa: %v, limited %v", pattern, matched, limited)
		}
	}
	for _, pattern := range []string{
		strings.Repeat("(?:", depth+1) + "a" + strings.Repeat(")", depth+1),
		strings.Repeat("(?=", depth+1) + strings.Repeat(")", depth+1),
	} {
		if _, err := Compile(pattern); err == nil || !strings.Contains(err.Error(), "nests too deeply") {
			t.Errorf("%.20s...: %v, want a nesting error", pattern, err)
		}
		if Valid(pattern) {
			t.Errorf("%.20s...: Valid accepts a pattern past the nesting limit", pattern)
		}
	}
}

// TestECMAEngineMemoryLimit checks that memoryLimit stops a match without
// a step limit, and that machine.bytes counts the sizes of a 64-bit
// platform.
func TestECMAEngineMemoryLimit(t *testing.T) {
	re, err := Compile(`^(?:a|b)*(?=c)`)
	if err != nil || re.prog == nil {
		t.Fatalf("no backtracking program: %v", err)
	}
	for _, tc := range []struct {
		length  int
		limited bool
	}{{50000, false}, {100000, true}} {
		if matched, _, limited := re.prog.match(strings.Repeat("a", tc.length), math.MaxInt); matched || limited != tc.limited {
			t.Errorf("%d bytes: %v, limited %v; want limited %v", tc.length, matched, limited, tc.limited)
		}
	}
	if strconv.IntSize == 64 {
		for _, size := range [][2]uintptr{
			{reflect.TypeFor[choice]().Size(), 40},
			{reflect.TypeFor[undoEntry]().Size(), 16},
			{reflect.TypeFor[int]().Size(), 8},
		} {
			if size[0] != size[1] {
				t.Errorf("a backtrack entry has %d bytes; machine.bytes counts %d", size[0], size[1])
			}
		}
	}
}

// TestECMAEngineAllocations checks that a match needs no allocation once the
// pool holds a machine.
func TestECMAEngineAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	for _, tc := range [][2]string{
		{`^(?=.*\d)(?=.*[a-z])\S{6,}$`, "abc123"},
		{`(?<=(\w+))-\1`, "abc-abc"},
		{`^(?:(a)|b)+\1$`, "ababa"},
		{`(?m:^b$)`, "a\nb\nc"},
	} {
		re, err := Compile(tc[0])
		if err != nil || re.prog == nil {
			t.Fatalf("%s: no backtracking program: %v", tc[0], err)
		}
		if got := testing.AllocsPerRun(100, func() { re.Match(tc[1]) }); got != 0 {
			t.Errorf("%s: %v allocations", tc[0], got)
		}
	}
}

// FuzzECMAEngine runs the backtracking program of each valid pattern. The
// program must not panic, and its result must not change from run to run or
// with a larger step limit. For a pattern that RE2 runs, the program must
// agree with RE2 on a valid string.
func FuzzECMAEngine(f *testing.F) {
	for _, e := range readRegexCorpus(f).Matches {
		if len(e.Pattern)+len(e.Input) < 1000 {
			f.Add(e.Pattern, e.Input)
		}
	}
	f.Fuzz(checkECMAEngine)
}

// checkECMAEngine is the fuzz function of FuzzECMAEngine.
func checkECMAEngine(t *testing.T, pattern, input string) {
	prog, err := compileECMAProgram(pattern)
	if valid := Valid(pattern); valid != (err == nil) {
		t.Fatalf("pattern %q: Valid %v; compileECMAProgram %v", pattern, valid, err)
	}
	if err != nil {
		return
	}
	const limit = 20000
	matched, _, limited := prog.match(input, limit)
	if again, _, againLimited := prog.match(input, limit); again != matched || againLimited != limited {
		t.Fatalf("pattern %q, input %q: %v, limited %v; then %v, limited %v", pattern, input, matched, limited, again, againLimited)
	}
	if limited {
		if _, _, limited := prog.match(input, limit/2); !limited {
			t.Fatalf("pattern %q, input %q: a smaller limit does not stop the match", pattern, input)
		}
		return
	}
	if again, _, limited := prog.match(input, 2*limit); again != matched || limited {
		t.Fatalf("pattern %q, input %q: %v; with a larger limit %v, limited %v", pattern, input, matched, again, limited)
	}
	re, err := Compile(pattern)
	if err != nil {
		t.Fatalf("pattern %q: %v", pattern, err)
	}
	if re.re != nil && utf8.ValidString(input) && re.re.MatchString(input) != matched {
		t.Fatalf("pattern %q, input %q: program %v; RE2 %v", pattern, input, matched, !matched)
	}
}
