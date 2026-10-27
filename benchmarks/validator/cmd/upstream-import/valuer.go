package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// withValuer returns methods with the methods of typ marked as a valuer
// variant, so the local valuer type stays apart from the same upstream type
// without ValidateValuerType. The reason is not empty when the upstream
// tests declare no Value method on typ.
func withValuer(methods map[string]upstreamMethods, typ string) (out map[string]upstreamMethods, reason string) {
	m := methods[typ]
	if !strings.Contains(m.source, ") Value() (driver.Value, error)") {
		return methods, fmt.Sprintf("valuer type %s has no Value method in the upstream tests", typ)
	}
	out = maps.Clone(methods)
	m.variant += "#valuer"
	out[typ] = m
	return out, ""
}

// valuerDirectives declares valuer types for velogen in name order.
func valuerDirectives(valuers map[string]bool) string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(valuers)) {
		fmt.Fprintf(&b, "//velo:valuer %s\n", name)
	}
	return b.String()
}
