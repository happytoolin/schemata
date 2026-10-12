package rules

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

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
