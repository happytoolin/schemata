package gen

import (
	"strings"
	"testing"
)

func TestFieldTextAndDefaultGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Name string\n" +
		"type Inner struct { Text string `velo:\"required\"` }\n" +
		"type Input struct {\n" +
		"Title string `velo:\"fieldcontains=Word\"`\n" +
		"Word Name `velo:\"-\"`\n" +
		"Note string `velo:\"fieldexcludes=Inner.Text\"`\n" +
		"Inner *Inner `velo:\"isdefault\"`\n" +
		"Value Inner `velo:\"isdefault\"`\n" +
		"Count *int `velo:\"isdefault\"`\n" +
		"Tags []string `velo:\"isdefault,dive,required\"`\n" +
		"Zone string `velo:\"timezone\"`\n" +
		"Wallet string `velo:\"eth_addr_checksum\"`\n" +
		"Locale *string `velo:\"omitnil,bcp47_language_tag\"`\n" +
		"Lang string `velo:\"bcp47_strict_language_tag\"`\n" +
		"}")
	text := requireGenerated(t, src,
		"strings.Contains(v.Title, string(v.Word))", "v.Inner != nil && strings.Contains(v.Note, v.Inner.Text)",
		"if v.Inner == nil {", "if v.Value.Text == \"\" {", "if v.Count != nil {", "if v.Tags == nil {",
		"velo.TimeZone(v.Zone)", "veloext.EthereumAddressChecksum(v.Wallet)",
		"veloext.BCP47LanguageTag((*v.Locale))", "veloext.BCP47StrictLanguageTag(v.Lang)",
	)
	if strings.Contains(text, "v.Count != nil && ") {
		t.Error("isdefault kept the pointer guard")
	}
}

func TestFieldTextAndDefaultGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N int `velo:\"fieldcontains=S\"`; S string }",
		"type Input struct { N string `velo:\"fieldcontains=S\"`; S int }",
		"type Input struct { N string `velo:\"fieldexcludes=S\"`; S *string }",
		"type Input struct { N string `velo:\"fieldcontains=Missing\"` }",
		"type Input struct { N string `velo:\"fieldexcludes\"` }",
		"type Input struct { N string `velo:\"isdefault=1\"` }",
		"type Input struct { N int `velo:\"timezone\"` }",
		"type Input struct { N string `velo:\"eth_addr_checksum=1\"` }",
		"type Input struct { N int `velo:\"bcp47_language_tag\"` }",
		"type Input struct { N string `velo:\"bcp47_strict_language_tag=1\"` }",
	)
}
