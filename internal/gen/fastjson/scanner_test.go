package fastjson

import (
	"strings"
	"testing"
)

func TestNumber(t *testing.T) {
	for src, want := range map[string]string{
		"0": "0", "-0": "-0", "7,": "7", "12.5e+3}": "12.5e+3", "1E5": "1E5", "-0.25": "-0.25",
	} {
		p := veloJSONScanner{src: src}
		if got, ok := p.number(); !ok || got != want {
			t.Errorf("number(%q) = %q, %t", src, got, ok)
		}
	}
	for _, src := range []string{"", "-", "01", "1.", "1e", "1e+", ".5", "+1", "x"} {
		p := veloJSONScanner{src: src}
		if got, ok := p.number(); ok {
			t.Errorf("number(%q) = %q, want failure", src, got)
		}
	}
}

func TestInteger(t *testing.T) {
	for src, want := range map[string]int64{
		"0": 0, "-0": 0, "7,": 7, "-42}": -42,
		"9223372036854775807": 1<<63 - 1, "-9223372036854775808": -1 << 63,
	} {
		p := veloJSONScanner{src: src}
		if got, ok := p.int64(); !ok || got != want {
			t.Errorf("int64(%q) = %d, %t", src, got, ok)
		}
	}
	// The scanner leaves fractions, exponents, overflow, and more than 19
	// digits to encoding/json/v2.
	for _, src := range []string{
		"", "-", "01", "-01", "1.5", "1e3", "1E3", "+1", "x",
		"9223372036854775808", "-9223372036854775809", "10000000000000000000",
	} {
		p := veloJSONScanner{src: src}
		if got, ok := p.int64(); ok {
			t.Errorf("int64(%q) = %d, want failure", src, got)
		}
	}
	p := veloJSONScanner{src: "9999999999999999999"}
	if n, negative, ok := p.integer(); !ok || negative || n != 9999999999999999999 {
		t.Errorf("integer = %d, %t, %t", n, negative, ok)
	}
}

func TestString(t *testing.T) {
	for src, want := range map[string]string{`"abc"`: "abc", `""`: "", `"é"`: "é", "\"\x7f\"": "\x7f"} {
		p := veloJSONScanner{src: src}
		if got, ok := p.string(); !ok || got != want || !p.end() {
			t.Errorf("string(%q) = %q, %t", src, got, ok)
		}
	}
	// The scanner leaves escapes, control characters, and invalid UTF-8 to
	// encoding/json/v2.
	for _, src := range []string{`"a\"b"`, "\"\\" + "u00e9\"", "\"\x01\"", "\"\xff\"", `"abc`, `abc`} {
		p := veloJSONScanner{src: src}
		if got, ok := p.string(); ok {
			t.Errorf("string(%q) = %q, want failure", src, got)
		}
	}
}

func TestObject(t *testing.T) {
	p := veloJSONScanner{src: " { \"a\" : 1 ,\n\"b\":null, \"c\": true}\t"}
	if more, ok := p.open('{', '}'); !more || !ok || !key(&p, "a") {
		t.Fatal("field a")
	}
	// Generated code calls null before each value, which skips the space.
	if p.null() {
		t.Fatal("null a")
	}
	if n, ok := p.number(); !ok || n != "1" || !next(&p, '}') {
		t.Fatal("value of a")
	}
	if name, ok := p.name(); !ok || name != "b" || !p.null() || !next(&p, '}') {
		t.Fatal("member b")
	}
	if !key(&p, "c") {
		t.Fatal("field c")
	}
	if p.null() {
		t.Fatal("null c")
	}
	if v, ok := p.boolean(); !ok || !v || next(&p, '}') || !p.end() {
		t.Fatal("member c")
	}
}

// TestObjectErrors checks that the scanner rejects another member name and
// an incomplete value.
func TestObjectErrors(t *testing.T) {
	for _, src := range []string{`{"ab":1}`, `{"b":1}`, `{"a" 1}`, `{a:1}`, `{"a`} {
		p := veloJSONScanner{src: src}
		if p.take('{') && key(&p, "a") {
			t.Errorf("field a in %s", src)
		}
	}
	p := veloJSONScanner{src: "fals"}
	if _, ok := p.boolean(); ok {
		t.Error("boolean(fals)")
	}
}

// key reports whether the member name name and its colon follow.
func key(p *veloJSONScanner, name string) bool {
	got, ok := p.key(len(name))
	return ok && got == name
}

// next reports whether another member or element follows, and fails the
// test if neither a comma nor end follows.
func next(p *veloJSONScanner, end byte) bool {
	more, ok := p.next(end)
	if !ok {
		panic("no separator at " + p.src[p.pos:])
	}
	return more
}

func TestArray(t *testing.T) {
	for src, want := range map[string]int{"[]": 0, " [ ] ": 0, "[1]": 1, "[ 1 , 2 ]": 2, "[1,2,3]": 3} {
		p := veloJSONScanner{src: src}
		more, ok := p.open('[', ']')
		n := 0
		// Generated code calls null before each value, which skips the space.
		for ok && more && !p.null() {
			if _, ok = p.number(); !ok {
				break
			}
			n++
			more, ok = p.next(']')
		}
		if !ok || n != want || !p.end() {
			t.Errorf("%q: %d elements, %t", src, n, ok)
		}
	}
	for _, src := range []string{"[1,]", "[,1]", "[1 2]", "[1}", "{1]", "[1"} {
		p := veloJSONScanner{src: src}
		more, ok := p.open('[', ']')
		for ok && more {
			p.space()
			if _, ok = p.number(); ok {
				more, ok = p.next(']')
			}
		}
		if ok && p.end() {
			t.Errorf("%q accepted", src)
		}
	}
}

func TestHelpers(t *testing.T) {
	var p *[2]int
	veloJSONNew(&p)
	if p == nil || *p != [2]int{} {
		t.Fatal("veloJSONNew", p)
	}
	var box *[2]int
	if b := veloJSONBox(&box); b != box || b == nil || veloJSONBox(&box) != b {
		t.Fatal("veloJSONBox", b, box)
	}
	var s []string
	veloJSONEmpty(&s)
	if s == nil || len(s) != 0 {
		t.Fatal("veloJSONEmpty", s)
	}
	for i := range 5 {
		*veloJSONAppend(&s) = string(rune('a' + i))
	}
	if strings.Join(s, "") != "abcde" {
		t.Fatal("veloJSONAppend", s)
	}
}
