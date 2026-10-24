package velo

import (
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

func (c *schemaCompiler) resolve() error {
	paths := slices.Sorted(maps.Keys(c.refs))
	for _, path := range paths {
		ref := c.refs[path]
		fragment, err := url.PathUnescape(strings.TrimPrefix(ref, "#"))
		if err != nil || !strings.HasPrefix(ref, "#") || fragment != "" && !strings.HasPrefix(fragment, "/") || !jsontext.Pointer(fragment).IsValid() {
			return fmt.Errorf("schema %s/$ref: expected a local JSON Pointer fragment", path)
		}
		target := c.nodes[fragment]
		if target == nil {
			return fmt.Errorf("schema %s/$ref: target %q is not a supported schema location", path, ref)
		}
		c.nodes[path].ref = target
	}
	return c.checkInPlace()
}

// inPlace appends the schemas that n applies to its own value.
func (n *schemaNode) inPlace(dst []*schemaNode) []*schemaNode {
	if n.ref != nil {
		dst = append(dst, n.ref)
	}
	dst = append(dst, n.allOf...)
	dst = append(dst, n.anyOf...)
	dst = append(dst, n.oneOf...)
	for _, sub := range []*schemaNode{n.not, n.ifNode, n.thenNode, n.elseNode} {
		if sub != nil {
			dst = append(dst, sub)
		}
	}
	for _, dep := range n.dependents {
		dst = append(dst, dep.node)
	}
	return dst
}

// checkInPlace rejects a cycle of schemas that apply to the same value, such as
// $ref and allOf edges, because it never advances into a child value. Cycles
// through properties or items are valid recursive data schemas. Chains of
// in-place schemas are limited to 256 edges.
func (c *schemaCompiler) checkInPlace() error {
	const visiting = -1
	depth := map[*schemaNode]int{}
	var visit func(n *schemaNode) int
	visit = func(n *schemaNode) int {
		if d, ok := depth[n]; ok {
			return d
		}
		depth[n] = visiting
		longest := 0
		for _, next := range n.inPlace(nil) {
			d := visit(next)
			if d == visiting {
				return visiting
			}
			longest = max(longest, d+1)
		}
		depth[n] = longest
		return longest
	}
	for _, path := range slices.Sorted(maps.Keys(c.nodes)) {
		switch d := visit(c.nodes[path]); {
		case d == visiting:
			return fmt.Errorf("schema %s: cycle of schemas that apply to the same value", path)
		case d > 256:
			return fmt.Errorf("schema %s: chain of schemas that apply to the same value exceeds 256", path)
		}
	}
	return nil
}
