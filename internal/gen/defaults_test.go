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
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"strings.Contains(v.Title, string(v.Word))", "!(v.Inner != nil) || !strings.Contains(v.Note, v.Inner.Text)",
		"!(v.Inner != nil)", "if !(v.Value.Text != \"\") {", "if v.Count != nil {", "if !(v.Tags != nil) {",
		"velo.TimeZone(v.Zone)", "velo.EthereumAddressChecksum(v.Wallet)",
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
	if strings.Contains(string(code), "v.Count != nil && !(") {
		t.Error("isdefault kept the pointer guard")
	}
}

func TestFieldTextAndDefaultGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { N int `velo:\"fieldcontains=S\"`; S string }",
		"type Input struct { N string `velo:\"fieldcontains=S\"`; S int }",
		"type Input struct { N string `velo:\"fieldexcludes=S\"`; S *string }",
		"type Input struct { N string `velo:\"fieldcontains=Missing\"` }",
		"type Input struct { N string `velo:\"fieldexcludes\"` }",
		"type Input struct { N string `velo:\"isdefault=1\"` }",
		"type Input struct { N int `velo:\"timezone\"` }",
		"type Input struct { N string `velo:\"eth_addr_checksum=1\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported rule: %s", src)
		}
	}
}
