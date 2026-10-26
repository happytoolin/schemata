package rules

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/happytoolin/velo"
)

func TestMapFixedKeys(t *testing.T) {
	assertDurationModes(t, &MapFixedKeys{}, nil)
	assertDurationModes(t, &MapFixedKeys{
		Text: map[string]string{}, Integer: map[int]int{}, Long: map[int64]int{},
		Duration: map[time.Duration]int{}, Boolean: map[bool]int{}, KeyOnly: map[string]int{},
		Nested: map[string]*MapChild{},
	}, nil)
	assertDurationModes(t, &MapFixedKeys{
		Text: map[string]string{"a/~": "ok"}, Integer: map[int]int{-1: 1}, Long: map[int64]int{-1: 1},
		Duration: map[time.Duration]int{time.Second: 1}, Boolean: map[bool]int{false: 1},
		KeyOnly: map[string]int{"x": 0}, Nested: map[string]*MapChild{"k": {Name: "ok"}},
	}, nil)
	assertDurationModes(t, &MapFixedKeys{
		Text: map[string]string{"a/~": "bad"}, Integer: map[int]int{-1: 0}, Long: map[int64]int{-1: 0},
		Duration: map[time.Duration]int{time.Second: 0}, Boolean: map[bool]int{false: 0},
		Nested: map[string]*MapChild{"k": nil},
	}, []velo.Issue{
		{Path: "/text/a~1~0", Rule: "eq"}, {Path: "/integer/-1", Rule: "eq"}, {Path: "/long/-1", Rule: "eq"},
		{Path: "/duration/1000000000", Rule: "eq"}, {Path: "/boolean/false", Rule: "eq"},
		{Path: "/nested/k", Rule: "required"},
	})
	assertDurationModes(t, &MapFixedKeys{
		Text: map[string]string{"other": "ok"}, Integer: map[int]int{0: 1}, Long: map[int64]int{0: 1},
		Duration: map[time.Duration]int{0: 1}, Boolean: map[bool]int{true: 1},
		KeyOnly: map[string]int{"y": 0}, Nested: map[string]*MapChild{"other": {Name: "ok"}},
	}, []velo.Issue{
		{Path: "/text/other", Rule: "eq"}, {Path: "/integer/0", Rule: "eq"}, {Path: "/long/0", Rule: "eq"},
		{Path: "/duration/0", Rule: "eq"}, {Path: "/boolean/true", Rule: "eq"},
		{Path: "/key_only/y", Rule: "eq"}, {Path: "/nested/other", Rule: "eq"},
	})
	assertDurationModes(t, &MapFixedKeys{
		Text:    map[string]string{"a/~": "ok", "a": "bad", "z": "bad"},
		Integer: map[int]int{-1: 1, 0: 0}, KeyOnly: map[string]int{"x": 0, "y": 0},
		Nested: map[string]*MapChild{"k": {}},
	}, []velo.Issue{
		{Path: "/text/a", Rule: "eq"}, {Path: "/text/a", Rule: "eq"},
		{Path: "/text/z", Rule: "eq"}, {Path: "/text/z", Rule: "eq"},
		{Path: "/integer/0", Rule: "eq"}, {Path: "/integer/0", Rule: "eq"},
		{Path: "/key_only/y", Rule: "eq"}, {Path: "/nested/k/name", Rule: "required"},
	})
}

func TestMapFixedKeyOnly(t *testing.T) {
	assertDurationModes(t, &MapFixedKeyOnly{}, nil)
	assertDurationModes(t, &MapFixedKeyOnly{
		Slices: map[string][]int{}, Maps: map[bool]map[int]int{},
		Any: map[time.Duration]any{}, Child: map[string]MapChild{},
	}, nil)
	assertDurationModes(t, &MapFixedKeyOnly{
		Slices: map[string][]int{"x": {0, -1}}, Maps: map[bool]map[int]int{false: nil},
		Any: map[time.Duration]any{time.Second: nil}, Child: map[string]MapChild{"k": {Name: "ok"}},
	}, nil)
	assertDurationModes(t, &MapFixedKeyOnly{
		Slices: map[string][]int{"other": nil}, Maps: map[bool]map[int]int{true: nil},
		Any: map[time.Duration]any{0: nil}, Child: map[string]MapChild{"other": {}},
	}, []velo.Issue{
		{Path: "/slices/other", Rule: "eq"}, {Path: "/maps/true", Rule: "eq"},
		{Path: "/any/0", Rule: "eq"}, {Path: "/child/other", Rule: "eq"},
		{Path: "/child/other/name", Rule: "required"},
	})
	assertDurationModes(t, &MapFixedKeyOnly{Child: map[string]MapChild{"k": {}}}, []velo.Issue{
		{Path: "/child/k/name", Rule: "required"},
	})
	assertDurationModes(t, &MapFixedKeyOnly{
		Slices: map[string][]int{"x": nil, "a": nil}, Child: map[string]MapChild{"z": {}, "k": {}},
	}, []velo.Issue{
		{Path: "/slices/a", Rule: "eq"}, {Path: "/child/k/name", Rule: "required"},
		{Path: "/child/z", Rule: "eq"}, {Path: "/child/z/name", Rule: "required"},
	})
}

