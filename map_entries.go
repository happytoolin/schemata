package velo

import (
	"iter"
	"maps"
	"slices"
)

// OrderedMapEntries visits entries in ascending key order.
// The map must remain unchanged during iteration.
func OrderedMapEntries[K interface{ ~string | ~int | ~int64 }, V any](m map[K]V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		switch len(m) {
		case 0:
			return
		case 1:
			for key, value := range m {
				if !yield(key, value) {
					return
				}
			}
		case 2:
			var entries [2]struct {
				key   K
				value V
			}
			i := 0
			for key, value := range m {
				entries[i].key, entries[i].value = key, value
				i++
			}
			if entries[1].key < entries[0].key {
				entries[0], entries[1] = entries[1], entries[0]
			}
			for _, entry := range entries {
				if !yield(entry.key, entry.value) {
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
				if !yield(key, m[key]) {
					return
				}
			}
		}
	}
}

// BoolMapEntries visits false before true and stops when the consumer stops.
// The map must remain unchanged during iteration.
func BoolMapEntries[V any](m map[bool]V) iter.Seq2[bool, V] {
	return func(yield func(bool, V) bool) {
		for _, key := range [2]bool{false, true} {
			if value, ok := m[key]; ok && !yield(key, value) {
				return
			}
		}
	}
}
