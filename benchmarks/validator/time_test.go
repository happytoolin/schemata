package compare

import (
	"slices"
	"testing"
	"time"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
	"github.com/happytoolin/velo/examples/rules"
)

func FuzzUpstreamTimes(f *testing.F) {
	for _, seconds := range []int64{-62135596800, -1, 0, 1709168523, 253402300799} {
		for _, mask := range []uint8{0, 1, 2, 3, 7, 255} {
			f.Add(seconds, int32(123456789), int32(3600), mask)
		}
	}
	f.Fuzz(func(t *testing.T, seconds int64, nanoseconds, offset int32, mask uint8) {
		for _, model := range fuzzTimeModels(seconds, nanoseconds, offset, mask) {
			c := upstream.Case{Struct: true, Times: true, RequiredStruct: true, Value: model, Model: model}
			got, peer := verifyModes(t, model), upstreamIssues(nil, c)
			if !slices.Equal(got, peer) {
				t.Fatalf("time issues differ: %T Velo=%v peer=%v", model, got, peer)
			}
		}
	})
}

// fuzzTimeModels returns the time models of FuzzUpstreamTimes around one
// anchor time. Each bit of mask swaps two times or clears one field.
func fuzzTimeModels(seconds int64, nanoseconds, offset int32, mask uint8) []velo.Validator {
	seconds %= 253402300800
	anchor := time.Unix(seconds, int64(nanoseconds)).UTC()
	zone := anchor.In(time.FixedZone("other", int(offset%86400)))
	before, after := anchor.Add(-time.Nanosecond), anchor.Add(time.Nanosecond)
	if mask&1 != 0 {
		before, after = after, before
	}
	equal, different := zone, anchor.Add(time.Nanosecond)
	if mask&2 != 0 {
		equal, different = different, equal
	}
	comparisons := &rules.TimeComparisons{Anchor: anchor, Equal: equal, Different: different, Before: before, NotAfter: before, After: after, NotBefore: after}
	paths := &rules.TimePaths{Anchor: &rules.TimePathAnchor{Value: new(anchor)}, Equal: equal, Different: different, Before: before, NotAfter: before, After: after, NotBefore: after}
	if mask&4 != 0 {
		paths.Anchor = nil
	} else if mask&8 != 0 {
		paths.Anchor.Value = nil
	}
	presence := &rules.TimePresence{Value: zone, Pointer: new(time.Time{}), Text: "present"}
	if mask&16 != 0 {
		presence.Value = time.Time{}
	}
	if mask&32 != 0 {
		presence.Pointer = nil
	}
	if mask&64 != 0 {
		presence.Text = ""
	}
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	if mask&128 != 0 {
		past, future = future, past
	}
	clock := &rules.TimeClock{Future: future, FutureEqual: new(future), Past: past, PastEqual: new(past)}
	// go-playground checks a type that converts to time.Time as a time.
	named := &rules.NamedTimes{Start: rules.Stamp(presence.Value), End: new(anchor), Same: rules.Stamp(equal), Later: new(rules.Stamp(after)), Past: rules.Stamp(past)}
	if mask&4 != 0 {
		named.Later = nil
	}
	return []velo.Validator{comparisons, paths, presence, clock, named}
}
