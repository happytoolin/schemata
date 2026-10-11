package rules

import (
	"math"
	"testing"

	"github.com/happytoolin/velo"
)

func TestConditionalTruthTables(t *testing.T) {
	for _, test := range []struct {
		mode    string
		enabled bool
		present bool
		paths   []string
	}{
		{"", false, false, []string{"required_unless", "required_without", "required_without_all"}},
		{"active user", false, false, []string{"required_with", "required_without"}},
		{"", true, false, []string{"required_with", "required_without"}},
		{"active user", true, false, []string{"required_if", "required_with", "required_with_all", "skip_unless"}},
		{"", false, true, []string{"excluded_unless", "excluded_without", "excluded_without_all"}},
		{"active user", false, true, []string{"excluded_with"}},
		{"", true, true, []string{"excluded_with", "excluded_without"}},
		{"active user", true, true, []string{"excluded_if", "excluded_with", "excluded_with_all"}},
	} {
		model := &ConditionalRules{Mode: test.mode, Enabled: test.enabled}
		if test.present {
			model.RequiredIf, model.RequiredUnless, model.RequiredWith = new(""), new(""), new("")
			model.RequiredWithAll, model.RequiredWithout, model.RequiredWithoutAll = new(""), new(""), new("")
			model.ExcludedIf, model.ExcludedUnless, model.ExcludedWith = new(""), new(""), new("")
			model.ExcludedWithAll, model.ExcludedWithout, model.ExcludedWithoutAll = new(""), new(""), new("")
			model.SkipUnless = new("")
		}
		var want []velo.Issue
		for _, path := range test.paths {
			want = append(want, velo.Issue{Path: "/" + path, Rule: path})
		}
		assertDurationModes(t, model, want)
	}
}

func TestConditionalValuesAndPaths(t *testing.T) {
	for _, text := range []*string{nil, new("nil")} {
		assertDurationModes(t, &ConditionalNilText{Text: text}, []velo.Issue{{Path: "/value", Rule: "required_if"}})
	}
	assertDurationModes(t, &ConditionalNilText{Text: new("")}, nil)
	for _, flag := range []*bool{nil, new(false)} {
		assertDurationModes(t, &ConditionalNilFlag{Flag: flag}, []velo.Issue{{Path: "/value", Rule: "required_if"}})
	}
	assertDurationModes(t, &ConditionalNilFlag{Flag: new(true)}, nil)
	assertDurationModes(t, &ConditionalPath{}, []velo.Issue{{Path: "/value", Rule: "required_without"}})
	assertDurationModes(t, &ConditionalPath{Parent: &ConditionalParent{Text: new("red green"), Pointer: new(0)}}, []velo.Issue{{Path: "/value", Rule: "required_if"}})
	assertDurationModes(t, &ConditionalPath{Parent: &ConditionalParent{Text: new("other"), Pointer: new(0)}}, nil)
	assertDurationModes(t, &ConditionalValues{Duration: math.MaxInt64, Fraction: 0.5}, []velo.Issue{
		{Path: "/text", Rule: "required_if"}, {Path: "/empty", Rule: "required_if"}, {Path: "/absent", Rule: "required_if"},
	})
	assertDurationModes(t, &ConditionalValues{Duration: math.MaxInt64 - 1, Fraction: 0.5, Items: []int{}, Pointer: new(0)}, nil)
	assertDurationModes(t, &ConditionalValues{Flag: true, Items: []int{1}, List: []int{}}, nil)
	assertDurationModes(t, &ConditionalValues{Flag: true, Items: []int{1}}, []velo.Issue{{Path: "/list", Rule: "required_with"}})
	assertDurationModes(t, &ConditionalStruct{Mode: true}, nil)
	assertDurationModes(t, &ConditionalStruct{Mode: true, Value: ConditionalStructValue{Pointer: new(0)}}, []velo.Issue{{Path: "/value", Rule: "excluded_if"}})
}

func TestConditionalTagOrder(t *testing.T) {
	assertDurationModes(t, &ConditionalOrder{Mode: "active", Values: []string{"", "ok"}}, []velo.Issue{
		{Path: "/before", Rule: "min"}, {Path: "/before", Rule: "required_if"},
		{Path: "/after", Rule: "required_if"}, {Path: "/after", Rule: "min"},
		{Path: "/later", Rule: "skip_unless"}, {Path: "/later", Rule: "min"},
		{Path: "/values/0", Rule: "required_if"},
	})
	assertDurationModes(t, &ConditionalOrder{Before: 1, After: 1, Later: "a"}, []velo.Issue{{Path: "/later", Rule: "min"}})
}
