package gen

import (
	"fmt"
	"testing"
)

func TestRecursiveGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Owner struct { ID int `velo:\"min=1\"`; Root *Input }\n" +
		"type Input struct {\n" +
		"Name string `velo:\"required\"`\n" +
		"Next *Input\n" +
		"Children []Input `velo:\"max=2,dive\"`\n" +
		"Named map[string]Input `velo:\"dive\"`\n" +
		"Owner *Owner\n" +
		"}")
	requireGenerated(t, src,
		// The methods of a recursive model call its helpers.
		"return veloIsValidInput(v)\n", "return veloValidateInput(v, veloPathBuffer[:0])", "return veloValidateAllInput(nil, v, veloPathBuffer[:0])",
		"func veloIsValidInput(v *Input) bool {", "if !veloIsValidInput(v.Next) {", "if !veloIsValidInput(&v.Children[veloIndex",
		"if !veloIsValidInput(&veloValue", "if !veloIsValidInput(v.Owner.Root) {",
		"func veloValidateInput(v *Input, veloPath velo.Path) error {", `veloValidateInput(v.Next, append(veloPath, velo.PathText("/Next"))); veloErr != nil {`,
		// The path text is built only for an issue.
		`return velo.Issue{Path: veloPath.String() + "/Name", Rule: "required"}`,
		`append(veloPath, velo.PathText("/Children"), velo.PathIndex(veloIndex`,
		`append(veloPath, velo.PathText("/Named"), velo.PathKey(veloKey`,
		"func veloValidateAllInput(dst []velo.Issue, v *Input, veloPath velo.Path) []velo.Issue {",
		`dst = veloValidateAllInput(dst, v.Next, append(veloPath, velo.PathText("/Next")))`,
	)
	// A model that only contains a recursive type checks it with the helper.
	requireGenerated(t, []byte("package sample\n"+
		"type Node struct { Name string `velo:\"required\"`; Next *Node }\n"+
		"type Input struct { Root *Node `velo:\"required\"` }"),
		"func (v *Input) IsValid() bool {", "if v.Root == nil {", "if !veloIsValidNode(v.Root.Next) {", "var veloPathBuffer", `veloValidateNode(v.Root.Next, append(veloPathBuffer`, `velo.PathText("/Root/Next")))`)
	// A recursive type without rules needs no dive.
	requireGenerated(t, []byte("package sample\n"+
		"type Tree struct { Name string; Children []Tree; Next *Tree }\n"+
		"type Input struct { Root Tree; ID string `velo:\"required\"` }"),
		"func veloIsValidTree(v *Tree) bool {")
}

func TestPointerCollectionGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Tags *[]string `velo:\"required,min=1,unique,dive,max=3\"`\n" +
		"Scores *map[string]int `velo:\"omitempty,dive,min=1\"`\n" +
		"Grid *[2]int `velo:\"omitzero,dive,min=1\"`\n" +
		"}")
	requireGenerated(t, src,
		"v.Tags != nil", "v.Tags != nil && len((*v.Tags)) < 1", "velo.Unique((*v.Tags))", "(*v.Tags)[veloIndex",
		"if v.Scores != nil {", "range *v.Scores",
		"if v.Grid != nil && func() bool", "(*v.Grid)[veloIndex",
	)
}

// TestSharedTypeGeneration checks that a large nested type gets a helper.
// Each type holds the type below it twice, so inline checks would double at
// each level.
func TestSharedTypeGeneration(t *testing.T) {
	src := "package sample\ntype T0 struct { N int `velo:\"min=1\"` }\n"
	for i := 1; i <= 20; i++ {
		src += fmt.Sprintf("type T%d struct { A T%d; B *T%d }\n", i, i-1, i-1)
	}
	src += "type Input struct { R T20 }\n"
	code := requireGenerated(t, []byte(src),
		"func veloIsValidT7(v *T7) bool {", "if !veloIsValidT20(&v.R) {", "if !veloIsValidT19(&v.A) {", "if !veloIsValidT19(v.B) {",
		`veloValidateT20(&v.R, append(veloPathBuffer`, `veloValidateT19(v.B, append(veloPath, velo.PathText("/B")))`)
	if len(code) > 200_000 {
		t.Errorf("generated %d bytes; want the output to be linear in the types", len(code))
	}
}
