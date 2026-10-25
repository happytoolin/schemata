package velo

import (
	"encoding/json/v2"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// ecmaCatastrophic takes exponential time on a run of a without a b.
const ecmaCatastrophic = `^(?:a+)+(?=b)`

func TestECMAEngineLimit(t *testing.T) {
	for _, tc := range []struct {
		pattern, input   string
		matched, limited bool
	}{
		{ecmaCatastrophic, strings.Repeat("a", 20) + "b", true, false},
		{ecmaCatastrophic, strings.Repeat("a", 40) + "!", false, true},
		// A pattern without nested choices takes linear time.
		{`^(?:(?!ab).)*$`, strings.Repeat("a", 50000), true, false},
		{`(?<=a)b`, strings.Repeat("a", 100000), false, false},
		// Empty iterations up to the minimum count each take steps.
		{`(?:){99999999999999999999}`, "", false, true},
		{`(?:){5000}`, "", true, false},
		// Each start position takes a step.
		{`(?=b)`, strings.Repeat("a", 2*ecmaStepLimit), false, true},
	} {
		re, err := compileECMA(tc.pattern)
		if err != nil || re.prog == nil {
			t.Fatalf("%s: no backtracking program: %v", tc.pattern, err)
		}
		if matched, limited := re.match(tc.input); matched != tc.matched || limited != tc.limited {
			t.Errorf("%s with %d bytes: %v, limited %v; want %v, limited %v", tc.pattern, len(tc.input), matched, limited, tc.matched, tc.limited)
		}
	}
}

// TestECMAEngineDepth checks that the parser, the compiler, and the matcher
// have no recursion, so a deep pattern does not overflow the stack.
func TestECMAEngineDepth(t *testing.T) {
	const depth = 100000
	for _, tc := range []struct {
		pattern string
		limited bool
	}{
		{strings.Repeat("(?:", depth) + "a" + strings.Repeat(")", depth), false},
		{strings.Repeat("(", depth/10) + "a" + strings.Repeat(")?", depth/10), false},
		// The backtrack state of 100,000 optional capture groups passes
		// ecmaMemoryLimit.
		{strings.Repeat("(", depth) + "a" + strings.Repeat(")?", depth), true},
		{strings.Repeat("(?=", depth) + "a" + strings.Repeat(")", depth), false},
		{strings.Repeat("(?<=", depth) + "(a)" + strings.Repeat(")", depth) + `\1`, false},
	} {
		re, err := compileECMA(tc.pattern)
		if err != nil || re.prog == nil {
			t.Fatalf("%.20s...: no backtracking program: %v", tc.pattern, err)
		}
		if matched, limited := re.match("aa"); matched == tc.limited || limited != tc.limited {
			t.Errorf("%.20s... with aa: %v, limited %v", tc.pattern, matched, limited)
		}
	}
}

// TestECMAEngineMemoryLimit checks that ecmaMemoryLimit stops a match without
// a step limit, and that ecmaMachine.bytes counts the sizes of a 64-bit
// platform.
func TestECMAEngineMemoryLimit(t *testing.T) {
	re, err := compileECMA(`^(?:a|b)*(?=c)`)
	if err != nil || re.prog == nil {
		t.Fatalf("no backtracking program: %v", err)
	}
	for _, tc := range []struct {
		length  int
		limited bool
	}{{50000, false}, {100000, true}} {
		if matched, limited := re.prog.match(strings.Repeat("a", tc.length), math.MaxInt); matched || limited != tc.limited {
			t.Errorf("%d bytes: %v, limited %v; want limited %v", tc.length, matched, limited, tc.limited)
		}
	}
	if strconv.IntSize == 64 {
		for _, size := range [][2]uintptr{
			{reflect.TypeFor[ecmaChoice]().Size(), 40},
			{reflect.TypeFor[ecmaUndo]().Size(), 16},
			{reflect.TypeFor[int]().Size(), 8},
		} {
			if size[0] != size[1] {
				t.Errorf("a backtrack entry has %d bytes; ecmaMachine.bytes counts %d", size[0], size[1])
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
		re, err := compileECMA(tc[0])
		if err != nil || re.prog == nil {
			t.Fatalf("%s: no backtracking program: %v", tc[0], err)
		}
		if got := testing.AllocsPerRun(100, func() { re.match(tc[1]) }); got != 0 {
			t.Errorf("%s: %v allocations", tc[0], got)
		}
	}
}

// FuzzECMAEngine runs the backtracking program of each valid pattern. The
// program must not panic, and its result must not change from run to run or
// with a larger step limit. For a pattern that RE2 runs, the program must
// agree with RE2 on a valid string.
func FuzzECMAEngine(f *testing.F) {
	raw, err := os.ReadFile("testdata/ecma-regex-corpus.json")
	if err != nil {
		f.Fatal(err)
	}
	var corpus ecmaRegexCorpus
	if err := json.Unmarshal(raw, &corpus, json.MatchCaseInsensitiveNames(true)); err != nil {
		f.Fatal(err)
	}
	for _, e := range corpus.Matches {
		if len(e.Pattern)+len(e.Input) < 1000 {
			f.Add(e.Pattern, e.Input)
		}
	}
	f.Fuzz(func(t *testing.T, pattern, input string) {
		prog, err := compileECMAProgram(pattern)
		if valid := formatRegex(pattern); valid != (err == nil) {
			t.Fatalf("pattern %q: formatRegex %v; compileECMAProgram %v", pattern, valid, err)
		}
		if err != nil {
			return
		}
		const limit = 20000
		matched, limited := prog.match(input, limit)
		if again, againLimited := prog.match(input, limit); again != matched || againLimited != limited {
			t.Fatalf("pattern %q, input %q: %v, limited %v; then %v, limited %v", pattern, input, matched, limited, again, againLimited)
		}
		if limited {
			if _, limited := prog.match(input, limit/2); !limited {
				t.Fatalf("pattern %q, input %q: a smaller limit does not stop the match", pattern, input)
			}
			return
		}
		if again, limited := prog.match(input, 2*limit); again != matched || limited {
			t.Fatalf("pattern %q, input %q: %v; with a larger limit %v, limited %v", pattern, input, matched, again, limited)
		}
		re, err := compileECMA(pattern)
		if err != nil {
			t.Fatalf("pattern %q: %v", pattern, err)
		}
		if re.re != nil && utf8.ValidString(input) && re.re.MatchString(input) != matched {
			t.Fatalf("pattern %q, input %q: program %v; RE2 %v", pattern, input, matched, !matched)
		}
	})
}
