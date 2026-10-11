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
	// A cycle through only $ref edges never consumes an instance value. Cycles
	// through properties/items are valid recursive data schemas.
	done := map[*schemaNode]int{}
	for _, path := range paths {
		var chain []*schemaNode
		seen := map[*schemaNode]bool{}
		n := c.nodes[path]
		for n != nil && done[n] == 0 {
			if seen[n] {
				return fmt.Errorf("schema %s/$ref: reference cycle without a child instance", path)
			}
			seen[n] = true
			chain = append(chain, n)
			if len(chain) > 257 {
				return fmt.Errorf("schema %s/$ref: reference chain exceeds 256", path)
			}
			n = n.ref
		}
		depth := done[n]
		for i := len(chain) - 1; i >= 0; i-- {
			depth++
			if depth > 257 {
				return fmt.Errorf("schema %s/$ref: reference chain exceeds 256", path)
			}
			done[chain[i]] = depth
		}
	}
	return nil
}
