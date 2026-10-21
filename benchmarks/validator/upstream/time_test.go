package upstream

import (
	"testing"
	"time"
)

func TestReplayTime(t *testing.T) {
	origin := time.Date(2024, 1, 2, 3, 4, 5, 123456789, time.UTC)
	first := origin.Add(time.Hour).In(time.FixedZone("other", 3600))
	second := first.Add(time.Nanosecond)
	x, y := replayTime(first, origin), replayTime(second, origin)
	if !x.Equal(replayTimeOrigin.Add(time.Hour)) || y.Sub(x) != time.Nanosecond || x.Location() != first.Location() {
		t.Fatal("clock replay lost offset, precision or location", x, y)
	}
	if replayTime(time.Time{}, origin) != (time.Time{}) {
		t.Fatal("clock replay changed the zero time")
	}
	ancient := time.Date(1, 1, 2, 0, 0, 0, 1, time.UTC)
	if !replayTime(ancient, origin).Equal(ancient.Add(replayTimeOrigin.Sub(origin))) {
		t.Fatal("clock replay clamped an ancient timestamp")
	}
}
