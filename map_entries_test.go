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

func TestLeastKey(t *testing.T) {
	m := map[string]int{"c": 1, "a": 2, "b": 3}
	l := LeastKeyOf(m)
	if _, ok := l.Key(); ok {
		t.Fatal("an empty holder has a key")
	}
	for _, key := range []string{"c", "b", "d"} {
		l.Add(key)
	}
	if key, ok := l.Key(); !ok || key != "b" {
		t.Fatalf("got %q, %t; want b", key, ok)
	}
}

func TestFailedKeys(t *testing.T) {
	m := map[int]bool{}
	f := FailedKeysOf(m)
	if f.Sorted() != nil {
		t.Fatal("an empty holder has keys")
	}
	for _, key := range []int{9, -1, 3} {
		f.Add(key)
	}
	if got := f.Sorted(); !slices.Equal(got, []int{-1, 3, 9}) {
		t.Fatalf("got %v; want [-1 3 9]", got)
	}
}
