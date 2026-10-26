package fastjson

import "testing"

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

func TestString(t *testing.T) {
	for src, want := range map[string]string{`"abc"`: "abc", `""`: "", `"é"`: "é"} {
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
	if !p.take('{') || !p.field("a") {
		t.Fatal("field a")
	}
	// Generated code calls null before each value, which skips the space.
	if p.null() {
		t.Fatal("null a")
	}
	if n, ok := p.number(); !ok || n != "1" || p.separator() != ',' {
		t.Fatal("value of a")
	}
	if name, ok := p.name(); !ok || name != "b" || !p.null() || p.separator() != ',' {
		t.Fatal("member b")
	}
	if !p.field("c") {
		t.Fatal("field c")
	}
	if p.null() {
		t.Fatal("null c")
	}
	if v, ok := p.boolean(); !ok || !v || p.separator() != '}' || !p.end() {
		t.Fatal("member c")
	}
	for _, src := range []string{`{"ab":1}`, `{"a" 1}`, `{a:1}`} {
		p := veloJSONScanner{src: src}
		if p.take('{') && p.field("a") {
			t.Errorf("field a in %s", src)
		}
	}
	p = veloJSONScanner{src: "fals"}
	if _, ok := p.boolean(); ok {
		t.Error("boolean(fals)")
	}
}
