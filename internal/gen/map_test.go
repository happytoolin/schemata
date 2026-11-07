package gen

import (
	"strings"
	"testing"
)

func TestMapGenerationErrors(t *testing.T) {
	for _, tag := range []string{
		"keys,required,endkeys", "endkeys", "dive,keys,required", "dive,required,keys,required,endkeys",
		"dive,keys=yes,endkeys", "dive,keys,endkeys=yes", "dive,keys,required,required,endkeys",
		"dive,keys,future_rule,endkeys", "omitempty,dive,keys,future_rule,endkeys",
		"dive,keys,eq,endkeys", "dive,keys,ne,endkeys",
		"dive,keys,required,endkeys,future_rule", "min=-1", "unique=Field",
	} {
		source := []byte("package fixture; type Input struct { Values map[string]string `velo:\"" + tag + "\"` }")
		if _, err := generateSource(source, nil); err == nil {
			t.Fatalf("unsupported map assertion accepted: %s", tag)
		}
	}
	for _, field := range []string{
		"map[float64]string", "map[float32]string", "map[Ratio]string", "map[string]chan int", "map[string]**int", "map[string][2]chan int", "map[string]*[]chan int",
	} {
		if _, err := generateSource([]byte("package fixture; type Ratio float64; type Input struct { Values "+field+" `velo:\"omitempty\"` }"), nil); err == nil {
			t.Fatalf("unsupported map type accepted: %s", field)
		}
	}
	for _, tag := range []string{"dive,min=1", "dive,omitzero"} {
		if _, err := generateSource([]byte("package fixture; type Input struct { Values map[string]any `velo:\""+tag+"\"` }"), nil); err == nil {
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
		if _, err := generateSource([]byte(source), nil); err != nil {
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
		code, err := generateSource(source, nil)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(code), "var veloPath") {
			t.Fatalf("path cache without key and entry checks: %s", tag)
		}
	}
}

// The sorted key loop does not name the key type, so a map with an imported
// key type can be visited.
func TestMapImportedKeyType(t *testing.T) {
	loader := func(string) (map[string][]byte, error) {
		return map[string][]byte{"shared.go": []byte("package shared\ntype Code string\n")}, nil
	}
	for _, tc := range []struct{ tag, want string }{
		{"min=1", ""},
		{"dive", ""},
	} {
		src := "package sample\nimport \"example.com/shared\"\ntype Input struct { M map[shared.Code]string `velo:\"" + tc.tag + "\"` }\n"
		_, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: got %v, want %q", tc.tag, err, tc.want)
		}
	}
}

func TestGenerateMapOrder(t *testing.T) {
	// A diagnostic map loop visits each entry once in map order and orders
	// only the entries with issues, so it never sorts every key.
	const entries = "Values map[string]string `velo:\"dive,required\"`\n"
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"string keys", "type Input struct {\n" + entries + "}", []string{"velo.LeastKeyOf(v.Values)", "velo.FailedKeysOf(v.Values)", ".Sorted()"}},
		{"bool keys", "type Input struct { Values map[bool]string `velo:\"dive,required\"` }", []string{"velo.BoolMapEntries(v.Values)"}},
		{"recursive", "type Input struct {\n" + entries + "Next *Input\n}", []string{"velo.LeastKeyOf(v.Values)", "velo.FailedKeysOf(v.Values)"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, err := generateSource([]byte("package sample\n"+c.src), []string{"Input"})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range c.want {
				if !strings.Contains(string(code), want) {
					t.Errorf("missing %s\n%s", want, code)
				}
			}
			if strings.Contains(string(code), "slices.Sorted") || strings.Contains(string(code), "v.IsValid()") {
				t.Errorf("a map loop sorts every key or runs IsValid first\n%s", code)
			}
		})
	}
}
