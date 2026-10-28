package velo

import "slices"

import "maps"

// Unique reports whether all elements differ, without modifying the slice.
// Small lists use pairwise comparisons; larger lists use a temporary map.
func Unique[T comparable](values []T) bool {
	if len(values) <= 32 {
		for i, x := range values {
			if slices.Contains(values[:i], x) {
				return false
			}
		}
		return true
	}
	seen := make(map[T]struct{}, len(values))
	for _, x := range values {
		if _, ok := seen[x]; ok {
			return false
		}
		seen[x] = struct{}{}
	}
	return true
}

// UniquePointers compares pointed-to values. Nil is distinct from a zero
// value, and duplicate nil pointers fail. go-playground panics on a nil
// element.
func UniquePointers[T comparable](values []*T) bool {
	if len(values) <= 32 {
		for i, x := range values {
			for _, y := range values[:i] {
				if samePointee(x, y) {
					return false
				}
			}
		}
		return true
	}
	seen := make(map[T]struct{}, len(values))
	nilSeen := false
	for _, x := range values {
		if x == nil {
			if nilSeen {
				return false
			}
			nilSeen = true
			continue
		}
		if _, ok := seen[*x]; ok {
			return false
		}
		seen[*x] = struct{}{}
	}
	return true
}

// samePointee reports whether x and y are both nil, or both point to equal
// values.
func samePointee[T comparable](x, y *T) bool {
	if x == nil || y == nil {
		return x == y
	}
	return *x == *y
}

// UniqueBy reports whether the keys of n values are distinct. key returns
// false for a missing key, such as a nil pointer. Missing keys equal each
// other and differ from every present key, as go-playground compares them.
func UniqueBy[K comparable](n int, key func(int) (K, bool)) bool {
	if n <= 32 {
		for i := range n {
			x, xok := key(i)
			for j := range i {
				if y, yok := key(j); xok == yok && x == y {
					return false
				}
			}
		}
		return true
	}
	seen := make(map[K]struct{}, n)
	missing := false
	for i := range n {
		x, ok := key(i)
		if !ok {
			if missing {
				return false
			}
			missing = true
			continue
		}
		if _, ok := seen[x]; ok {
			return false
		}
		seen[x] = struct{}{}
	}
	return true
}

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

// UniqueAny compares dynamic values with ==, as go-playground compares the
// elements of a slice of interface values. A value whose type Go cannot
// compare, such as a slice, fails the rule. go-playground panics on it.
func UniqueAny(values []any) bool {
	for _, value := range values {
		if !hashable(value) {
			return false
		}
	}
	return Unique(values)
}

// UniqueMapAny compares dynamic map values with ==. A value whose type Go
// cannot compare fails the rule.
func UniqueMapAny[K comparable](values map[K]any) bool {
	for value := range maps.Values(values) {
		if !hashable(value) {
			return false
		}
	}
	return UniqueMapValues(values)
}

// hashable reports whether a map can use value as a key. A lookup in a nil
// map checks the key type and panics for a type that Go cannot compare.
func hashable(value any) (ok bool) {
	defer func() { ok = recover() == nil }()
	var probe map[any]struct{}
	_ = probe[value]
	return true
}
