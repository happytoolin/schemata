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
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		"v.Ratio != 0", "if float64(v.Small) != 0 {",
		"if !(v.Child.Name != \"\") {", "if v.Child.Name != \"\" {", "len(v.Child.Name) > 0",
		"if v.Other.Name != \"\" {", "len(v.Other.Name) > 0", "if !(v.Shallow.Name != \"\") {",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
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
		src := "package sample\ntype Child struct { Name string }\ntype Input struct { " + field + " }"
		if _, err := generate([]byte(src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted %s", field)
		}
	}
}
