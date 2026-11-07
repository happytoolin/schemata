package jsonschema

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// maxDynamicSchemas limits the schema copies that bindDynamic makes.
const maxDynamicSchemas = 1 << 16

// bindDynamic returns root with each $dynamicRef bound to its target.
//
// A $dynamicRef rebinds only when its initial target has a $dynamicAnchor with
// the fragment name. It then targets the $dynamicAnchor of that name in the
// outermost resource of the dynamic scope. Each resource that evaluation enters
// binds the names that no outer resource bound. The bindings depend only on the
// schema path, never on the instance, so bindDynamic copies each schema once
// for each set of bindings that reaches it. Each copy then has plain refs, and
// the walk does not track a scope.
//
// A 2019-09 $recursiveRef works in the same way, with $recursiveAnchor true as
// a $dynamicAnchor with the empty name at the root of its resource. A v1
// $dynamicRef has no initial target and always rebinds. When no resource of
// its dynamic scope has the $dynamicAnchor, the reference cannot resolve, and
// bindDynamic returns an error.
func (c *schemaCompiler) bindDynamic(root *schemaNode) (*schemaNode, error) {
	paths := slices.Sorted(maps.Keys(c.dynamicRefs))
	index := map[string]int{}
	for _, path := range paths {
		if ref := c.dynamicRefs[path]; c.rebinds(ref) {
			index[ref.fragment] = 0
		}
	}
	if len(index) == 0 {
		return root, nil
	}
	b := dynamicBinder{
		names:    slices.Sorted(maps.Keys(index)),
		anchors:  map[string][]dynamicAnchor{},
		resource: c.resourceOf,
		rebind:   map[*schemaNode]int{},
		copies:   map[dynamicKey]*schemaNode{},
		ids:      map[*schemaNode]int{},
		scopeIDs: map[string]int{},
		steps:    map[scopeStep]int{},
		named:    map[*schemaNode]bool{},
	}
	for i, name := range b.names {
		index[name] = i
	}
	for _, path := range paths {
		if ref := c.dynamicRefs[path]; c.rebinds(ref) {
			b.rebind[c.nodes[path]] = index[ref.fragment]
			if ref.named {
				b.named[c.nodes[path]] = true
			}
		}
	}
	for uri, path := range c.dynamic {
		cut := strings.LastIndexByte(uri, '#')
		i, ok := index[uri[cut+1:]]
		if !ok {
			continue
		}
		b.anchors[uri[:cut]] = append(b.anchors[uri[:cut]], dynamicAnchor{i, c.nodes[path]})
	}
	root = b.bind(root, b.intern(make([]*schemaNode, len(b.names))))
	if len(b.made) > maxDynamicSchemas {
		return nil, fmt.Errorf("schema: $dynamicRef bindings need more than %d schema copies", maxDynamicSchemas)
	}
	pathOf := make(map[*schemaNode]string, len(c.nodes))
	for path, n := range c.nodes {
		pathOf[n] = path
	}
	if b.missing != nil {
		return nil, fmt.Errorf("schema %s/$dynamicRef: no $dynamicAnchor %q in the dynamic scope", pathOf[b.missing], b.names[b.rebind[b.missing]])
	}
	copyPaths := make([]string, len(b.origin))
	for i, n := range b.origin {
		copyPaths[i] = pathOf[n]
	}
	return root, checkInPlace(b.made, copyPaths)
}

// rebinds reports whether the initial target of a $dynamicRef has a
// $dynamicAnchor with the fragment name, or whether the initial target of a
// $recursiveRef has $recursiveAnchor true. The anchor of $recursiveAnchor has
// the empty name, which no $dynamicAnchor can have.
func (c *schemaCompiler) rebinds(ref schemaRef) bool {
	if ref.named {
		return true
	}
	_, ok := c.dynamic[ref.resource+"#"+ref.fragment]
	return ok && (ref.recursive || ref.fragment != "" && !strings.HasPrefix(ref.fragment, "/"))
}

