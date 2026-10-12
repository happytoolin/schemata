package velo

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"testing"
	"time"
)

func verifyMapKeys[K comparable](t *testing.T, entries iter.Seq[K], keys []K) {
	t.Helper()
	for _, limit := range []int{0, 1, 2, len(keys)} {
		var got []K
		for key := range entries {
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

func TestOrderedMapKeys(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64, 1024} {
		values := make(map[string]int, size)
		for i := range size {
			values[fmt.Sprintf("%04d/~", size-i-1)] = i
		}
		verifyMapKeys(t, OrderedMapKeys(values), slices.Sorted(maps.Keys(values)))
	}
	verifyMapKeys(t, OrderedMapKeys(map[string]int(nil)), nil)
	integers := map[int]string{-1: "negative", 0: "zero"}
	verifyMapKeys(t, OrderedMapKeys(integers), []int{-1, 0})
	durations := map[time.Duration]string{-time.Hour: "negative", time.Hour: "positive"}
	verifyMapKeys(t, OrderedMapKeys(durations), []time.Duration{-time.Hour, time.Hour})
	type key int64
	named := map[key]*int{2: new(3), -1: nil}
	verifyMapKeys(t, OrderedMapKeys(named), []key{-1, 2})
}

func TestBoolMapKeys(t *testing.T) {
	for _, values := range []map[bool]int{nil, {}, {false: 1}, {true: 2}, {false: 1, true: 2}} {
		var keys []bool
		for _, key := range []bool{false, true} {
			if _, ok := values[key]; ok {
				keys = append(keys, key)
			}
		}
		verifyMapKeys(t, BoolMapKeys(values), keys)
	}
}

func FuzzOrderedMapKeys(f *testing.F) {
	for _, seed := range []string{"", "a", "ab", "ba", "a/~b", "\xff\x00", "0123456789"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		values := make(map[string]int)
		for i := range len(text) {
			values[text[i:i+1]] = i
		}
		verifyMapKeys(t, OrderedMapKeys(values), slices.Sorted(maps.Keys(values)))
	})
}
