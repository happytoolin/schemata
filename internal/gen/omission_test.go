package gen

import "testing"

func TestOmissionRejectsUnsupportedAssertions(t *testing.T) {
	for _, field := range []string{
		"Value string `velo:\"omitempty,future_rule\"`",
		"Value []int `velo:\"omitzero,dive,future_rule\"`",
		"Value string `velo:\"omitnil=1\"`",
		"Value int `velo:\"omitzero=1\"`",
		"Value *int `velo:\"omitempty=1\"`",
		"Value Child `velo:\"omitempty=1\"`",
		"Value *Child `velo:\"omitzero\"`",
	} {
		source := []byte("package fixture;type Child struct{Name string};type Input struct{" + field + "}")
		if _, err := generate(source, nil, "velo"); err == nil {
			t.Fatalf("unsupported omission assertion was skipped: %s", field)
		}
	}
}
