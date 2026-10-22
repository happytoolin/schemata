package gen

import (
	"strings"
	"testing"
)

func TestArrayGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Item struct { Name string `velo:\"required\"` }\n" +
		"type Input struct {\n" +
		"Codes [3]string `velo:\"required,len=3,unique,dive,max=4\"`\n" +
		"Items [2]Item `velo:\"omitempty,dive\"`\n" +
		"Grid [2][2]int `velo:\"dive,dive,min=1\"`\n" +
		"Note string `velo:\"required_if=Codes 3\"`\n" +
		"Values map[string][2]*int `velo:\"dive,omitzero,dive,required\"`\n" +
		"Ratios [2]float32 `velo:\"unique\"`\n" +
		"Picks [2]*int `velo:\"unique\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"len(v.Codes) == 3", "velo.Unique(v.Codes[:])", "velo.Unique(v.Ratios[:])", "velo.UniquePointers(v.Picks[:])", `v.Note != ""`,
		"for veloIndex", "v.Codes[veloIndex", "v.Items[veloIndex", "v.Grid[veloIndex",
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestArrayGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { N [3]int `velo:\"min=-1\"` }",
		"type Input struct { N [3]int `velo:\"oneof=1\"` }",
		"type Input struct { N [3]**int `velo:\"unique\"` }",
		"type Input struct { N [3]int `velo:\"dive=1\"` }",
		"type Item struct { Name string `velo:\"required\"` }; type Input struct { N [3]Item }",
		"type Item struct { Name string `velo:\"required\"` }; type Input struct { N [2][]Item }",
		"type Input struct { N *[3]int }",
		"type Input struct { N [2]any `velo:\"required\"` }",
		"type Input struct { N [2]any `velo:\"omitempty\"` }",
		"type Input struct { A [3]int; B string `velo:\"required_if=A nil\"` }",
		"type Input struct { A [3]int; B string `velo:\"required_if=A -1\"` }",
		"type Input struct { M [3]int; N [3]int `velo:\"eqfield=M\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported array model: %s", src)
		}
	}
}
