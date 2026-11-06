package velo

import (
	"cmp"
	"iter"
	"slices"
)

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

// LeastKey keeps the least key of the failing entries of a map while
// Validate visits the entries in map order, so no key is sorted.
type LeastKey[K cmp.Ordered] struct {
	key K
	ok  bool
}

// LeastKeyOf returns an empty LeastKey for the keys of m.
func LeastKeyOf[M ~map[K]V, K cmp.Ordered, V any](M) LeastKey[K] { return LeastKey[K]{} }

// Add keeps key if it is less than the kept key.
func (l *LeastKey[K]) Add(key K) {
	if !l.ok || key < l.key {
		l.key, l.ok = key, true
	}
}

// Key returns the kept key, and false if Add was never called.
func (l LeastKey[K]) Key() (K, bool) { return l.key, l.ok }

// FailedKeys collects the keys of the failing entries of a map while
// ValidateAll visits the entries in map order. Only failing keys are kept and
// sorted.
type FailedKeys[K cmp.Ordered] struct{ keys []K }

// FailedKeysOf returns an empty FailedKeys for the keys of m.
func FailedKeysOf[M ~map[K]V, K cmp.Ordered, V any](M) FailedKeys[K] { return FailedKeys[K]{} }

// Add keeps key.
func (f *FailedKeys[K]) Add(key K) { f.keys = append(f.keys, key) }

// Sorted returns the kept keys in ascending order.
func (f *FailedKeys[K]) Sorted() []K {
	slices.Sort(f.keys)
	return f.keys
}
