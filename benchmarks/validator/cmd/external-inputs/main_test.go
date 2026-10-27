package main

import (
	"slices"
	"testing"
)

func TestLiterals(t *testing.T) {
	for _, tc := range []struct {
		lang, src string
		want      []string
	}{
		{"go", "x := \"a\\tb\" + `raw\\n` // \"comment\"\n/* \"block\" */ y := 'c'", []string{"a\tb", `raw\n`}},
		{"js", "f(\"a\", 'b\\n') // \"c\"\n/* \"d\" */ `t${x}` + `plain`", []string{"a", "b\n", "plain"}},
		{"js", `"\uD800" + "\u{1F600}" + "\x41\101"`, []string{"\xed\xa0\x80", "😀", "AA"}},
		{"ts", "const x: Map<string, 'a' | \"b\"> = new Map(); // \"c\"", []string{"a", "b"}},
		{"java", `assertTrue(isValid("aA")); /* "b" */ char c = 'c';`, []string{"aA", "c"}},
		{"python", "r\"a\\d\" + b'x' + f\"{y}\" + \"\"\"multi\nline\"\"\" # \"c\"\n'\\q'", []string{`a\d`, "x", "multi\nline", `\q`}},
		{"rust", `let s = "a\u{41}\x41";`, []string{"aAA"}},
		{"rust", `let r = r#"b"c"#; let rr = r##"#"d"#"##;`, []string{`b"c`, `#"d"#`}},
		{"rust", `fn f<'a>(x: &'a str) -> char { '"' } let q = '\''; let e = "e";`, []string{"e"}},
		{"rust", `/* outer /* "inner" */ "still comment" */ "f" // "g"`, []string{"f"}},
		{"rust", `b"g\xff" br"\n" r#type "h\
		   i"`, []string{"g\xff", `\n`, "hi"}},
		{"rust", `"bad \q escape" "ok"`, []string{"ok"}},
	} {
		got, err := literals("x", []byte(tc.src), tc.lang)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s %q: got %q, %v, want %q", tc.lang, tc.src, got, err, tc.want)
		}
	}
	if _, err := literals("x", nil, "php"); err == nil {
		t.Error("no error for an unknown language")
	}
}
