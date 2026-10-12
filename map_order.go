package velo

import (
	"iter"
	"maps"
	"slices"
)

// OrderedMapKeys visits keys in ascending order and stops when the consumer stops.
// The map must remain unchanged during iteration.
func OrderedMapKeys[K interface{ ~string | ~int | ~int64 }, V any](m map[K]V) iter.Seq[K] {
	return func(yield func(K) bool) {
		switch len(m) {
		case 0:
			return
		case 1:
			for key := range maps.Keys(m) {
				if !yield(key) {
					return
				}
			}
		case 2:
			var keys [2]K
			i := 0
			for key := range maps.Keys(m) {
				keys[i] = key
				i++
			}
			if keys[1] < keys[0] {
				keys[0], keys[1] = keys[1], keys[0]
			}
			for _, key := range keys {
				if !yield(key) {
					return
				}
			}
		default:
			var buffer [8]K
			keys := buffer[:0]
			if len(m) > len(buffer) {
				keys = make([]K, 0, len(m))
			}
			for key := range maps.Keys(m) {
				keys = append(keys, key)
			}
			slices.Sort(keys)
			for _, key := range keys {
				if !yield(key) {
					return
				}
			}
		}
	}
}

// BoolMapKeys visits false before true and stops when the consumer stops.
// The map must remain unchanged during iteration.
func BoolMapKeys[V any](m map[bool]V) iter.Seq[bool] {
	return func(yield func(bool) bool) {
		for _, key := range [2]bool{false, true} {
			if _, ok := m[key]; ok && !yield(key) {
				return
			}
		}
	}
}
