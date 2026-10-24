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
		"return veloCheckInput(v)\n", `return veloValidateInput(v, "")`, `return veloAppendIssuesInput(dst, limit, start, v, "")`,
		"func veloCheckInput(v *Input) bool {", "if !veloCheckInput(v.Next) {", "if !veloCheckInput(&v.Children[veloIndex",
		"if !veloCheckInput(&veloValue", "if !veloCheckInput(v.Owner.Root) {",
		"func veloValidateInput(v *Input, veloPrefix string) error {", `veloValidateInput(v.Next, veloPrefix+"/Next"); veloErr != nil {`,
		`return velo.Issue{Path: veloPrefix + "/Name", Rule: "required"}`,
		"func veloAppendIssuesInput(dst []velo.Issue, limit, start int, v *Input, veloPrefix string) []velo.Issue {",
		`dst = veloAppendIssuesInput(dst, limit, start, v.Next, veloPrefix+"/Next")`,
	)
	// A model that only contains a recursive type checks it with the helper.
	requireGenerated(t, []byte("package sample\n"+
		"type Node struct { Name string `velo:\"required\"`; Next *Node }\n"+
		"type Input struct { Root *Node `velo:\"required\"` }"),
		"func (v *Input) Check() bool {", "if !(v.Root != nil) {", "if !veloCheckNode(v.Root.Next) {", `veloValidateNode(v.Root.Next, "/Root"+"/Next")`)
	// A recursive type without rules needs no dive.
	requireGenerated(t, []byte("package sample\n"+
		"type Tree struct { Name string; Children []Tree; Next *Tree }\n"+
		"type Input struct { Root Tree; ID string `velo:\"required\"` }"),
		"func veloCheckTree(v *Tree) bool {")
}

func TestPointerCollectionGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Tags *[]string `velo:\"required,min=1,unique,dive,max=3\"`\n" +
		"Scores *map[string]int `velo:\"omitempty,dive,min=1\"`\n" +
		"Grid *[2]int `velo:\"omitzero,dive,min=1\"`\n" +
		"}")
	requireGenerated(t, src,
		"v.Tags != nil", "v.Tags != nil && !(len((*v.Tags)) >= 1)", "velo.Unique((*v.Tags))", "(*v.Tags)[veloIndex",
		"if v.Scores != nil {", "range *v.Scores",
		"if v.Grid != nil && func() bool", "(*v.Grid)[veloIndex",
	)
}