func TestMapOrderAndPaths(t *testing.T) {
	model := &MapEntries{Values: map[string]string{"z": "", "a/~.[x]": "", "": ""}}
	want := []velo.Issue{
		{Path: "/values/", Rule: "min"}, {Path: "/values/", Rule: "required"},
		{Path: "/values/a~1~0.[x]", Rule: "required"}, {Path: "/values/z", Rule: "required"},
		{Path: "/tail", Rule: "required"},
	}
	for range 20 {
		assertDurationModes(t, model, want)
	}
	assertDurationModes(t, &MapBoolKeys{Values: map[bool]int{true: 0, false: 0}}, []velo.Issue{
		{Path: "/values/false", Rule: "min"}, {Path: "/values/true", Rule: "min"},
	})
	assertDurationModes(t, &MapNestedValues{Values: map[string]map[int][]*MapChild{
		"x": {2: {nil}, -1: {{Name: ""}, nil}},
	}}, []velo.Issue{
		{Path: "/values/x/-1/0/name", Rule: "required"}, {Path: "/values/x/-1/1", Rule: "required"},
		{Path: "/values/x/2/0", Rule: "required"},
	})
	assertDurationModes(t, &MapStructValues{Values: map[string]*MapChild{"too long": {}, "ok": nil}}, []velo.Issue{
		{Path: "/values/too long", Rule: "max"}, {Path: "/values/too long/name", Rule: "required"},
	})
}

func TestMapEntryRulePaths(t *testing.T) {
	model := &MapEntryRules{
		Scalars:  map[string]string{"zz": "", "a/~": "long", "b": ""},
		Pointers: map[string]*MapChild{"long": nil, "other": {}},
		Slices:   map[string][]int{"long": nil, "other": {0}},
	}
	want := []velo.Issue{
		{Path: "/scalars/a~1~0", Rule: "max"}, {Path: "/scalars/a~1~0", Rule: "max"},
		{Path: "/scalars/b", Rule: "min"},
		{Path: "/scalars/zz", Rule: "max"}, {Path: "/scalars/zz", Rule: "min"},
		{Path: "/pointers/long", Rule: "max"}, {Path: "/pointers/long", Rule: "required"},
		{Path: "/pointers/other", Rule: "max"}, {Path: "/pointers/other/name", Rule: "required"},
		{Path: "/slices/long", Rule: "max"}, {Path: "/slices/long", Rule: "min"},
		{Path: "/slices/other", Rule: "max"}, {Path: "/slices/other/0", Rule: "min"},
	}
	assertDurationModes(t, model, want)
	for _, limit := range []int{3, 4, 5, 8, 9, 10, len(want), len(want) + 1} {
		got := model.AppendIssues(nil, limit)
		if !slices.Equal(got, want[:min(limit, len(want))]) {
			t.Fatalf("map limit %d: %v", limit, got)
		}
	}
	model.Scalars = map[string]string{"a": "ok"}
	model.Pointers = map[string]*MapChild{"b": {Name: "ok"}}
	model.Slices = map[string][]int{"c": {1}}
	assertDurationModes(t, model, nil)
}

func TestMapOrderAcrossSizes(t *testing.T) {
	for _, size := range []int{0, 1, 2, 8, 9, 32, 128} {
		model := &MapEntries{Values: make(map[string]string, size), Tail: "ok"}
		var want []velo.Issue
		for i := range size {
			model.Values[fmt.Sprintf("%03d", size-i-1)] = ""
			want = append(want, velo.Issue{Path: fmt.Sprintf("/values/%03d", i), Rule: "required"})
		}
		assertDurationModes(t, model, want)
	}
}

func TestMapPresenceAndOmission(t *testing.T) {
	assertDurationModes(t, &MapBounds{}, []velo.Issue{
		{Path: "/values", Rule: "required"}, {Path: "/values", Rule: "min"}, {Path: "/equal", Rule: "eq"},
	})
	assertDurationModes(t, &MapBounds{Values: map[string]int{}, Equal: map[int]string{1: "a", 2: "b"}}, []velo.Issue{{Path: "/values", Rule: "min"}})
	assertDurationModes(t, &MapBounds{Values: map[string]int{"a": 0, "b": 0}, Equal: map[int]string{1: "a", 2: "b"}}, nil)
	assertDurationModes(t, &MapOmission{}, nil)
	assertDurationModes(t, &MapOmission{Empty: map[string]int{}, Zero: map[string]int{}, Nil: map[string]int{}}, []velo.Issue{
		{Path: "/empty", Rule: "min"}, {Path: "/nil", Rule: "min"},
	})
	assertDurationModes(t, &MapConditional{Mode: "active"}, []velo.Issue{
		{Path: "/data", Rule: "required_if"}, {Path: "/text", Rule: "required_if"},
	})
	assertDurationModes(t, &MapConditional{Mode: "active", Data: map[string]any{}}, nil)
}

