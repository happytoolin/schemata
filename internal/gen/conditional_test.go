package gen

import "testing"

func TestConditionalGenerationErrors(t *testing.T) {
	for _, tag := range []string{
		"required_if", "required_if=Other", "required_if=Other yes Other no",
		"required_if=Missing yes", "required_if=Other.Value yes", "required_if=Other 'bad",
		"required_if=Other 'yes'no", "required_with=Missing", "excluded_without=Other Another",
		"required_if=Number NaN", "required_if=Flag 1", "required_if=Items -1",
		"omitempty,required_if=Missing yes", "required_if=Other yes,future_rule",
	} {
		src := []byte("package fixture;type Input struct{Value string `velo:\"" + tag + "\"`;Other string;Another string;Number int;Flag bool;Items []int}")
		if _, err := Generate(src, nil, "velo"); err == nil {
			t.Fatalf("unsupported conditional assertion was skipped: %s", tag)
		}
	}
	src := []byte("package fixture;type Input struct{Value Hidden `velo:\"excluded_if=Flag true\"`;Flag bool};type Hidden struct{Ignored map[string]int `velo:\"-\"`}")
	if _, err := Generate(src, nil, "velo"); err == nil {
		t.Fatal("struct presence ignored an unsupported field")
	}
}

func TestConditionalUnlessAlternatives(t *testing.T) {
	src := []byte("package fixture;type Input struct{Value string `velo:\"required_unless=Number 1 Number 2,excluded_unless=Number 3 Number 4\"`;Number int}")
	if _, err := Generate(src, nil, "velo"); err != nil {
		t.Fatal(err)
	}
}
