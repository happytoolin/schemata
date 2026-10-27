package gen

import (
	"strings"
	"testing"
)

func TestTypeTags(t *testing.T) {
	src := "package sample\n" +
		"const levelRules = \"min=1,max=9\"\n" +
		"type Handle string\n" +
		"func (Handle) VeloTag() string { return \"min=3,alphanum\" }\n" +
		"type Level uint8\n" +
		"func (*Level) VeloTag() string { return levelRules }\n" +
		"type Handles []Handle\n" +
		"func (Handles) VeloTag() string { return `max=2` }\n" +
		"type Input struct {\n" +
		"Name Handle `velo:\"required\"`\n" +
		"Nick *Handle `velo:\"omitnil\"`\n" +
		"Plain Handle\n" +
		"Others Handles `velo:\"unique,dive\"`\n" +
		"Names map[string]Handle `velo:\"dive,keys,max=3,endkeys\"`\n" +
		"Level Level `velo:\"\"`\n" +
		"Skipped Handle `velo:\"-\"`\n" +
		"}"
	code, err := generate([]byte(src), []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		// The field rules come first, then the rules of the type.
		`if !(len(v.Name) > 0) {` + "\n\t\treturn false\n\t}\n\tif !(veloLength",
		`velo.Alphanum(string(v.Name))`,
		// An omission rule of the field also skips the rules of the type.
		"if v.Nick != nil {\n\t\tif v.Nick != nil && !(veloLength",
		// A field without a tag has the rules of its type.
		`velo.Alphanum(string(v.Plain))`,
		// The rules of a slice type come before dive, and the elements have
		// the rules of their type.
		"if !(velo.Unique(v.Others)) {\n\t\treturn false\n\t}\n\tif !(len(v.Others) <= 2) {",
		`velo.Alphanum(string(v.Others[veloIndex`,
		// Map values have the rules of their type, also with only key rules.
		`velo.Alphanum(string(veloValue`,
		// A pointer receiver and a constant also work.
		`uint64(v.Level) >= 1`, `uint64(v.Level) <= 9`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
	if strings.Contains(text, "v.Skipped") {
		t.Error("velo:\"-\" must skip the rules of the type")
	}
}

func TestTypeTagErrors(t *testing.T) {
	for _, tc := range []struct{ name, decls, fields, want string }{
		{"struct", "type S struct { A string }\nfunc (S) VeloTag() string { return \"required\" }\n", "S S", "only a named type that is not a struct"},
		{"signature", "type H string\nfunc (H) VeloTag(x int) string { return \"alpha\" }\n", "H H", "signature VeloTag() string"},
		{"result", "type H string\nfunc (H) VeloTag() []byte { return nil }\n", "H H", "signature VeloTag() string"},
		{"body", "type H string\nfunc (H) VeloTag() string { s := \"alpha\"; return s }\n", "H H", "one return statement"},
		{"variable", "var rules = \"alpha\"\ntype H string\nfunc (H) VeloTag() string { return rules }\n", "H H", "one return statement"},
		{"empty", "type H string\nfunc (H) VeloTag() string { return \"\" }\n", "H H", "returns no rules"},
		{"syntax", "type H string\nfunc (H) VeloTag() string { return \"min=\" }\n", "H H", "invalid rule"},
		{"presence", "type H string\nfunc (H) VeloTag() string { return \"required\" }\n", "H H", "required applies to a field"},
		{"omission", "type H string\nfunc (H) VeloTag() string { return \"omitempty,alpha\" }\n", "H H", "omitempty applies to a field"},
		{"dive", "type H []string\nfunc (H) VeloTag() string { return \"dive,alpha\" }\n", "H H", "dive applies to a field"},
		{"sibling", "type H string\nfunc (H) VeloTag() string { return \"alpha|eqfield=B\" }\n", "H H; B string", "eqfield applies to a field"},
		{"conditional", "type H string\nfunc (H) VeloTag() string { return \"required_with=B\" }\n", "H H; B string", "required_with applies to a field"},
		{"type", "type H bool\nfunc (H) VeloTag() string { return \"alpha\" }\n", "H H", "Input.H: H.VeloTag: alpha requires a string"},
		{"duplicate", "type H string\nfunc (H) VeloTag() string { return \"min=3\" }\n", "H H `velo:\"min=1\"`", "duplicate rule min in the field tag and in H.VeloTag"},
		{"elements", "type H string\nfunc (H) VeloTag() string { return \"alpha\" }\n", "H []H", "elements require dive"},
		{"map values", "type H string\nfunc (H) VeloTag() string { return \"alpha\" }\n", "H map[string][]H", "map keys and values with VeloTag rules require dive"},
		{"map keys", "type H string\nfunc (H) VeloTag() string { return \"alpha\" }\n", "H map[H]int", "map keys and values with VeloTag rules require dive"},
		{"valuer", "import \"database/sql/driver\"\n//velo:valuer H\ntype H string\nfunc (h H) Value() (driver.Value, error) { return string(h), nil }\nfunc (H) VeloTag() string { return \"alpha\" }\n", "H H", "valuer H cannot have a VeloTag method"},
		{"directive", "//velo:alias handle alpha\n", "H string", "unknown directive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "package sample\n" + tc.decls + "type Input struct { " + tc.fields + " }"
			_, err := generate([]byte(src), []string{"Input"}, "velo")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

// TestTypeTagImported checks that a type from another package keeps the
// rules of its VeloTag method.
func TestTypeTagImported(t *testing.T) {
	loader := func(path string) (map[string][]byte, error) {
		return map[string][]byte{"a.go": []byte("package shared\ntype Code string\nfunc (Code) VeloTag() string { return \"alpha\" }")}, nil
	}
	src := "package sample\nimport \"example.com/shared\"\ntype Input struct { C shared.Code `velo:\"required\"` }"
	code, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(code), "velo.Alpha(string(v.C))") {
		t.Errorf("missing the rules of shared.Code:\n%s", code)
	}
}
