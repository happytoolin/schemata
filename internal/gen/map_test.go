package gen

import "testing"

func TestMapGenerationErrors(t *testing.T) {
	for _, tag := range []string{
		"keys,required,endkeys", "endkeys", "dive,keys,required", "dive,required,keys,required,endkeys",
		"dive,keys=yes,endkeys", "dive,keys,endkeys=yes", "dive,keys,required,required,endkeys",
		"dive,keys,future_rule,endkeys", "omitempty,dive,keys,future_rule,endkeys",
		"dive,keys,required,endkeys,future_rule", "min=-1", "unique=Field",
	} {
		source := []byte("package fixture; type Input struct { Values map[string]string `velo:\"" + tag + "\"` }")
		if _, err := Generate(source, nil, "velo"); err == nil {
			t.Fatalf("unsupported map assertion accepted: %s", tag)
		}
	}
	for _, field := range []string{
		"map[float64]string", "map[string]chan int", "map[string]**int", "map[string][2]string", "map[string]*[]int",
	} {
		if _, err := Generate([]byte("package fixture; type Input struct { Values "+field+" `velo:\"omitempty\"` }"), nil, "velo"); err == nil {
			t.Fatalf("unsupported map type accepted: %s", field)
		}
	}
	for _, tag := range []string{"dive,required", "unique"} {
		if _, err := Generate([]byte("package fixture; type Input struct { Values map[string]any `velo:\""+tag+"\"` }"), nil, "velo"); err == nil {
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
		if _, err := Generate([]byte(source), nil, "velo"); err != nil {
			t.Fatal(err)
		}
	}
}
