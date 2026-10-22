package gen

import (
	"strings"
	"testing"
)

func TestUniqueGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Item struct { Name string; Code *int8; Hidden int }\n" +
		"type Input struct {\n" +
		"Items []Item `velo:\"unique\"`\n" +
		"Pointers []*Item `velo:\"unique\"`\n" +
		"Names []Item `velo:\"unique=Name\"`\n" +
		"Codes [2]*Item `velo:\"unique=Code\"`\n" +
		"Left string `velo:\"unique=Right\"`\n" +
		"Right string\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		"velo.Unique(v.Items)", "velo.UniquePointers(v.Pointers)",
		"velo.UniqueBy(len(v.Names), func(veloIndex0 int) (string, bool) { return v.Names[veloIndex0].Name, true })",
		"func(veloIndex1 int) (key int64, ok bool) {",
		"if v.Codes[veloIndex1] != nil && v.Codes[veloIndex1].Code != nil {",
		"key, ok = int64((*v.Codes[veloIndex1].Code)), true",
		"v.Left != v.Right",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestUniqueGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Item struct { Tags []string }; type Input struct { N []Item `velo:\"unique\"` }",
		"type Item struct { Value any }; type Input struct { N []Item `velo:\"unique\"` }",
		"type Item struct { Name string }; type Input struct { N []Item `velo:\"unique=Missing\"` }",
		"type Item struct { Tags []string }; type Input struct { N []Item `velo:\"unique=Tags\"` }",
		"type Input struct { N []string `velo:\"unique=Name\"` }",
		"type Input struct { A string `velo:\"unique\"` }",
		"type Input struct { A string `velo:\"unique=B\"`; B int }",
		"type Role string; type Input struct { A Role `velo:\"unique=B\"`; B Role }",
		"type Input struct { A string `velo:\"unique=b\"`; b string }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported unique model: %s", src)
		}
	}
}

func TestCoverageShapes(t *testing.T) {
	src := []byte("package sample\n" +
		"type Child struct { Name string `velo:\"required\"` }\n" +
		"type Plain struct { Name string }\n" +
		"type Wrapper struct { note string }\n" +
		"type Input struct {\n" +
		"Shallow *Child `velo:\"structonly\"`\n" +
		"Skipped *Child `velo:\"omitempty,nostructlevel\"`\n" +
		"Flag bool `velo:\"boolean\"`\n" +
		"Count int8 `velo:\"number,numeric\"`\n" +
		"Grid [][]string `velo:\"min=1\"`\n" +
		"Plain []Plain `velo:\"max=3\"`\n" +
		"Text string `velo:\"excludesall=@ \"`\n" +
		"Wrapper Wrapper `velo:\"required\"`\n" +
		"hidden string\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		"if v.Shallow == nil {", `strings.ContainsAny(v.Text, "@ ")`, `v.Wrapper.note != ""`, "len(v.Grid) >= 1",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
	for _, unexpected := range []string{"v.Skipped == nil", "v.Shallow.Name", "v.Flag", "v.Count", "v.hidden"} {
		if strings.Contains(text, unexpected) {
			t.Errorf("unexpected %s", unexpected)
		}
	}
}