type dynamicBinder struct {
	names    []string                   // Names that a $dynamicRef can rebind, sorted.
	anchors  map[string][]dynamicAnchor // The $dynamicAnchor schemas of each resource URI.
	resource map[*schemaNode]string     // Resource URI of each schema.
	rebind   map[*schemaNode]int        // Name index of each $dynamicRef that can rebind.
	copies   map[dynamicKey]*schemaNode
	ids      map[*schemaNode]int // Small numbers for scope keys.
	// scopes holds each distinct scope by its id. A scope holds the bound
	// $dynamicAnchor of each name, or nil.
	scopes   [][]*schemaNode
	scopeIDs map[string]int       // Scope id by key.
	steps    map[scopeStep]int    // Scope id after a resource binds its names.
	made     []*schemaNode        // Copies in creation order.
	origin   []*schemaNode        // The source of each copy.
	named    map[*schemaNode]bool // Each v1 $dynamicRef.
	missing  *schemaNode          // The first v1 $dynamicRef without a target.
}

// dynamicAnchor is the $dynamicAnchor schema of the name with index name.
type dynamicAnchor struct {
	name int
	node *schemaNode
}

// scopeStep is a resource that a schema in scope enters.
type scopeStep struct {
	scope    int
	resource string
}

type dynamicKey struct {
	node  *schemaNode
	scope int
}

// bind returns the copy of n for the bindings in the scope with id s, after
// n's resource binds its names.
func (b *dynamicBinder) bind(n *schemaNode, s int) *schemaNode {
	if n == nil || len(b.made) > maxDynamicSchemas {
		return n
	}
	s = b.enter(s, b.resource[n])
	scope := b.scopes[s]
	key := dynamicKey{n, s}
	if m, ok := b.copies[key]; ok {
		return m
	}
	m := new(schemaNode)
	*m = *n
	b.copies[key] = m
	b.made = append(b.made, m)
	b.origin = append(b.origin, n)
	if i, ok := b.rebind[n]; ok && scope[i] != nil {
		m.ref = scope[i]
	} else if ok && b.named[n] && b.missing == nil {
		b.missing = n
	}
	b.bindChildren(m, n, s)
	return m
}

// enter returns the id of the scope after the resource binds, in the scope
// with id s, the names that the scope does not bind. It makes the scope once
// for each scope and resource.
func (b *dynamicBinder) enter(s int, resource string) int {
	step := scopeStep{s, resource}
	if next, ok := b.steps[step]; ok {
		return next
	}
	next := s
	var scope []*schemaNode
	for _, a := range b.anchors[resource] {
		if b.scopes[s][a.name] == nil {
			if scope == nil {
				scope = slices.Clone(b.scopes[s])
			}
			scope[a.name] = a.node
		}
	}
	if scope != nil {
		next = b.intern(scope)
	}
	b.steps[step] = next
	return next
}

// intern returns the id of scope.
func (b *dynamicBinder) intern(scope []*schemaNode) int {
	key := b.key(scope)
	if id, ok := b.scopeIDs[key]; ok {
		return id
	}
	b.scopeIDs[key] = len(b.scopes)
	b.scopes = append(b.scopes, scope)
	return len(b.scopes) - 1
}

// bindChildren sets each subschema of m, the new copy of n, to its copy for
// the bindings in the scope with id scope.
func (b *dynamicBinder) bindChildren(m, n *schemaNode, scope int) {
	for _, child := range []**schemaNode{&m.ref, &m.not, &m.disallow, &m.names, &m.ifNode, &m.thenNode, &m.elseNode, &m.additional, &m.unevalObj, &m.unevalArr, &m.items, &m.contains, &m.content} {
		*child = b.bind(*child, scope)
	}
	for _, list := range []*[]*schemaNode{&m.allOf, &m.anyOf, &m.oneOf, &m.typeSchemas, &m.prefix} {
		*list = slices.Clone(*list)
		for i, child := range *list {
			(*list)[i] = b.bind(child, scope)
		}
	}
	if n.properties != nil {
		m.properties = make(map[string]schemaProperty, len(n.properties))
		for name, p := range n.properties {
			p.node = b.bind(p.node, scope)
			m.properties[name] = p
		}
	}
	m.patterns = slices.Clone(n.patterns)
	for i := range m.patterns {
		m.patterns[i].node = b.bind(m.patterns[i].node, scope)
	}
	m.dependents = slices.Clone(n.dependents)
	for i := range m.dependents {
		m.dependents[i].node = b.bind(m.dependents[i].node, scope)
	}
}

func (b *dynamicBinder) key(scope []*schemaNode) string {
	var key []byte
	for _, anchor := range scope {
		id, ok := b.ids[anchor]
		if !ok {
			id = len(b.ids)
			b.ids[anchor] = id
		}
		key = strconv.AppendInt(append(key, ','), int64(id), 10)
	}
	return string(key)
}
