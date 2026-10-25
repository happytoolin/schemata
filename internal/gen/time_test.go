package gen

import "testing"

func TestTimeGenerationContracts(t *testing.T) {
	for _, field := range []string{
		"Value clock.Time `velo:\"required\"`",
		"Value *clock.Time `velo:\"required,gt\"`",
		"Value clock.Time `velo:\"ltefield=Other\"`; Other *clock.Time",
		"Value []clock.Time `velo:\"dive,required\"`",
		"Value [][]*clock.Time `velo:\"min=1\"`",
		"Value map[string]*clock.Time `velo:\"dive,required\"`",
		"Value clock.Time `velo:\"omitzero,gt\"`",
		"Value string `velo:\"required_with=Other\"`; Other clock.Time `velo:\"-\"`",
		"Value clock.Time `velo:\"eqcsfield=Other.Value\"`; Other *Anchor `velo:\"-\"`",
	} {
		if _, err := generate([]byte("package fixture; import clock \"time\";type Anchor struct{Value *clock.Time}; type Input struct{"+field+"}"), nil, "velo"); err != nil {
			t.Fatalf("time generation failed: %s: %v", field, err)
		}
	}
	for _, tag := range []string{"min=1", "max=1", "len=1", "gt=1", "lte=now", "eq=2024", "ne=2024", "alpha", "omitempty,future_rule", "required_if=Other value", "gtfield=Missing"} {
		if _, err := generate([]byte("package fixture;import \"time\";type Input struct{Value time.Time `velo:\""+tag+"\"`;Other time.Time}"), nil, "velo"); err == nil {
			t.Fatalf("unsupported time assertion was skipped: %s", tag)
		}
	}
	for _, field := range []string{
		"Value time.Time `velo:\"eqfield=Other\"`;Other int64",
		"Value map[time.Time]int `velo:\"dive\"`",
		"Value map[string]time.Time `velo:\"unique\"`",
		"Value []time.Time `velo:\"unique\"`",
		"Value time.Time `velo:\"eqcsfield=Other\"`; Other int",
		"Value int `velo:\"eqcsfield=Other\"`; Other time.Time",
	} {
		if _, err := generate([]byte("package fixture;import \"time\";type Input struct{"+field+"}"), nil, "velo"); err == nil {
			t.Fatalf("unsupported time model was accepted: %s", field)
		}
	}
}

func TestNamedTimes(t *testing.T) {
	src := []byte("package fixture\nimport clock \"time\"\n" +
		"type Stamp clock.Time\n" +
		"type Moment Stamp\n" +
		"type Input struct {\n" +
		"Start Stamp `velo:\"required,gt\"`\n" +
		"Due *Stamp `velo:\"omitzero,ltefield=End\"`\n" +
		"End *clock.Time\n" +
		"Same Stamp `velo:\"eqfield=Start\"`\n" +
		"Later Moment `velo:\"omitempty,gtcsfield=Start\"`\n" +
		"}\n")
	requireGenerated(t, src,
		// The generated file imports time for the conversions.
		"import \"time\"",
		"time.Time(v.Start) != (time.Time{})",
		"(time.Time(v.Start)).Compare(time.Now().UTC()) > 0",
		"time.Time((*v.Due)) != (time.Time{})",
		"(time.Time((*v.Due))).Compare((*v.End)) <= 0",
		// Both sides of a comparison convert.
		"(time.Time(v.Same)).Compare(time.Time(v.Start)) == 0",
		"(time.Time(v.Later)).Compare(time.Time(v.Start)) > 0",
	)
	// A conversion alone also needs the import.
	requireGenerated(t, []byte("package fixture\nimport \"time\"\ntype Stamp time.Time\ntype Input struct { A Stamp `velo:\"eqfield=B\"`; B Stamp }\n"), "import \"time\"")
}
