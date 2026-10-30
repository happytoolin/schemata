package velo

import (
	"maps"
	"slices"
)

// Unique reports whether all elements differ, without modifying the slice.
// It compares up to 8 elements directly, because a map costs more for so few.
// Interface elements that hold an uncomparable type can panic. UniqueAny
// handles them first.
func Unique[T comparable](values []T) bool {
	if len(values) <= 8 {
		for i := 1; i < len(values); i++ {
			if slices.Contains(values[:i], values[i]) {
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
	return UniqueBy(len(values), func(i int) (T, bool) {
		if values[i] == nil {
			var zero T
			return zero, false
		}
		return *values[i], true
	})
}

// UniqueBy reports whether the keys of n values are distinct. key returns
// false for a missing key, such as a nil pointer. Missing keys equal each
// other and differ from every present key, as go-playground compares them.
func UniqueBy[K comparable](n int, key func(int) (K, bool)) bool {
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
	return Unique(slices.Collect(maps.Values(values)))
}

// UniqueMapPointers compares pointed-to values. Nil is distinct from a zero value.
func UniqueMapPointers[K, V comparable](values map[K]*V) bool {
	return UniquePointers(slices.Collect(maps.Values(values)))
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
	return UniqueAny(slices.Collect(maps.Values(values)))
}

// hashable reports whether a map can use value as a key. A lookup in a nil
// map checks the key type and panics for a type that Go cannot compare.
func hashable(value any) (ok bool) {
	defer func() { ok = recover() == nil }()
	var probe map[any]struct{}
	_ = probe[value]
	return true
}
