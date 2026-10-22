package compare

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo/examples/rules"
)

func checkQuota(t *testing.T, model rules.Quota) {
	t.Helper()
	if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
		t.Fatalf("%+v: velo=%v playground=%v", model, got, want)
	}
}

func TestQuotaParity(t *testing.T) {
	for _, model := range []rules.Quota{
		{},
		{Name: "pro"},
		{Plan: &rules.Plan{}, Active: true},
		{Plan: &rules.Plan{Limit: -1, Name: "Pro", Seats: []string{}, Enabled: new(false)}, Used: -1, Name: "pro", Members: nil},
		{Plan: &rules.Plan{Limit: 3, Name: "pro", Seats: []string{"a"}, Enabled: new(true)}, Used: 4, Name: "pro", Members: []string{"a", "b"}, Active: true},
	} {
		checkQuota(t, model)
	}
}

// FuzzCrossFields compares cross-struct rules on integers, text, slices, and
// bools, with and without a plan.
func FuzzCrossFields(f *testing.F) {
	f.Add(3, 3, "team", "pro", uint8(1), uint8(2), true, byte(1))
	f.Add(-1, 0, "", "", uint8(0), uint8(0), false, byte(0))
	f.Fuzz(func(t *testing.T, used, limit int, name, planName string, members, seats uint8, active bool, enabled byte) {
		model := rules.Quota{Used: used, Name: name, Members: make([]string, members%8), Active: active}
		checkQuota(t, model)
		model.Plan = &rules.Plan{Limit: limit, Name: planName, Seats: make([]string, seats%8)}
		if enabled%3 != 0 {
			model.Plan.Enabled = new(enabled%3 == 1)
		}
		checkQuota(t, model)
	})
}
