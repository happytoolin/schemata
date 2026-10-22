package gen

import (
	"strings"
	"testing"
)

func TestCrossFieldGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Name string\n" +
		"type Inner struct { Text string; Count int; Small int8; Ratio float32; Flag bool; Items []string; Tags map[string]int }\n" +
		"type Input struct {\n" +
		"Inner *Inner `velo:\"-\"`\n" +
		"Text Name `velo:\"gtcsfield=Inner.Text\"`\n" +
		"Count int `velo:\"ltecsfield=Inner.Count\"`\n" +
		"Small int8 `velo:\"eqcsfield=Inner.Small\"`\n" +
		"Ratio float32 `velo:\"gtecsfield=Inner.Ratio\"`\n" +
		"Flag bool `velo:\"necsfield=Inner.Flag\"`\n" +
		"Items []int `velo:\"gtcsfield=Inner.Items\"`\n" +
		"Tags map[string]string `velo:\"eqcsfield=Inner.Tags\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"(v.Inner != nil) && string(v.Text) > v.Inner.Text", "(v.Inner != nil) && v.Count <= v.Inner.Count",
		"(v.Inner != nil) && int64(v.Small) == int64(v.Inner.Small)",
		"(v.Inner != nil) && float64(v.Ratio) >= float64(v.Inner.Ratio)", "!(v.Inner != nil) || v.Flag != v.Inner.Flag",
		"(v.Inner != nil) && len(v.Items) > len(v.Inner.Items)", "(v.Inner != nil) && len(v.Tags) == len(v.Inner.Tags)",
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestCrossFieldGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { Value int `velo:\"eqcsfield=Other\"`; Other int64 }",
		"type Input struct { Value int8 `velo:\"eqcsfield=Other\"`; Other int16 }",
		"type Input struct { Value bool `velo:\"gtcsfield=Other\"`; Other bool }",
		"type Input struct { Value []int `velo:\"eqcsfield=Other\"`; Other map[int]int }",
		"type Input struct { Value string `velo:\"necsfield=Missing\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported cross-struct rule: %s", src)
		}
	}
}
