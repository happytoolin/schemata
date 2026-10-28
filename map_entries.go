package velo

import "iter"

// BoolMapEntries visits false before true and stops when the consumer stops.
// The map must remain unchanged during iteration.
func BoolMapEntries[K ~bool, V any](m map[K]V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, key := range [2]K{false, true} {
			if value, ok := m[key]; ok && !yield(key, value) {
				return
			}
		}
	}
}
