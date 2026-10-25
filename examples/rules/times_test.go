package rules

import (
	"testing"
	"time"

	"github.com/happytoolin/velo"
)

func TestTimePresence(t *testing.T) {
	stamp := time.Date(2024, 2, 29, 12, 30, 45, 123456789, time.UTC)
	assertDurationModes(t, &TimePresence{}, []velo.Issue{{Path: "/value", Rule: "required"}, {Path: "/pointer", Rule: "required"}})
	assertDurationModes(t, &TimePresence{Value: stamp, Pointer: new(time.Time{})}, []velo.Issue{{Path: "/text", Rule: "required_with"}})
	assertDurationModes(t, &TimePresence{Value: stamp, Pointer: new(time.Time{}), Text: "set"}, nil)
	zoneZero := time.Time{}.In(time.FixedZone("zero", 0))
	assertDurationModes(t, &TimePresence{Value: zoneZero, Pointer: new(stamp), Text: "set"}, nil)
}

func TestTimeInstantComparisons(t *testing.T) {
	anchor := time.Now()
	zone := anchor.In(time.FixedZone("other", -7*3600))
	model := &TimeComparisons{Anchor: anchor, Equal: zone, Different: anchor.Add(time.Nanosecond), Before: anchor.Add(-time.Nanosecond), NotAfter: zone, After: anchor.Add(time.Nanosecond), NotBefore: zone}
	assertDurationModes(t, model, nil)
	model.Equal, model.Different, model.Before, model.After = anchor.Add(time.Nanosecond), zone, zone, zone
	model.NotAfter, model.NotBefore = anchor.Add(time.Nanosecond), anchor.Add(-time.Nanosecond)
	assertDurationModes(t, model, []velo.Issue{{Path: "/equal", Rule: "eqfield"}, {Path: "/different", Rule: "nefield"}, {Path: "/before", Rule: "ltfield"}, {Path: "/not_after", Rule: "ltefield"}, {Path: "/after", Rule: "gtfield"}, {Path: "/not_before", Rule: "gtefield"}})
	assertDurationModes(t, &TimePointerComparisons{Anchor: new(anchor), Value: new(zone), End: new(anchor.Add(time.Nanosecond))}, nil)
	assertDurationModes(t, &TimePointerComparisons{}, nil)
	assertDurationModes(t, &TimePointerComparisons{Value: new(anchor)}, []velo.Issue{{Path: "/value", Rule: "eqfield"}})
}

func TestTimeClockAndOmission(t *testing.T) {
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	assertDurationModes(t, &TimeClock{Future: future, FutureEqual: new(future), Past: past, PastEqual: new(past)}, nil)
	assertDurationModes(t, &TimeClock{Future: past, FutureEqual: new(past), Past: future, PastEqual: new(future)}, []velo.Issue{{Path: "/future", Rule: "gt"}, {Path: "/future_equal", Rule: "gte"}, {Path: "/past", Rule: "lt"}, {Path: "/past_equal", Rule: "lte"}})
	assertDurationModes(t, &TimeOmission{Zero: new(time.Time{})}, nil)
	assertDurationModes(t, &TimeOmission{Empty: past, Zero: new(past), Nil: new(time.Time{})}, []velo.Issue{{Path: "/empty", Rule: "gt"}, {Path: "/zero", Rule: "gt"}, {Path: "/nil", Rule: "gt"}})
}

func TestTimeTraversalAndJSON(t *testing.T) {
	stamp := time.Date(2024, 2, 29, 12, 30, 45, 123456789, time.FixedZone("offset", 3600))
	model := &TimeTraversal{List: []time.Time{stamp, {}}, Values: map[string]*time.Time{"b": nil, "a": new(time.Time{})}}
	assertDurationModes(t, model, []velo.Issue{{Path: "/list/1", Rule: "required"}, {Path: "/values/b", Rule: "required"}})
	assertDurationModes(t, &TimeStorage{Values: [][]*time.Time{{nil}}}, nil)
	assertDurationModes(t, &TimeStorage{}, []velo.Issue{{Path: "/values", Rule: "min"}})
	var decoded TimePresence
	if err := decoded.DecodeJSON([]byte(`{"value":"2024-02-29T12:30:45.123456789+01:00","pointer":"2024-02-29T12:30:45.123456789+01:00","text":"set"}`)); err != nil || !decoded.Value.Equal(stamp) || decoded.Pointer == nil || !decoded.Pointer.Equal(stamp) || !decoded.Check() {
		t.Fatal("time JSON decoding", decoded, err)
	}
	before := decoded
	for _, body := range []string{`{"value":"invalid"}`, `{"value":"2024-02-29T12:30:45Z","unknown":true}`} {
		if err := decoded.DecodeJSON([]byte(body)); err == nil || decoded != before {
			t.Fatal("failed time decoding changed the model", decoded, err)
		}
	}
}

func TestTimePaths(t *testing.T) {
	anchor := time.Date(2024, 2, 29, 1, 2, 3, 4, time.UTC)
	zone := anchor.In(time.FixedZone("other", 3600))
	model := &TimePaths{Anchor: &TimePathAnchor{Value: new(anchor)}, Equal: zone, Different: anchor.Add(time.Nanosecond), Before: anchor.Add(-time.Nanosecond), NotAfter: zone, After: anchor.Add(time.Nanosecond), NotBefore: zone}
	assertDurationModes(t, model, nil)
	for _, missing := range []*TimePathAnchor{nil, {}} {
		model.Anchor = missing
		assertDurationModes(t, model, []velo.Issue{{Path: "/equal", Rule: "eqcsfield"}, {Path: "/before", Rule: "ltcsfield"}, {Path: "/not_after", Rule: "ltecsfield"}, {Path: "/after", Rule: "gtcsfield"}, {Path: "/not_before", Rule: "gtecsfield"}})
	}
}

func TestNamedTimes(t *testing.T) {
	now := time.Now()
	later := Stamp(now.Add(time.Hour))
	assertDurationModes(t, &NamedTimes{Start: Stamp(now), End: new(now.In(time.FixedZone("other", 3600))), Same: Stamp(now), Later: &later}, nil)
	assertDurationModes(t, &NamedTimes{End: new(now), Same: Stamp(now.Add(1)), Later: new(Stamp{}), Past: later}, []velo.Issue{
		{Path: "/start", Rule: "required"}, {Path: "/same", Rule: "eqfield"}, {Path: "/later", Rule: "gtfield"}, {Path: "/past", Rule: "lt"},
	})
}
