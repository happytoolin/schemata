package gen

import (
	"strings"
	"testing"
)

func TestStructRules(t *testing.T) {
	src := "package sample\nimport v \"velo\"\n" +
		"type Child struct { N int }\n" +
		"func (c Child) AppendStructIssues(dst []v.Issue) []v.Issue { return dst }\n" +
		"type Node struct { Next *Node }\n" +
		"func (n *Node) AppendStructIssues(dst []v.Issue) []v.Issue { return dst }\n" +
		"type Input struct {\n" +
		"Items []Child `velo:\"dive\"`\n" +
		"Only Child `velo:\"required,structonly\"`\n" +
		"Skip *Child `velo:\"nostructlevel\"`\n" +
		"Tree Node\n" +
		"}"
	code, err := generate([]byte(src), nil, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		// Struct-level rules also select a model without tags.
		"func (v *Child) Check() bool", "func (v *Node) Check() bool",
		// The rules of a struct run after its fields, with the path of the
		// struct added to each issue.
		"if len(v.Items[veloIndex",
		`veloStruct`, `[0].Path = "/Items" + "/" + strconv.Itoa(veloIndex`,
		`dst[veloI].Path = "/Items" + "/" + strconv.Itoa(veloIndex`,
		"return dst[:start+limit]",
		// structonly keeps the struct-level rules after a passed required.
		"if v.Only.N != 0 {\n\t\tveloStruct", `dst[veloI].Path = "/Only" + dst[veloI].Path`,
		// A recursive type calls the method in its helper.
		`dst[veloI].Path = veloPrefix + dst[veloI].Path`,
		// The rules of the selected model have no path to add.
		"dst = v.AppendStructIssues(dst)\n\tif limit > 0",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
	if strings.Contains(text, "v.Skip.AppendStructIssues") {
		t.Error("nostructlevel calls the struct-level rules")
	}
}

func TestStructRuleErrors(t *testing.T) {
	for _, tc := range []struct{ name, method, field, want string }{
		{"no parameter", "func (c Child) AppendStructIssues() []velo.Issue { return nil }", "C Child", "needs the signature"},
		{"other slice", "func (c Child) AppendStructIssues(dst []string) []string { return dst }", "C Child", "needs the signature"},
		{"other package", "func (c Child) AppendStructIssues(dst []other.Issue) []other.Issue { return dst }", "C Child", "needs the signature"},
		{"two results", "func (c Child) AppendStructIssues(dst []velo.Issue) ([]velo.Issue, error) { return dst, nil }", "C Child", "needs the signature"},
		{"no dive", "func (c Child) AppendStructIssues(dst []velo.Issue) []velo.Issue { return dst }", "C []Child", "require dive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "package sample\nimport \"velo\"\nimport \"example.com/other\"\ntype Child struct { N int }\n" + tc.method + "\ntype Input struct { " + tc.field + " `velo:\"\"` }"
			_, err := generate([]byte(src), []string{"Input"}, "velo")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

// TestStructRulesImported checks the struct-level rules of a model from
// another package.
func TestStructRulesImported(t *testing.T) {
	loader := func(path string) (map[string][]byte, error) {
		return map[string][]byte{"a.go": []byte("package shared\nimport \"velo\"\ntype Child struct { N int }\nfunc (c *Child) AppendStructIssues(dst []velo.Issue) []velo.Issue { return dst }")}, nil
	}
	src := "package sample\nimport \"example.com/shared\"\ntype Input struct { C shared.Child `velo:\"\"` }"
	code, err := GeneratePackage(map[string][]byte{"models.go": []byte(src)}, []string{"Input"}, "velo", loader)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(code), "v.C.AppendStructIssues(dst)") {
		t.Error("missing the struct-level call of the imported model")
	}
}
