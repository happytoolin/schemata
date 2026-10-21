package velo

import "maps"

// UniqueMapValues reports whether map values are distinct.
func UniqueMapValues[K, V comparable](values map[K]V) bool {
	if len(values) <= 1 {
		return true
	}
	if len(values) <= 8 {
		var small [8]V
		n := 0
		for value := range maps.Values(values) {
			small[n] = value
			n++
		}
		return Unique(small[:n])
	}
	seen := make(map[V]struct{}, len(values))
	for value := range maps.Values(values) {
		if _, exists := seen[value]; exists {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}

// UniqueMapPointers compares pointed-to values. Nil is distinct from a zero value.
func UniqueMapPointers[K, V comparable](values map[K]*V) bool {
	if len(values) <= 1 {
		return true
	}
	nilSeen := false
	if len(values) <= 8 {
		var small [8]V
		n := 0
		for value := range maps.Values(values) {
			if value == nil {
				if nilSeen {
					return false
				}
				nilSeen = true
				continue
			}
			small[n] = *value
			n++
		}
		return Unique(small[:n])
	}
	seen := make(map[V]struct{}, len(values))
	for value := range maps.Values(values) {
		if value == nil {
			if nilSeen {
				return false
			}
			nilSeen = true
			continue
		}
		if _, exists := seen[*value]; exists {
			return false
		}
		seen[*value] = struct{}{}
	}
	return true
}
