package gen

import (
	"strings"
	"testing"
)

func TestValidateFnGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Color string\n" +
		"func (c Color) Valid() bool { return c != \"\" }\n" +
		"type Child struct { Name string }\n" +
		"func (c *Child) Validate() error { return nil }\n" +
		"func (c Child) Ok() bool { return true }\n" +
		"type Input struct {\n" +
		"Color Color `velo:\"validateFn=Valid\"`\n" +
		"Child Child `velo:\"validateFn\"`\n" +
		"Ptr *Child `velo:\"validateFn=Ok\"`\n" +
		"Opt *Color `velo:\"validateFn=Valid\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		"v.Color.Valid()", "v.Child.Validate() == nil", "v.Ptr == nil || v.Ptr.Ok()", "v.Opt.Valid()",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestValidateFnGenerationErrors(t *testing.T) {
	for _, test := range []struct {
		src, err string
	}{
		{"type Input struct { A string `velo:\"validateFn\"` }", "declared named type"},
		{"type Child struct{}; type Input struct { C Child `velo:\"validateFn=Missing\"` }", "needs method Missing"},
		{"type Child struct{}; func (Child) Has(int) bool { return true }; type Input struct { C Child `velo:\"validateFn=Has\"` }", "take no arguments"},
		{"type Child struct{}; func (Child) Count() int { return 0 }; type Input struct { C Child `velo:\"validateFn=Count\"` }", "return one bool or error"},
		{"type Child struct{}; func (Child) Both() (bool, error) { return true, nil }; type Input struct { C Child `velo:\"validateFn=Both\"` }", "return one bool or error"},
		{"type Child struct{ Name string `velo:\"required\"` }; type Input struct { C Child `velo:\"validateFn\"` }", "generated Child.Validate"},
	} {
		_, err := generate([]byte("package sample\n"+test.src), []string{"Input", "Child"}, "velo")
		if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Errorf("%s: got %v, want %q", test.src, err, test.err)
		}
	}
}
