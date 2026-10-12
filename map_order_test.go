package velo

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"
)

func verifySortedMapKeys[K comparable, V comparable](t *testing.T, sortKeys func(map[K]V, []K) []K, values map[K]V, want []K) {
	t.Helper()
	before := maps.Clone(values)
	for _, capacity := range []int{0, 1, 2, 8} {
		buffer := make([]K, capacity)
		got := sortKeys(values, buffer)
		if !slices.Equal(got, want) {
			t.Fatalf("capacity %d: keys %v, want %v", capacity, got, want)
		}
		if len(got) > 0 && len(got) <= capacity && &got[0] != &buffer[0] {
			t.Fatalf("capacity %d: did not reuse buffer", capacity)
		}
		if !maps.Equal(values, before) {
			t.Fatal("changed the map")
		}
	}
}

func TestSortedMapKeys(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64, 1024} {
		values := make(map[string]int, size)
		for i := range size {
			values[fmt.Sprintf("%04d/~", size-i-1)] = i
		}
		verifySortedMapKeys(t, SortedMapKeys[string, int], values, slices.Sorted(maps.Keys(values)))
	}
	verifySortedMapKeys(t, SortedMapKeys[string, int], nil, nil)
	integers := map[int]string{-1: "negative", 0: "zero"}
	verifySortedMapKeys(t, SortedMapKeys[int, string], integers, []int{-1, 0})
	durations := map[time.Duration]string{-time.Hour: "negative", time.Hour: "positive"}
	verifySortedMapKeys(t, SortedMapKeys[time.Duration, string], durations, []time.Duration{-time.Hour, time.Hour})
	type key int64
	named := map[key]*int{2: new(3), -1: nil}
	verifySortedMapKeys(t, SortedMapKeys[key, *int], named, []key{-1, 2})
}

func TestSortedBoolMapKeys(t *testing.T) {
	for _, values := range []map[bool]int{nil, {}, {false: 1}, {true: 2}, {false: 1, true: 2}} {
		var want []bool
		for _, key := range []bool{false, true} {
			if _, ok := values[key]; ok {
				want = append(want, key)
			}
		}
		verifySortedMapKeys(t, SortedBoolMapKeys[int], values, want)
	}
}

func FuzzSortedMapKeys(f *testing.F) {
	for _, seed := range []string{"", "a", "ab", "ba", "a/~b", "\xff\x00", "0123456789"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		values := make(map[string]int)
		for i := range len(text) {
			values[text[i:i+1]] = i
		}
		verifySortedMapKeys(t, SortedMapKeys[string, int], values, slices.Sorted(maps.Keys(values)))
	})
}
