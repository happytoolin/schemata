package gen

import (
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
	requireGenerated(t, src,
		"velo.JWT(v.Token)", "velo.LowerHex(v.Sums[veloIndex", ", 64)", "velo.LowerHex((*v.ID), 24)",
		`if strings.Contains(v.Note, "☻") {`, `strings.EqualFold(v.Mode, "Strict")`, `if strings.EqualFold(v.Other, "admin") {`,
	)
}

func TestEncodingGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N int `velo:\"base64\"` }",
		"type Input struct { N string `velo:\"sha256=1\"` }",
		"type Input struct { N []byte `velo:\"md5\"` }",
		"type Input struct { N string `velo:\"containsrune=ab\"` }",
		"type Input struct { N string `velo:\"containsrune=�\"` }",
		"type Input struct { N int `velo:\"eq_ignore_case=1\"` }",
		"type Input struct { N string `velo:\"ne_ignore_case\"` }",
	)
}
