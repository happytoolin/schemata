package velo

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"testing"
	"time"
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

func TestOrderedMapEntries(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64, 1024} {
		values := make(map[string]int, size)
		for i := range size {
			values[fmt.Sprintf("%04d/~", size-i-1)] = i
		}
		verifyMapEntries(t, OrderedMapEntries(values), slices.Sorted(maps.Keys(values)), values)
	}
	verifyMapEntries(t, OrderedMapEntries(map[string]int(nil)), nil, nil)
	integers := map[int]string{-1: "negative", 0: "zero"}
	verifyMapEntries(t, OrderedMapEntries(integers), []int{-1, 0}, integers)
	durations := map[time.Duration]string{-time.Hour: "negative", time.Hour: "positive"}
	verifyMapEntries(t, OrderedMapEntries(durations), []time.Duration{-time.Hour, time.Hour}, durations)
	type key int64
	named := map[key]*int{2: new(3), -1: nil}
	verifyMapEntries(t, OrderedMapEntries(named), []key{-1, 2}, named)
	type boundary struct {
		code          string
		first, second int64
	}
	values := map[string]boundary{"c": {"three", 3, 4}, "a": {"one", 1, 2}, "b": {"two", 2, 3}}
	verifyMapEntries(t, OrderedMapEntries(values), []string{"a", "b", "c"}, values)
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

func TestFixedKeyMapEntries(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64} {
		values := make(map[string]int, size)
		for i := range size {
			values[fmt.Sprintf("%04d/~", i)] = i
		}
		for _, expected := range []string{"0000/~", "0001/~", "0002/~", "missing"} {
			verifyMapEntries(t, FixedKeyMapEntries(values, expected), slices.Sorted(maps.Keys(values)), values)
		}
	}
	verifyMapEntries(t, FixedKeyMapEntries(map[int]string{-1: "negative"}, -1), []int{-1}, map[int]string{-1: "negative"})
	type key int64
	values := map[key]*int{-1: nil, 2: new(3)}
	verifyMapEntries(t, FixedKeyMapEntries(values, 2), []key{-1, 2}, values)
	large := map[string][128]byte{"only": {0: 7, 127: 9}}
	verifyMapEntries(t, FixedKeyMapEntries(large, "only"), []string{"only"}, large)
	verifyMapEntries(t, FixedKeyMapEntries(large, "missing"), []string{"only"}, large)
	large["other"] = [128]byte{0: 11, 127: 13}
	for _, expected := range []string{"only", "other", "missing"} {
		verifyMapEntries(t, FixedKeyMapEntries(large, expected), []string{"only", "other"}, large)
	}
}

func FuzzOrderedMapEntries(f *testing.F) {
	for _, seed := range []string{"", "a", "ab", "ba", "a/~b", "\xff\x00", "0123456789"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		values := make(map[string]int)
		for i := range len(text) {
			values[text[i:i+1]] = i
		}
		verifyMapEntries(t, OrderedMapEntries(values), slices.Sorted(maps.Keys(values)), values)
		verifyMapEntries(t, FixedKeyMapEntries(values, text[:min(len(text), 1)]), slices.Sorted(maps.Keys(values)), values)
	})
}
