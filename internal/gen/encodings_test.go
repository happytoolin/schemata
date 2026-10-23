package gen

import (
	"strings"
	"testing"
)

func TestEncodingGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Token string `velo:\"jwt\"`\n" +
		"Sums []string `velo:\"dive,sha256\"`\n" +
		"ID *string `velo:\"mongodb\"`\n" +
		"Short string `velo:\"md5,max=32\"`\n" +
		"Note string `velo:\"excludesrune=☻\"`\n" +
		"Mode string `velo:\"eq_ignore_case=Strict\"`\n" +
		"Other string `velo:\"ne_ignore_case=admin\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"velo.JWT(v.Token)", "velo.LowerHex(v.Sums[veloIndex", ", 64)", "velo.LowerHex((*v.ID), 24)",
		`if strings.Contains(v.Note, "☻") {`, `strings.EqualFold(v.Mode, "Strict")`, `if strings.EqualFold(v.Other, "admin") {`,
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
	// md5 accepts only ASCII, so Check can count bytes for max.
	if !strings.Contains(string(code), ":= len(v.Short)") {
		t.Error("md5 does not allow a byte length")
	}
}

func TestEncodingGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { N int `velo:\"base64\"` }",
		"type Input struct { N string `velo:\"sha256=1\"` }",
		"type Input struct { N []byte `velo:\"md5\"` }",
		"type Input struct { N string `velo:\"containsrune=ab\"` }",
		"type Input struct { N string `velo:\"containsrune=�\"` }",
		"type Input struct { N int `velo:\"eq_ignore_case=1\"` }",
		"type Input struct { N string `velo:\"ne_ignore_case\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported encoding rule: %s", src)
		}
	}
}
