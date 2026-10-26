package gen

import (
	"go/parser"
	"strings"
	"testing"
)

func TestSmallMapValueLayouts(t *testing.T) {
	pkg, err := readPackage(map[string][]byte{"models.go": []byte(`package fixture
type Small struct { Code string }
type Boundary struct { A int64; B int64; C int64; D int64 }
type Large struct { A int64; B int64; C int64; D int64; E int64 }
type Ignored struct { Code string; Padding [4096]byte ` + "`velo:\"-\"`" + ` }
type Nested struct { Child Small }
type SlicePointer struct { Values []string; Next *Large }
type SliceString struct { Values []string; Name string }
`)})
	if err != nil {
		t.Fatal(err)
	}
	g := generator{models: pkg.models}
	for _, test := range []struct {
		typeName string
		small    bool
	}{
		{"Small", true}, {"Boundary", true}, {"Large", false}, {"Ignored", false},
		{"Nested", false}, {"SlicePointer", true}, {"SliceString", false},
		{"string", true}, {"float64", true}, {"any", true}, {"*Large", true},
		{"[]Large", true}, {"map[string]Large", true}, {"[2]string", false}, {"Unknown", false},
	} {
		typ, err := parser.ParseExpr(test.typeName)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.smallMapValue(typ); got != test.small {
			t.Errorf("%s: small %t, want %t", test.typeName, got, test.small)
		}
	}
}

func TestMapGenerationErrors(t *testing.T) {
	for _, tag := range []string{
		"keys,required,endkeys", "endkeys", "dive,keys,required", "dive,required,keys,required,endkeys",
		"dive,keys=yes,endkeys", "dive,keys,endkeys=yes", "dive,keys,required,required,endkeys",
		"dive,keys,future_rule,endkeys", "omitempty,dive,keys,future_rule,endkeys",
		"dive,keys,eq,endkeys", "dive,keys,ne,endkeys",
		"dive,keys,required,endkeys,future_rule", "min=-1", "unique=Field",
	} {
		source := []byte("package fixture; type Input struct { Values map[string]string `velo:\"" + tag + "\"` }")
		if _, err := generate(source, nil, "velo"); err == nil {
			t.Fatalf("unsupported map assertion accepted: %s", tag)
		}
	}
	for _, field := range []string{
		"map[float64]string", "map[float32]string", "map[Ratio]string", "map[string]chan int", "map[string]**int", "map[string][2]chan int", "map[string]*[]chan int",
	} {
		if _, err := generate([]byte("package fixture; type Ratio float64; type Input struct { Values "+field+" `velo:\"omitempty\"` }"), nil, "velo"); err == nil {
			t.Fatalf("unsupported map type accepted: %s", field)
		}
	}
	for _, tag := range []string{"dive,min=1", "dive,omitzero"} {
		if _, err := generate([]byte("package fixture; type Input struct { Values map[string]any `velo:\""+tag+"\"` }"), nil, "velo"); err == nil {
			t.Fatalf("dynamic map value validation accepted: %s", tag)
		}
	}
}

func TestMapStorageAndNestedGeneration(t *testing.T) {
	for _, source := range []string{
		"package fixture; type Input struct { Values map[string]interface{} `velo:\"required,min=1\"` }",
		"package fixture; type Input struct { Values map[int]map[string][]string `velo:\"dive,dive,keys,required,endkeys,dive,required\"` }",
		"package fixture; type Input struct { Values map[string]any `velo:\"dive,keys,required,endkeys\"` }",
	} {
		if _, err := generate([]byte(source), nil, "velo"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMapPathChecks(t *testing.T) {
	for _, tag := range []string{
		"dive,keys,omitzero,endkeys,omitzero",
		"dive,keys,max=2,endkeys,dive,required",
		"dive,keys,endkeys,min=1,dive,required",
	} {
		value := "string"
		if strings.Contains(tag, "dive,required") {
			value = "[]string"
		}
		source := []byte("package fixture; type Input struct { Values map[string]" + value + " `velo:\"" + tag + "\"` }")
		code, err := generate(source, nil, "velo")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(code), "var veloPath") {
			t.Fatalf("path cache without key and entry checks: %s", tag)
		}
	}
}

// The sorted key loop names the key type, and generated code imports no model
// package. A map that is not visited needs no key name.
func TestMapImportedKeyType(t *testing.T) {
	loader := func(path string) (map[string][]byte, error) {
		return map[string][]byte{"shared.go": []byte("package shared\ntype Code string\n")}, nil
	}
	for _, tc := range []struct{ tag, want string }{
		{"min=1", ""},
		{"dive", "map key: generated code cannot name type example.com/shared.Code of an imported package"},
	} {
		src := "package sample\nimport \"example.com/shared\"\ntype Input struct { M map[shared.Code]string `velo:\"" + tc.tag + "\"` }\n"
		_, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: got %v, want %q", tc.tag, err, tc.want)
		}
	}
}
