package rules

import (
	"math"
	"testing"
	"time"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/velotest"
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
		velotest.Modes(t, model, want)
	}
	velotest.Modes(t, &DurationExact{Value: math.MaxInt64}, nil)
	velotest.Modes(t, &DurationExact{Value: math.MaxInt64 - 1}, []velo.Issue{{Path: "/value", Rule: "eq"}})
}

func TestDurationSequence(t *testing.T) {
	velotest.Modes(t, &DurationSequence{Start: new(time.Duration(0)), End: new(time.Second), Values: []time.Duration{0, time.Second}}, nil)
	model := &DurationSequence{Start: new(time.Second), End: new(time.Duration(0)), Values: []time.Duration{-1, -1}}
	want := []velo.Issue{{Path: "/end", Rule: "gtefield"}, {Path: "/values", Rule: "unique"}, {Path: "/values/0", Rule: "gte"}, {Path: "/values/1", Rule: "gte"}}
	velotest.Modes(t, model, want)
	velotest.Modes(t, &DurationSequence{Values: []time.Duration{0}}, []velo.Issue{{Path: "/start", Rule: "required"}, {Path: "/end", Rule: "required"}})
	var decoded DurationWindow
	if err := decoded.DecodeJSON([]byte(`{"value":1000000000}`)); err != nil || decoded.Value != time.Second || !decoded.IsValid() {
		t.Fatal("duration JSON decode", decoded, err)
	}
	before := decoded
	if err := decoded.DecodeJSON([]byte(`{"value":1000000000,"unknown":true}`)); err == nil || decoded != before {
		t.Fatal("strict duration decoding changed the model", decoded, err)
	}
}
