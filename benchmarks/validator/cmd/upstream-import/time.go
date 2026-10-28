package main

import (
	"slices"
	"strings"
)

// clockTimeNode reports whether n or a value in it is a time with a gt, gte,
// lt, or lte rule. These rules can compare a time with the current time.
func clockTimeNode(n capturedNode, tag string) bool {
	if tag == "-" {
		return false
	}
	switch n.Kind {
	case "time":
		for part := range strings.SplitSeq(tag, ",") {
			name, _, _ := strings.Cut(part, "=")
			if name == "gt" || name == "gte" || name == "lt" || name == "lte" {
				return true
			}
		}
	case "ptr", "pointer":
		return n.Element != nil && clockTimeNode(*n.Element, tag)
	case "struct":
		for _, field := range n.Fields {
			if clockTimeNode(field.Value, field.Tag) {
				return true
			}
		}
	case "slice", "array", "map":
		return clockTimeElements(n, tag)
	}
	return false
}

// clockTimeElements reports whether the element type or a value of the
// slice, array, or map n is a time with such a rule after dive in tag. The
// rules between keys and endkeys apply to the map keys.
func clockTimeElements(n capturedNode, tag string) bool {
	parts := strings.Split(tag, ",")
	index := slices.Index(parts, "dive")
	if index < 0 || n.Element == nil {
		return false
	}
	parts = parts[index+1:]
	if n.Kind == "map" && len(parts) > 0 && parts[0] == "keys" {
		end := slices.Index(parts, "endkeys")
		if end < 0 {
			return false
		}
		parts = parts[end+1:]
	}
	after := strings.Join(parts, ",")
	if clockTimeNode(*n.Element, after) {
		return true
	}
	for _, element := range n.Elements {
		if clockTimeNode(element, after) {
			return true
		}
	}
	for _, entry := range n.Entries {
		if clockTimeNode(entry.Value, after) {
			return true
		}
	}
	return false
}
