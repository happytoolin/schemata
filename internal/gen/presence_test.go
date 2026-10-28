package gen

import (
	"strings"
	"testing"
)

func TestPresenceGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Child struct { Name string `velo:\"required\"` }\n" +
		"type Input struct {\n" +
		"Ratio float64 `velo:\"required\"`\n" +
		"Small float32 `velo:\"omitempty,min=1\"`\n" +
		"Child Child `velo:\"required\"`\n" +
		"Other Child `velo:\"omitempty\"`\n" +
		"Shallow Child `velo:\"required,structonly\"`\n" +
		"Level Child `velo:\"nostructlevel\"`\n" +
		"}")
	text := requireGenerated(t, src,
		"v.Ratio == 0", "if float64(v.Small) != 0 {",
		"if v.Child.Name == \"\" {", "if v.Child.Name != \"\" {", "len(v.Child.Name) == 0",
		"if v.Other.Name != \"\" {", "len(v.Other.Name) == 0", "if v.Shallow.Name == \"\" {",
	)
	for _, unexpected := range []string{"len(v.Shallow.Name)", "v.Level.Name"} {
		if strings.Contains(text, unexpected) {
			t.Errorf("unexpected %s", unexpected)
		}
	}
}

func TestPresenceGenerationErrors(t *testing.T) {
	for _, field := range []string{
		"Value string `velo:\"structonly\"`",
		"Value *string `velo:\"structonly\"`",
		"Value *Child `velo:\"structonly,required\"`",
		"Value []Child `velo:\"nostructlevel\"`",
		"Value Child `velo:\"structonly,required\"`",
		"Value Child `velo:\"structonly=1\"`",
		"Value Child `velo:\"required=1\"`",
	} {
		requireRejected(t, "type Child struct { Name string }\ntype Input struct { "+field+" }")
	}
}

// TestNilPointerFirstRule checks the go-playground nil pointer contract: a
// nil pointer fails its first rule and skips the others, unless the first
// rule checks nil itself.
func TestNilPointerFirstRule(t *testing.T) {
	src := []byte("package sample\n" +
		"func isNil(p *string) bool { return p == nil }\n" +
		"type Input struct {\n" +
		"Min *int `velo:\"min=1,max=3\"`\n" +
		"Tags *[]string `velo:\"dive,min=1\"`\n" +
		"Slice []int `velo:\"required\"`\n" +
		"Listed *[]int `velo:\"required\"`\n" +
		"Optional *int `velo:\"omitnil,min=1\"`\n" +
		"Required *int `velo:\"required,min=1\"`\n" +
		"Mode string\n" +
		"When *int `velo:\"required_if=Mode on,min=1\"`\n" +
		"Func *string `velo:\"func=isNil,min=1\"`\n" +
		"}")
	text := requireGenerated(t, src,
		"if v.Min == nil {\n\t\treturn false\n\t}\n\tif v.Min != nil {\n\t\tif (*v.Min) < 1 || (*v.Min) > 3 {",
		"if v.Tags == nil {\n\t\treturn false\n\t}",
		// required accepts an empty non-nil slice, as in go-playground.
		"if v.Slice == nil {",
		"if v.Listed == nil || *v.Listed == nil {",
		"if v.Optional != nil {\n\t\tif (*v.Optional) < 1 {",
		"if v.Required != nil && (*v.Required) < 1 {",
		"if v.When != nil && (*v.When) < 1 {",
		"if !isNil(v.Func) {", "if v.Func != nil && veloLength",
	)
	for _, unexpected := range []string{"len(v.Slice)", "if v.Optional == nil {", "if v.When == nil {", "if v.Func == nil {"} {
		if strings.Contains(text, unexpected) {
			t.Errorf("unexpected %s", unexpected)
		}
	}
	// ValidateAll reports one issue, the first rule, for a nil pointer.
	if !strings.Contains(text, "if v.Min == nil {\n\t\tdst = append(dst, velo.Issue{Path: \"/Min\", Rule: \"min\"})\n\t}\n\tif v.Min != nil {") {
		t.Error("missing the first rule issue of a nil pointer")
	}
}
