package velo

import (
	"cmp"
	"iter"
	"slices"
)

// OrderedMapEntries visits entries in ascending key order.
// The map must remain unchanged during iteration.
func OrderedMapEntries[K interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}, V any](m map[K]V) iter.Seq2[K, V] {
	// Each range loop inlines this closure, so the closure calls yield
	// directly. The compiler also inlines copyMapEntries and sortMapEntries.
	return func(yield func(K, V) bool) {
		switch len(m) {
		case 0:
			return
		case 1:
			for key, value := range m {
				yield(key, value)
				return
			}
		}
		if len(m) > smallMap {
			var buffer [8]K
			for _, key := range sortedMapKeys(buffer[:0], m) {
				if !yield(key, m[key]) {
					return
				}
			}
			return
		}
		var entries [smallMap]mapEntry[K, V]
		n := copyMapEntries(&entries, m)
		sortMapEntries(&entries, n)
		for _, entry := range entries[:n] {
			if !yield(entry.key, entry.value) {
				return
			}
		}
	}
}

// smallMap is the largest map that OrderedMapEntries copies with its values.
// For a larger map, it sorts the keys and looks up each value.
const smallMap = 3

// mapEntry is one key and value of a map.
type mapEntry[K, V any] struct {
	key   K
	value V
}

// copyMapEntries copies the entries of m to entries, and returns their
// number. The map m has at most smallMap entries. The loop stops at the last
// entry, so it does not ask the map for one more.
func copyMapEntries[K comparable, V any](entries *[smallMap]mapEntry[K, V], m map[K]V) int {
	n := 0
	for key, value := range m {
		entries[n] = mapEntry[K, V]{key, value}
		n++
		if n == len(m) {
			break
		}
	}
	return n
}

// sortMapEntries sorts the first n entries by key.
func sortMapEntries[K cmp.Ordered, V any](entries *[smallMap]mapEntry[K, V], n int) {
	for i := 1; i < n; i++ {
		for j := i; j > 0 && entries[j].key < entries[j-1].key; j-- {
			entries[j], entries[j-1] = entries[j-1], entries[j]
		}
	}
}

// sortedMapKeys appends the keys of m to dst and sorts them.
func sortedMapKeys[K cmp.Ordered, V any](dst []K, m map[K]V) []K {
	if cap(dst) < len(m) {
		dst = make([]K, 0, len(m))
	}
	for key := range m {
		dst = append(dst, key)
	}
	slices.Sort(dst)
	return dst
}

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