func TestMapUniqueAndDecode(t *testing.T) {
	assertDurationModes(t, &MapUnique{}, nil)
	assertDurationModes(t, &MapUnique{Values: map[string]float64{"a": 1, "b": 1}, Pointers: map[int]*int{1: new(0), 2: new(0)}}, []velo.Issue{
		{Path: "/values", Rule: "unique"}, {Path: "/pointers", Rule: "unique"},
	})
	assertDurationModes(t, &MapUnique{Values: map[string]float64{"a": math.NaN(), "b": math.NaN()}, Pointers: map[int]*int{1: nil, 2: new(0)}}, nil)
	assertDurationModes(t, &MapUnique{Pointers: map[int]*int{1: nil, 2: nil}}, []velo.Issue{{Path: "/pointers", Rule: "unique"}})
	var decoded MapNestedValues
	if err := decoded.DecodeJSON([]byte(`{"values":{"x":{"-1":[{"name":"ok"}]}}}`)); err != nil || !decoded.Check() {
		t.Fatal("map decode", decoded, err)
	}
	before := decoded.Values["x"][-1][0]
	if err := decoded.DecodeJSON([]byte(`{"values":{"x":{"-1":[{"name":"changed","unknown":true}]}}}`)); err == nil || decoded.Values["x"][-1][0] != before {
		t.Fatal("failed map decode changed the receiver", decoded, err)
	}
}

func TestMapNamedKeys(t *testing.T) {
	wide := MapWide{Name: "ok"}
	assertDurationModes(t, &MapNamedKeys{
		Names: map[MapKey]string{"en": "a"}, Wide: map[MapKey]MapWide{"en": wide}, Small: map[int8]int{0: 1},
		Unsigned: map[uint64]string{math.MaxUint64: "a"}, Ports: map[uint16]MapWide{443: wide},
		Flags: map[MapFlag]int{true: 1}, Switches: map[MapFlag]MapWide{false: wide},
	}, nil)
	assertDurationModes(t, &MapNamedKeys{
		Names:    map[MapKey]string{"pt": "", "EN": "a", "xxx": "a"},
		Wide:     map[MapKey]MapWide{"b": {}, "A": wide},
		Small:    map[int8]int{10: 0, -1: 1, 2: 0},
		Unsigned: map[uint64]string{math.MaxUint64: "", 1: ""},
		Ports:    map[uint16]MapWide{8080: {}, 79: wide},
		Flags:    map[MapFlag]int{true: 0, false: 0},
		Switches: map[MapFlag]MapWide{true: {}, false: {}},
	}, []velo.Issue{
		{Path: "/names/EN", Rule: "lowercase"}, {Path: "/names/pt", Rule: "required"}, {Path: "/names/xxx", Rule: "len"},
		{Path: "/wide/A", Rule: "lowercase"}, {Path: "/wide/b/name", Rule: "required"},
		{Path: "/small/-1", Rule: "min"}, {Path: "/small/2", Rule: "min"}, {Path: "/small/10", Rule: "min"},
		{Path: "/unsigned/1", Rule: "required"}, {Path: "/unsigned/18446744073709551615", Rule: "required"},
		{Path: "/ports/79", Rule: "min"}, {Path: "/ports/8080/name", Rule: "required"},
		{Path: "/flags/false", Rule: "min"}, {Path: "/flags/true", Rule: "min"},
		{Path: "/switches/false/name", Rule: "required"}, {Path: "/switches/true/name", Rule: "required"},
	})
	// More keys than the stack buffer holds.
	model := &MapNamedKeys{Wide: map[MapKey]MapWide{}, Ports: map[uint16]MapWide{}}
	var want []velo.Issue
	for i := range 9 {
		model.Wide[MapKey(fmt.Sprint(i))] = MapWide{}
		want = append(want, velo.Issue{Path: fmt.Sprintf("/wide/%d/name", i), Rule: "required"})
	}
	for i := range 9 {
		model.Ports[uint16(100-i)] = MapWide{}
		want = append(want, velo.Issue{Path: fmt.Sprintf("/ports/%d/name", 92+i), Rule: "required"})
	}
	assertDurationModes(t, model, want)
}
