package velo

import (
	"maps"
	"slices"
)

// SortedMapKeys returns keys in ascending order without changing the map.
// It reuses buffer storage when capacity permits and can overwrite its contents.
func SortedMapKeys[K interface{ ~string | ~int | ~int64 }, V any](m map[K]V, buffer []K) []K {
	keys := buffer[:0]
	if len(m) > cap(keys) {
		keys = make([]K, 0, len(m))
	}
	for key := range maps.Keys(m) {
		keys = append(keys, key)
	}
	if len(keys) == 2 {
		if keys[1] < keys[0] {
			keys[0], keys[1] = keys[1], keys[0]
		}
	} else if len(keys) > 2 {
		slices.Sort(keys)
	}
	return keys
}

// SortedBoolMapKeys returns false before true without changing the map.
// It reuses buffer storage when capacity permits and can overwrite its contents.
func SortedBoolMapKeys[V any](m map[bool]V, buffer []bool) []bool {
	keys := buffer[:0]
	if len(m) > cap(keys) {
		keys = make([]bool, 0, len(m))
	}
	for _, key := range [2]bool{false, true} {
		if _, ok := m[key]; ok {
			keys = append(keys, key)
		}
	}
	return keys
}
