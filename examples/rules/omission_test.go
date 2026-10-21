package rules

import (
	"math"
	"testing"

	"github.com/happytoolin/velo"
)

func TestOmissionControls(t *testing.T) {
	assertDurationModes(t, &OmitEmpty{}, nil)
	assertDurationModes(t, &OmitZero{}, nil)
	assertDurationModes(t, &OmitNil{}, []velo.Issue{{Path: "/number", Rule: "min"}})
	assertDurationModes(t, &OmitEmpty{Pointer: new(0), Values: []int{}, Nested: &OmissionNested{}}, []velo.Issue{
		{Path: "/pointer", Rule: "min"}, {Path: "/values", Rule: "required"}, {Path: "/nested/name", Rule: "required"},
	})
	assertDurationModes(t, &OmitZero{Pointer: new(0), Values: []int{}}, nil)
	assertDurationModes(t, &OmitNil{Number: 2, Pointer: new(0), Values: []int{}, Nested: &OmissionNested{}}, []velo.Issue{
		{Path: "/pointer", Rule: "min"}, {Path: "/values", Rule: "required"}, {Path: "/nested/name", Rule: "required"},
	})
	assertDurationModes(t, &OmitEmpty{Text: "a", Number: 1, Duration: 1, Pointer: new(1), Values: []int{1, 2}}, []velo.Issue{
		{Path: "/text", Rule: "min"}, {Path: "/number", Rule: "min"}, {Path: "/duration", Rule: "min"},
		{Path: "/pointer", Rule: "min"}, {Path: "/values/0", Rule: "min"},
	})
	assertDurationModes(t, &OmitZero{Text: "ok", Number: 2, Fraction: math.Copysign(0, -1), Pointer: new(2), Values: []int{2}}, nil)
	assertDurationModes(t, &OmitZero{Fraction: math.NaN()}, []velo.Issue{{Path: "/fraction", Rule: "gt"}})
}

func TestOmissionTagOrder(t *testing.T) {
	assertDurationModes(t, &OmissionOrder{Values: []string{"", "ab", "a"}}, []velo.Issue{
		{Path: "/required", Rule: "required"}, {Path: "/bound", Rule: "min"},
		{Path: "/pointer", Rule: "required"}, {Path: "/values/2", Rule: "min"},
	})
	assertDurationModes(t, &OmissionOrder{Required: 2, Bound: 3, Pointer: new(2), Values: []string{"", "ab"}}, nil)
}
