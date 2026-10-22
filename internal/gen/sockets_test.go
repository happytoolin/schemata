package gen

import (
	"strings"
	"testing"
)

func TestSocketAddressGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Raw []byte\n" +
		"type Input struct {\n" +
		"Host string `velo:\"ip_addr\"`\n" +
		"Listen *string `velo:\"tcp4_addr\"`\n" +
		"Peers []string `velo:\"dive,udp6_addr\"`\n" +
		"Socket string `velo:\"unix_addr\"`\n" +
		"Body []byte `velo:\"json\"`\n" +
		"Meta Raw `velo:\"omitempty,json\"`\n" +
		"Parts [][]uint8 `velo:\"dive,json\"`\n" +
		"Text string `velo:\"json\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"velo.IPAddr(v.Host)", "velo.TCP4Addr((*v.Listen))", "velo.UDP6Addr(v.Peers[veloIndex", "velo.UnixAddr(v.Socket)",
		"velo.JSONBytes(v.Body)", "velo.JSONBytes(v.Meta)", "velo.JSONBytes(v.Parts[veloIndex", "velo.JSON(v.Text)",
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestSocketAddressGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { N int `velo:\"ip_addr\"` }",
		"type Input struct { N string `velo:\"tcp_addr=1\"` }",
		"type Input struct { N []byte `velo:\"json=1\"` }",
		"type Input struct { N [4]byte `velo:\"json\"` }",
		"type Input struct { N *[]byte `velo:\"json\"` }",
		"type Input struct { N []int8 `velo:\"json\"` }",
		"type Input struct { N []rune `velo:\"json\"` }",
		// go-playground cannot convert a slice of a named element type to []byte.
		"type Small uint8; type Input struct { N []Small `velo:\"json\"` }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported rule: %s", src)
		}
	}
}
