package velo

// UniqueMapValues reports whether map values are distinct.
func UniqueMapValues[K, V comparable](values map[K]V) bool {
	seen := make(map[V]struct{}, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}

// UniqueMapPointers compares pointed-to values. Nil is distinct from a zero value.
func UniqueMapPointers[K, V comparable](values map[K]*V) bool {
	seen := make(map[V]struct{}, len(values))
	nilSeen := false
	for _, value := range values {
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
