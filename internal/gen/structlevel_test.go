package gen

import (
	"strings"
	"testing"
)

func TestStructRules(t *testing.T) {
	src := "package sample\nimport v \"velo\"\n" +
		"type Child struct { N int }\n" +
		"func (c Child) StructIssues() []v.Issue { return nil }\n" +
		"type Node struct { Next *Node }\n" +
		"func (n *Node) StructIssues() []v.Issue { return nil }\n" +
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
		"func (v *Child) IsValid() bool", "func (v *Node) IsValid() bool",
		// The rules of a struct run after its fields, with the path of the
		// struct added to each issue.
		"if len(v.Items[veloIndex",
		`return velo.Issue{Path: "/Items" + "/" + strconv.Itoa(veloIndex`,
		`.Path = "/Items" + "/" + strconv.Itoa(veloIndex`,
		// structonly keeps the struct-level rules after a passed required.
		"if v.Only.N != 0 {\n\t\tif len(v.Only.StructIssues()) > 0", `.Path = "/Only" + veloStruct`,
		// A recursive type calls the method in its helper.
		`.Path = veloPrefix + veloStruct`,
		// The rules of the selected model have no path to add.
		"dst = append(dst, v.StructIssues()...)",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
	if strings.Contains(text, "v.Skip.StructIssues") {
		t.Error("nostructlevel calls the struct-level rules")
	}
}

func TestStructRuleErrors(t *testing.T) {
	for _, tc := range []struct{ name, method, field, want string }{
		{"parameter", "func (c Child) StructIssues(dst []velo.Issue) []velo.Issue { return dst }", "C Child", "needs the signature"},
		{"other slice", "func (c Child) StructIssues() []string { return nil }", "C Child", "needs the signature"},
		{"other package", "func (c Child) StructIssues() []other.Issue { return nil }", "C Child", "needs the signature"},
		{"two results", "func (c Child) StructIssues() ([]velo.Issue, error) { return nil, nil }", "C Child", "needs the signature"},
		{"no dive", "func (c Child) StructIssues() []velo.Issue { return nil }", "C []Child", "require dive"},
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
		return map[string][]byte{"a.go": []byte("package shared\nimport \"velo\"\ntype Child struct { N int }\nfunc (c *Child) StructIssues() []velo.Issue { return nil }")}, nil
	}
	src := "package sample\nimport \"example.com/shared\"\ntype Input struct { C shared.Child `velo:\"\"` }"
	code, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(code), "v.C.StructIssues()") {
		t.Error("missing the struct-level call of the imported model")
	}
}
