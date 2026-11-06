package gen

import "testing"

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
