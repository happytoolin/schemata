package gen

import (
	"strconv"
	"strings"
	"testing"
)

func TestNestedDecodeSelection(t *testing.T) {
	shared := map[string][]byte{"shared.go": []byte("package shared\n" +
		"type Address struct { City string `json:\"city\"` }\n" +
		"type Stamp struct { At string }; func (*Stamp) UnmarshalJSON([]byte) error { return nil }")}
	loader := func(path string) (map[string][]byte, error) {
		switch path {
		case "example.com/shared":
			return shared, nil
		case "time":
			return map[string][]byte{"time.go": []byte("package time\ntype Time struct{}")}, nil
		}
		t.Fatalf("unexpected import %s", path)
		return nil, nil
	}
	wide := "type Leaf struct {"
	for i := range 60 {
		wide += " F" + strconv.Itoa(i) + " string;"
	}
	wide += "}; "
	for _, tc := range []struct {
		src  string
		fast bool
	}{
		{"type Input struct { Tags []string; Ports []int }", true},
		{"type Line struct { SKU string }; type Input struct { Items []Line; Main Line; Extra *Line }", true},
		{"type Input struct { Home shared.Address; Work *shared.Address; Past []shared.Address }", true},
		{"type Input struct { At shared.Stamp }", false},
		{"type Input struct { At time.Time }", false},
		{"type Input struct { Data []byte }", false},
		{"type Input struct { Codes [3]int }", false},
		{"type Input struct { Tags map[string]int }", false},
		{"type Input struct { Tags *[]string }", false},
		{"type Line struct { SKU string }; type Input struct { Items []*Line }", false},
		{"type Input struct { Grid [][]int }", false},
		{"type Node struct { Name string; Children []Node }; type Input struct { Root Node }", false},
		{"type Line struct { SKU string `json:\"sku,omitempty\"` }; type Input struct { Items []Line }", false},
		{"type Line struct { SKU string }; func (*Line) UnmarshalJSON([]byte) error { return nil }; type Input struct { Items []Line }", false},
		{"type Base struct{}; type Line struct { Base; SKU string }; type Input struct { Main Line }", false},
		{"type Line struct{}; type Input struct { Main Line }", false},
		{"type Role string; type Input struct { Role Role }", false},
		// The fast decoder expands at most 256 fields.
		{wide + "type Input struct { A Leaf; B Leaf; C Leaf; D Leaf }", true},
		{wide + "type Input struct { A Leaf; B Leaf; C Leaf; D Leaf; E Leaf }", false},
	} {
		src := "package sample\nimport (\"time\"; \"example.com/shared\")\nvar _ time.Time; var _ shared.Address\n" + tc.src
		code, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		if fast := strings.Contains(string(code), "func veloJSONDecodeInput("); fast != tc.fast {
			t.Errorf("%s: fast decoder %t, want %t", tc.src, fast, tc.fast)
		}
	}
}

func TestPointerBox(t *testing.T) {
	for src, want := range map[string]bool{
		"type Input struct { A *string; B *int; C string }":                            true,
		"type Line struct { A *bool; B *float64 }; type Input struct { Lines []Line }": true,
		"type Input struct { A *string; B string; C []int }":                           false,
		"type Line struct { A string }; type Input struct { A *string; B *Line }":      false,
	} {
		code, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte("package sample\n" + src)}, Types: []string{"Input"}, Runtime: "velo"})
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := strings.Contains(string(code), "veloJSONBox(&box"); got != want {
			t.Errorf("%s: pointer box %t, want %t", src, got, want)
		}
	}
}
