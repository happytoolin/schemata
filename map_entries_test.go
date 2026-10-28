package velo

import (
	"iter"
	"slices"
	"testing"
)

func verifyMapEntries[K comparable, V comparable](t *testing.T, entries iter.Seq2[K, V], keys []K, values map[K]V) {
	t.Helper()
	for _, limit := range []int{0, 1, 2, len(keys)} {
		var got []K
		for key, value := range entries {
			if value != values[key] {
				t.Fatalf("key %v: value %v, want %v", key, value, values[key])
			}
			got = append(got, key)
			if limit > 0 && len(got) == limit {
				break
			}
		}
		want := keys
		if limit > 0 {
			want = keys[:min(limit, len(keys))]
		}
		if !slices.Equal(got, want) {
			t.Fatalf("limit %d: keys %v, want %v", limit, got, want)
		}
	}
}

func TestBoolMapEntries(t *testing.T) {
	for _, values := range []map[bool]int{nil, {}, {false: 1}, {true: 2}, {false: 1, true: 2}} {
		var keys []bool
		for _, key := range []bool{false, true} {
			if _, ok := values[key]; ok {
				keys = append(keys, key)
			}
		}
		verifyMapEntries(t, BoolMapEntries(values), keys, values)
	}
}
