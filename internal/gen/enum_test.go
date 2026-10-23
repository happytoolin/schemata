package gen

import (
	"strings"
	"testing"
)

func TestEnumGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Level uint8\n" +
		"type Input struct {\n" +
		"Count int `velo:\"oneof=-1|0|7\"`\n" +
		"Level Level `velo:\"oneof=1|255\"`\n" +
		"Small *int8 `velo:\"noneof=-128|127\"`\n" +
		"Big uint64 `velo:\"oneof=18446744073709551615\"`\n" +
		"Color string `velo:\"oneofci=red|green\"`\n" +
		"Name string `velo:\"noneofci=admin|root\"`\n" +
		"Kind string `velo:\"noneof=a b|c\"`\n" +
		"Codes []uint16 `velo:\"dive,oneof=200|404\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"v.Count == -1 || v.Count == 0 || v.Count == 7", "uint64(v.Level) == 1 || uint64(v.Level) == 255",
		"if v.Small != nil && (int64((*v.Small)) == -128 || int64((*v.Small)) == 127) {", "v.Big == 18446744073709551615",
		`strings.EqualFold(v.Color, "red") || strings.EqualFold(v.Color, "green")`,
		`if strings.EqualFold(v.Name, "admin") || strings.EqualFold(v.Name, "root") {`,
		`if v.Kind == "a b" || v.Kind == "c" {`, "uint64(v.Codes[veloIndex", `import "strings"`,
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestEnumGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { N int `velo:\"oneof=red\"` }",
		"type Input struct { N int `velo:\"oneof=05\"` }",
		"type Input struct { N int `velo:\"oneof=+5\"` }",
		"type Input struct { N int `velo:\"oneof=-0\"` }",
		"type Input struct { N int8 `velo:\"oneof=128\"` }",
		"type Input struct { N uint `velo:\"noneof=-1\"` }",
		"type Input struct { N int `velo:\"oneofci=1\"` }",
		"type Input struct { N float64 `velo:\"oneof=1\"` }",
		"type Input struct { N bool `velo:\"noneof=true\"` }",
		"import \"time\"; type Input struct { N time.Duration `velo:\"oneof=1\"` }",
		"type Input struct { N string `velo:\"oneof=a||b\"` }",
		"type Input struct { N string `velo:\"noneofci\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported enum rule: %s", src)
		}
	}
}
