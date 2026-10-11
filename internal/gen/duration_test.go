package gen

import "testing"

func TestDurationGenerationContracts(t *testing.T) {
	for _, field := range []string{
		"Value clock.Duration `velo:\"min=-1h,max=9223372036854775807\"`",
		"Value *clock.Duration `velo:\"required,len=1.5s\"`",
		"Value []clock.Duration `velo:\"dive,ne=0\"`",
		"Value clock.Duration `velo:\"gtfield=Other\"`;Other *clock.Duration",
	} {
		source := []byte("package fixture;import (\"fmt\";clock \"time\");var _ = fmt.Sprint;type Input struct{" + field + "}")
		if _, err := Generate(source, nil, "velo"); err != nil {
			t.Fatalf("duration generation: %s: %v", field, err)
		}
	}
	for _, field := range []string{
		"Value clock.Duration `velo:\"min=1d\"`",
		"Value clock.Duration `velo:\"min=9223372036854775808\"`",
		"Value clock.Duration `velo:\"eq=NaN\"`",
		"Value clock.Duration `velo:\"min=2h,max=1h\"`",
		"Value clock.Duration `velo:\"gtfield=Other\"`;Other int64",
		"Value clock.Duration `velo:\"alpha\"`",
	} {
		source := []byte("package fixture;import clock \"time\";type Input struct{" + field + "}")
		if _, err := Generate(source, nil, "velo"); err == nil {
			t.Fatalf("unsupported duration assertion was skipped: %s", field)
		}
	}
}
