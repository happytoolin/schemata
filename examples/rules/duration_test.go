package rules

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/happytoolin/velo"
)

func TestDurationWindow(t *testing.T) {
	for _, test := range []struct {
		value time.Duration
		rule  string
	}{
		{-time.Second, "min"}, {0, "min"}, {500*time.Millisecond - 1, "min"},
		{500 * time.Millisecond, ""}, {time.Second, ""}, {1500 * time.Millisecond, ""},
		{1500*time.Millisecond + 1, "max"}, {math.MaxInt64, "max"}, {math.MinInt64, "min"},
	} {
		model := &DurationWindow{Value: test.value}
		var want []velo.Issue
		if test.rule != "" {
			want = []velo.Issue{{Path: "/value", Rule: test.rule}}
		}
		assertDurationModes(t, model, want)
	}
	assertDurationModes(t, &DurationExact{Value: math.MaxInt64}, nil)
	assertDurationModes(t, &DurationExact{Value: math.MaxInt64 - 1}, []velo.Issue{{Path: "/value", Rule: "eq"}})
}

func TestDurationSequence(t *testing.T) {
	assertDurationModes(t, &DurationSequence{Start: new(time.Duration(0)), End: new(time.Second), Values: []time.Duration{0, time.Second}}, nil)
	model := &DurationSequence{Start: new(time.Second), End: new(time.Duration(0)), Values: []time.Duration{-1, -1}}
	want := []velo.Issue{{Path: "/end", Rule: "gtefield"}, {Path: "/values", Rule: "unique"}, {Path: "/values/0", Rule: "gte"}, {Path: "/values/1", Rule: "gte"}}
	assertDurationModes(t, model, want)
	assertDurationModes(t, &DurationSequence{Values: []time.Duration{0}}, []velo.Issue{{Path: "/start", Rule: "required"}, {Path: "/end", Rule: "required"}})
	var decoded DurationWindow
	if err := decoded.DecodeJSON([]byte(`{"value":1000000000}`)); err != nil || decoded.Value != time.Second || !decoded.Check() {
		t.Fatal("duration JSON decode", decoded, err)
	}
	before := decoded
	if err := decoded.DecodeJSON([]byte(`{"value":1000000000,"unknown":true}`)); err == nil || decoded != before {
		t.Fatal("strict duration decoding changed the model", decoded, err)
	}
}

func assertDurationModes(t *testing.T, model interface {
	Check() bool
	Validate() error
	ValidateAll() []velo.Issue
	AppendIssues([]velo.Issue, int) []velo.Issue
}, want []velo.Issue) {
	t.Helper()
	if model.Check() != (len(want) == 0) || !slices.Equal(model.ValidateAll(), want) {
		t.Fatalf("duration result: %v, want %v", model.ValidateAll(), want)
	}
	err := model.Validate()
	if len(want) == 0 {
		if err != nil {
			t.Fatal(err)
		}
	} else if err != want[0] {
		t.Fatalf("first issue %v, want %v", err, want[0])
	}
	prefix := velo.Issue{Path: "/retained", Rule: "retained"}
	for _, limit := range []int{-1, 0, 1, 2} {
		issues := want
		if limit < 0 {
			issues = nil
		} else if limit > 0 {
			issues = issues[:min(limit, len(issues))]
		}
		got := model.AppendIssues([]velo.Issue{prefix}, limit)
		if !slices.Equal(got, append([]velo.Issue{prefix}, issues...)) {
			t.Fatalf("duration issue limit %d: %v", limit, got)
		}
	}
}
