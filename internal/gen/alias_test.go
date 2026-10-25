package gen

import (
	"strings"
	"testing"
)

// TestBuiltinAliases checks the aliases that go-playground registers itself.
// An OR group reports its last alias, or else its expanded rules.
func TestBuiltinAliases(t *testing.T) {
	src := "package sample\ntype Input struct {\n" +
		"A string `velo:\"iscolor\"`\n" +
		"B string `velo:\"numeric|iscolor\"`\n" +
		"C string `velo:\"iscolor|numeric\"`\n" +
		"}"
	code, err := generate([]byte(src), []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`velo.Color(v.A)`, `Path: "/A", Rule: "iscolor"}`,
		`(velo.Numeric(v.B)) || (velo.HexColor(v.B))`, `Path: "/B", Rule: "iscolor"}`,
		`Path: "/C", Rule: "hexcolor|rgb|rgba|hsl|hsla|cmyk|numeric"}`,
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
	src = "package sample\ntype Input struct { N string `velo:\"numeric|iscolor=1\"` }"
	if _, err := generate([]byte(src), []string{"Input"}, "velo"); err == nil || !strings.Contains(err.Error(), "iscolor takes no argument") {
		t.Fatalf("argument of a built-in alias: %v", err)
	}
}
