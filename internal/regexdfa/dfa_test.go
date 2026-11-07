package regexdfa

import (
	"errors"
	"math"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
)

var testExprs = []string{
	`^abc`, `^abc$`, `^$`, `^`, `^a*$`, `^a*`, `^(a|b)*c$`, `^(?:a|ab|abc)$`, `^(?:a|ab|abc)`,
	`^(?i)k$`, `^(?i)straße$`, `^(?i)[a-z]+$`, `^(?s).$`, `^.$`, `^.*$`, `^(?s).*$`, `^[^a]$`, `^[^\n]*$`,
	`^\p{L}+$`, `^[\p{L}\d]+$`, `^\d{1,3}(?:\.\d{1,3}){3}$`, `^[\x{00A0}-\x{D7FF}]+$`, `^\x{FFFD}$`, `^[^\x{FFFD}]$`,
	`^a$b`, `^(?:a$|b)c?$`, `^(?:$|a)`, `^(a)(b)?(c)*$`, `^(?U)a+?b$`, `^a{2,4}$`, `^(?:ab){0,3}$`, `^\x00$`, `^\x7f\x{80}$`,
}

var testAlphabet = []string{
	"a", "b", "c", "k", "K", "s", "S", "A", "z", "0", "9", ".", "\n", "\r", "\x00", "\x7f", "\x80", "\xbf", "\xc0", "\xc3", "\xe2", "\xf0", "\xff",
	"é", "ß", "ẞ", "K", "ſ", "�", "中", "😀", " ", "퟿", "豈",
}

func TestMatchStringAgreesWithRegexp(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, expr := range testExprs {
		d, err := Compile(expr, 4096, math.MaxInt)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		re := regexp.MustCompile(expr)
		for range 20_000 {
			var b strings.Builder
			for range rng.IntN(8) {
				b.WriteString(testAlphabet[rng.IntN(len(testAlphabet))])
			}
			s := b.String()
			if got, want := d.MatchString(s), re.MatchString(s); got != want {
				t.Fatalf("%s on %q: got %v, want %v", expr, s, got, want)
			}
		}
	}
}

func TestCompileRejects(t *testing.T) {
	for _, expr := range []string{`abc`, `a|^b`, `^\b`, `^a\b`, `(?m)^a$`, `\Aa\z|b`} {
		if _, err := Compile(expr, 4096, math.MaxInt); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: err = %v, want ErrUnsupported", expr, err)
		}
	}
	if _, err := Compile(`^(a|b)*a(a|b){12}$`, 64, math.MaxInt); !errors.Is(err, ErrUnsupported) {
		t.Errorf("state limit: err = %v", err)
	}
	// Each of the 30 copies of \p{L} has its own runes.
	if _, err := Compile(`^(\p{L}|\d){30}`, 64, 1<<14); !errors.Is(err, ErrUnsupported) {
		t.Errorf("work limit: err = %v", err)
	}
	if _, err := Compile(`^(\p{L}|\d){30}`, 64, math.MaxInt); err != nil {
		t.Errorf("no work limit: err = %v", err)
	}
	if _, err := Compile(`^(`, 64, math.MaxInt); err == nil || errors.Is(err, ErrUnsupported) {
		t.Errorf("parse error: err = %v", err)
	}
}

func TestMatchStringAllocates(t *testing.T) {
	d, err := Compile(`^\p{L}+@[a-z]+$`, 64, math.MaxInt)
	if err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() { d.MatchString("héllo@example") }); n != 0 {
		t.Fatalf("allocations = %v", n)
	}
}

func FuzzMatchString(f *testing.F) {
	for _, expr := range testExprs {
		f.Add(expr, "abc")
		f.Add(expr, "é\xff中")
	}
	f.Fuzz(func(t *testing.T, expr, s string) {
		if len(expr) > 64 {
			t.Skip()
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			if _, err := Compile(expr, 256, math.MaxInt); err == nil {
				t.Fatalf("%q compiled here but not in regexp", expr)
			}
			t.Skip()
		}
		d, err := Compile(expr, 256, math.MaxInt)
		if err != nil {
			t.Skip()
		}
		if got, want := d.MatchString(s), re.MatchString(s); got != want {
			t.Fatalf("%q on %q: got %v, want %v", expr, s, got, want)
		}
	})
}
