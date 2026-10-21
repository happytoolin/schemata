package upstream

import "time"

var replayTimeOrigin = time.Now().UTC()

// replayTime shifts clock-dependent captures by one shared offset before tests.
func replayTime(value, capturedOrigin time.Time) time.Time {
	if value == (time.Time{}) {
		return value
	}
	return value.Add(replayTimeOrigin.Sub(capturedOrigin))
}
