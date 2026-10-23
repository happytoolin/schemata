package gen

import (
	"strings"
	"testing"
)

func TestEmbeddedGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"import \"example.com/shared\"\n" +
		"type Base struct { ID string `json:\"id\" velo:\"required\"`; Kind string `json:\"kind\" velo:\"oneof=a b\"` }\n" +
		"type Audit struct { By string `json:\"by\" velo:\"required\"` }\n" +
		"type note struct { Note string `json:\"note\" velo:\"max=3\"` }\n" +
		"type Owner struct { Name string `json:\"name\" velo:\"required\"` }\n" +
		"type Tags []string\n" +
		"type Input struct {\n" +
		"Base\n" +
		"*Audit\n" +
		"note\n" +
		"shared.Stamp\n" +
		"Owner `json:\"owner\"`\n" +
		"Tags `json:\"tags\" velo:\"min=1\"`\n" +
		"Name string `json:\"name\" velo:\"required_with=ID\"`\n" +
		"Copy string `json:\"copy\" velo:\"eqfield=Kind\"`\n" +
		"Who string `json:\"who\" velo:\"required_without=By\"`\n" +
		"}")
	loader := func(path string) (map[string][]byte, error) {
		return map[string][]byte{"stamp.go": []byte("package shared; type Stamp struct { At int `json:\"at\" velo:\"min=1\"` }")}, nil
	}
	code, err := GeneratePackage(map[string][]byte{"models.go": src}, []string{"Input"}, "velo", loader)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"len(v.Base.ID) > 0", `"/id"`, "if v.Audit != nil {", "len(v.Audit.By) > 0", `"/by"`,
		"v.note.Note", `"/note"`, "v.Stamp.At", `"/at"`, `"/owner" + "/name"`, "len(v.Tags) >= 1", `"/tags"`,
		`v.Base.ID != ""`, "v.Copy == v.Base.Kind", "v.Audit != nil) && (v.Audit.By",
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
	for _, unexpected := range []string{`"/Base`, `"/Audit`, `"/note/`, "veloJSONDecodeInput"} {
		if strings.Contains(string(code), unexpected) {
			t.Errorf("unexpected %s", unexpected)
		}
	}
}

func TestEmbeddedPointerSibling(t *testing.T) {
	src := []byte("package sample; type A struct { X int `json:\"x\"` }; type Input struct { *A; Y int `json:\"y\" velo:\"gtfield=X\"` }")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	// A nil embedded pointer fails the comparison, as a nil sibling pointer does.
	if !strings.Contains(string(code), "!(v.A != nil && v.Y > v.A.X)") {
		t.Fatal("missing embedded pointer guard")
	}
}

func TestEmbeddedGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Base struct { ID string `json:\"id\"` }; type Input struct { Base; ID string `json:\"id\"` }",
		"type A struct { X string `json:\"x\"` }; type B struct { Y string `json:\"x\"` }; type Input struct { A; B }",
		"type A struct { B }; type B struct { X string `json:\"x\"` }; type Input struct { A; X int `json:\"x\"` }",
		"type Base struct { ID string }; type Input struct { *Base `velo:\"required\"` }",
		"type Tags []string; type Input struct { Tags }",
		"import \"time\"; type Input struct { time.Time }",
		"type base struct { N int }; type Input struct { *base }",
		"type Box[T any] struct { V T }; type Input struct { Box[int] }",
		"type Input struct { *Input }",
		"type A struct { X string `json:\"a\"` }; type B struct { X string `json:\"b\"` }; type Input struct { A; B; Y string `velo:\"required_with=X\"` }",
		"type A struct { X int `json:\"a\"` }; type B struct { X int `json:\"b\"` }; type Input struct { A; B; Y int `velo:\"eqfield=X\"` }",
		"type Base struct { hidden string `velo:\"required\"` }; type Input struct { Base }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported embedded model: %s", src)
		}
	}
	for _, src := range []string{
		"type Tags []string; type Input struct { Tags `velo:\"-\"`; Name string `velo:\"required\"` }",
		"type A struct { X string `json:\"a\"` }; type B struct { X string `json:\"b\"` }; type Input struct { A; B; X string `json:\"x\"`; Y string `velo:\"required_with=X\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err != nil {
			t.Errorf("rejected supported embedded model %s: %v", src, err)
		}
	}
}
