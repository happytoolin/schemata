package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// mapOrderedCalls are upstream calls in a loop over a Go map. The capture
// numbers the runs of a call in the order of the calls, and map order changes
// between captures. So the importer numbers these runs by tag and value, and
// a case ID names the same input after each capture.
var mapOrderedCalls = []string{"TestPostCodeByIso3166Alpha2:14872"}

// stableSequences numbers the runs of each map-ordered call by tag and value.
func stableSequences(calls []capturedCall) error {
	for _, key := range mapOrderedCalls {
		var group []int
		for n, c := range calls {
			if fmt.Sprintf("%s:%d", c.Function, c.Line) == key {
				group = append(group, n)
			}
		}
		if len(group) == 0 {
			return fmt.Errorf("map-ordered call %s is not in the capture", key)
		}
		slices.SortStableFunc(group, func(a, b int) int {
			return cmp.Or(strings.Compare(calls[a].Tag, calls[b].Tag), strings.Compare(calls[a].Value.Literal, calls[b].Value.Literal))
		})
		for sequence, n := range group {
			calls[n].Sequence = sequence + 1
		}
	}
	return nil
}
