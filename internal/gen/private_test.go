package gen

import (
	"strings"
	"testing"
)

func TestUnexportedFields(t *testing.T) {
	src := []byte("package sample\n" +
		"type child struct { n int `velo:\"min=1\"` }\n" +
		"type Input struct {\n" +
		"Name string `json:\"name\" velo:\"required\"`\n" +
		"count int `velo:\"required\"`\n" +
		"inner child `velo:\"\"`\n" +
		"skipped child\n" +
		"ignored int `velo:\"-\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"v.count != 0", `"/count"`, "v.inner.n >= 1", `"/inner" + "/n"`} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
	// JSON does not decode unexported fields, so the fast decoder is off.
	for _, unexpected := range []string{"v.skipped", "v.ignored", "veloJSONDecodeInput"} {
		if strings.Contains(string(code), unexpected) {
			t.Errorf("unexpected %s", unexpected)
		}
	}
}

func TestUnexportedFieldErrors(t *testing.T) {
	loader := func(path string) (map[string][]byte, error) {
		return map[string][]byte{"a.go": []byte("package shared; type Child struct { n int `velo:\"min=1\"` }")}, nil
	}
	for _, tc := range []struct{ name, src, want string }{
		{"imported", "package sample\nimport \"example.com/shared\"\ntype Input struct { C shared.Child `velo:\"\"` }", "unexported field of an imported type"},
		{"duplicate path", "package sample; type Input struct { N int `json:\"n\" velo:\"min=1\"`; n int `velo:\"min=1\"` }", "duplicate"},
		{"sibling", "package sample; type Input struct { N int `velo:\"eqfield=n\"`; n int `velo:\"min=1\"` }", "unexported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(tc.src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}
