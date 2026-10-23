package gen

import (
	"strings"
	"testing"
)

func TestOrGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Color string `velo:\"rgb|rgba\"`\n" +
		"Code string `velo:\"omitempty,hexcolor|len=4\"`\n" +
		"Level int `velo:\"eq=1|gte=5,eq=1|lt=7\"`\n" +
		"Range int `velo:\"min=5|max=3\"`\n" +
		"Name *string `velo:\"email|uuid\"`\n" +
		"Keys map[string]string `velo:\"dive,keys,eq=a|eq=b,endkeys\"`\n" +
		"Text string `velo:\"excludesall=0x2C0x7C\"`\n" +
		"Pick string `velo:\"oneof=a0x7Cb|c\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"(velo.RGB(v.Color)) || (velo.RGBA(v.Color))", `Rule: "rgb|rgba"`,
		"(velo.HexColor(v.Code)) || (veloLength", `Rule: "hexcolor|len=4"`,
		"(v.Level == 1) || (v.Level >= 5)", "(v.Level == 1) || (v.Level < 7)", `Rule: "eq=1|lt=7"`,
		"(v.Range >= 5) || (v.Range <= 3)",
		"v.Name != nil && !((velo.Email((*v.Name))) || (velo.UUID((*v.Name))))",
		`(veloKey`, `Rule: "eq=a|eq=b"`, `if strings.ContainsAny(v.Text, ",|") {`, `v.Pick == "a|b" || v.Pick == "c"`,
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestOrGenerationErrors(t *testing.T) {
	for _, tag := range []string{
		"omitempty|rgb", "rgb|omitempty", "required|rgb", "isdefault|rgb", "dive|rgb", "rgb|oneof=a|b",
		"rgb|", "|rgb", "rgb||rgba", "eq=|eq=blue", "rgb|unknown", "required_if=Other 1|rgb", "rgb|rgba,rgb|rgba",
	} {
		src := "package sample\ntype Input struct { Other int; Value string `velo:\"" + tag + "\"` }"
		if _, err := generate([]byte(src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted %s", tag)
		}
	}
}
