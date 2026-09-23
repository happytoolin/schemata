package gen

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	src := []byte("package sample\ntype Item struct { Name string `json:\"a~/b\" velo:\"required,min=1,max=32\"` }\ntype Input struct { Items []*Item `json:\"items\" velo:\"required,dive,required\"`; Empty []string `velo:\"dive\"` }")
	a, err := Generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(src, []string{"Input"}, "velo")
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("generation is not deterministic", err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", a, 0); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Check() bool", "Validate() error", "AppendIssues(dst []velo.Issue, limit int)", "/a~0~1b", "strconv.Itoa", "!= nil"} {
		if !strings.Contains(string(a), s) {
			t.Errorf("missing %s", s)
		}
	}
}
func TestRejectUnsupported(t *testing.T) {
	cases := []string{
		`type Input struct { N int64 ` + "`" + `velo:"min=9007199254740993,max=9007199254740992"` + "`" + ` }`,
		`type Input struct { Name string ` + "`" + `velo:"min=3` + "`" + ` }`,
		`type Input struct { Name string ` + "`" + `json:",inline"` + "`" + ` }`,
		"type Input struct { Name string `velo:\"unknown\"` }",
		"type Input struct { Name string `velo:\"email=yes\"` }",
		"type Input struct { Name string `velo:\"min=10,max=2\"` }",
		"type Input struct { Name string `velo:\"min=-1\"` }",
		"type Input struct { Name string `velo:\"min=NaN\"` }",
		"type Input struct { Name string `velo:\"min=2,min=3\"` }",
		"type Input struct { Name string `velo:\"dive,email\"` }",
		"type Input struct { Age int `velo:\"email\"` }",
		"type Input struct { Name string `velo:\"eqfield=Missing\"` }",
		"type Input struct { N float64 `velo:\"unique\"` }",
		"type Input struct { N []float64 `velo:\"unique\"` }",
		"type Input struct { N map[string]int }",
		"type Input struct { N *int }",
		"type Input struct { N any }",
		"type Input struct { N *Input }",
		"type Input struct { N [3]int }",
		"type Input struct { N []Input }",
		"type Input struct { N string `json:\"-\"` }",
		"type Input struct { A string `json:\"x\"`; B string `json:\"x\"` }",
		"type Input struct { A, B string }",
		"type Input struct { hidden string }",
		"type Input struct { Name string };func (*Input) Check() bool {return true}",
		"type Input[T any] struct { Name string }",
	}
	for _, src := range cases {
		if _, err := Generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported model: %s", src)
		}
	}
	for _, names := range [][]string{nil, {"Missing"}, {"Input", "Input"}} {
		if _, err := Generate([]byte("package sample;type Input struct{}"), names, "velo"); err == nil {
			t.Fatal("accepted invalid selected types")
		}
	}
	if _, err := Generate([]byte("package sample;type Input struct{ Data map[string]int `velo:\"-\"` }"), []string{"Input"}, "velo"); err != nil {
		t.Fatal("explicit skip failed", err)
	}
}
