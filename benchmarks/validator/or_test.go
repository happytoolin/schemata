package compare

import (
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo/examples/rules"
)

func TestPaletteParity(t *testing.T) {
	for _, model := range []rules.Palette{
		{},
		{Color: "#fff", Accent: "abcd", Level: 5, Label: "a;b"},
		{Color: "rgb(1,2,3)", Accent: "#abc", Level: 1},
		{Color: "rgba(1,2,3,0.5)", Accent: "#abcde", Level: 7, Label: "a,b"},
		{Color: "red", Accent: "abc", Level: 4, Label: "|"},
	} {
		checkPalette(t, model)
	}
}

// FuzzOrRules compares OR groups with text, length, and integer
// alternatives, and the decoded comma and pipe escapes. Velo's length rules
// reject invalid UTF-8 by contract, so the length input is valid UTF-8.
func FuzzOrRules(f *testing.F) {
	f.Add("#fff", "abcd", 5, "a;b")
	f.Add("rgb(1,2,3)", "#abc", 1, "a,b")
	f.Add("rgba(0,0,0,1)", "", -1, "|")
	f.Fuzz(func(t *testing.T, color, accent string, level int, label string) {
		checkPalette(t, rules.Palette{Color: color, Accent: strings.ToValidUTF8(accent, "\uFFFD"), Level: level, Label: label})
	})
}

func checkPalette(t *testing.T, model rules.Palette) {
	t.Helper()
	if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
		t.Fatalf("%+v: velo=%v playground=%v", model, got, want)
	}
	if got, want := model.Check(), validate.Struct(&model) == nil; got != want {
		t.Fatalf("%+v: Check=%v playground=%v", model, got, want)
	}
}
