package velo

import (
	"iter"
	"maps"
	"slices"
)

// OrderedMapEntries visits entries in ascending key order.
// The map must remain unchanged during iteration.
//
//nolint:gocognit,gocyclo // Each range loop inlines this closure and its yield calls; helpers would make each yield an indirect call.
func OrderedMapEntries[K interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}, V any](m map[K]V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		type entry struct {
			key   K
			value V
		}
		switch len(m) {
		case 0:
			return
		case 1:
			for key, value := range m {
				yield(key, value)
				return
			}
		case 2:
			var entries [2]entry
			i := 0
			for key, value := range m {
				entries[i].key, entries[i].value = key, value
				i++
				if i == len(entries) {
					break
				}
			}
			if entries[1].key < entries[0].key {
				entries[0], entries[1] = entries[1], entries[0]
			}
			for _, entry := range entries {
				if !yield(entry.key, entry.value) {
					return
				}
			}
		case 3:
			var entries [3]entry
			i := 0
			for key, value := range m {
				entries[i].key, entries[i].value = key, value
				i++
				if i == len(entries) {
					break
				}
			}
			if entries[1].key < entries[0].key {
				entries[0], entries[1] = entries[1], entries[0]
			}
			if entries[2].key < entries[1].key {
				entries[1], entries[2] = entries[2], entries[1]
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
func BoolMapEntries[K ~bool, V any](m map[K]V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, key := range [2]K{false, true} {
			if value, ok := m[key]; ok && !yield(key, value) {
				return
			}
		}
	}
}
