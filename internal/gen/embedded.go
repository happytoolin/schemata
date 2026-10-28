package gen

import (
	"fmt"
	"go/ast"
	"slices"
)

// embeddedModel returns the model behind a qualified embedded struct or
// struct pointer type.
func (g *generator) embeddedModel(t ast.Expr) (string, model, bool) {
	if p, ok := t.(*ast.StarExpr); ok {
		t = p.X
	}
	name := kind(t)
	m, ok := g.models[name]
	return name, m, ok
}

// checkJSONNames rejects a JSON name that two fields share through inline
// embedded structs. JSON would decode only one of them, so a path would name
// the wrong value.
func (g *generator) checkJSONNames(m model, names map[string]bool, stack []string) error {
	for _, f := range m.fields {
		if !f.inline {
			if names[f.jsonName] {
				return fmt.Errorf("embedded fields share the JSON name %q", f.jsonName)
			}
			names[f.jsonName] = true
			continue
		}
		typ, err := g.qualify(f.typ, m)
		if err != nil {
			return err
		}
		name, embedded, ok := g.embeddedModel(typ)
		if !ok {
			return fmt.Errorf("embedded field %s without a JSON name must be an ordinary struct or a pointer to one", f.name)
		}
		if embedded.err != nil {
			return embedded.err
		}
		if slices.Contains(stack, name) {
			return fmt.Errorf("recursive type %s is not supported", name)
		}
		if err := g.checkJSONNames(embedded, names, append(stack, name)); err != nil {
			return err
		}
	}
	return nil
}

// member is a field that a struct declares or promotes from embedded structs.
type member struct {
	field
	owner model
	// selector reaches the field from the struct value, such as ".Base.ID".
	// pointers lists the selectors of embedded pointers on the way.
	selector string
	pointers []string
}

// member finds a field with the Go selector rules. The shallowest depth wins,
// and two fields at that depth are ambiguous, also when one struct type is
// embedded twice. fields chooses the candidates of each struct.
func (g *generator) member(m model, name string, fields func(model) []field) (member, bool, error) {
	level := []member{{owner: m}}
	visited := map[string]bool{}
	for len(level) > 0 {
		var found, next []member
		var keys []string
		for _, at := range level {
			found = append(found, at.declared(name, fields)...)
			embedded, embeddedKeys, err := g.embeddedMembers(at, visited)
			if err != nil {
				return member{}, false, err
			}
			next = append(next, embedded...)
			keys = append(keys, embeddedKeys...)
		}
		switch len(found) {
		case 0:
			for _, key := range keys {
				visited[key] = true
			}
			level = next
		case 1:
			// go-playground cannot read every unexported field.
			if !found[0].embedded && !ast.IsExported(name) {
				return member{}, false, fmt.Errorf("a rule cannot refer to unexported field %s", name)
			}
			return found[0], true, nil
		default:
			return member{}, false, fmt.Errorf("field %s is ambiguous between embedded structs", name)
		}
	}
	return member{}, false, nil
}

// declared returns the fields named name that the struct at m declares.
// fields chooses the candidates.
func (m member) declared(name string, fields func(model) []field) []member {
	var found []member
	for _, f := range fields(m.owner) {
		if f.name == name {
			found = append(found, member{field: f, owner: m.owner, selector: m.selector + "." + name, pointers: m.pointers})
		}
	}
	return found
}

// embeddedMembers returns the embedded structs of the struct at m, which are
// the next depth of the search, and their models keys. It skips a struct in
// visited, because a type at a shallower depth already hides its fields.
func (g *generator) embeddedMembers(m member, visited map[string]bool) (next []member, keys []string, err error) {
	for _, f := range m.owner.contextFields {
		if !f.embedded {
			continue
		}
		typ, err := g.qualify(f.typ, m.owner)
		if err != nil {
			return nil, nil, err
		}
		key, embedded, ok := g.embeddedModel(typ)
		if !ok || visited[key] {
			continue
		}
		if embedded.err != nil {
			return nil, nil, embedded.err
		}
		selector := m.selector + "." + f.name
		pointers := m.pointers
		if _, ok := typ.(*ast.StarExpr); ok {
			pointers = append(slices.Clip(pointers), selector)
		}
		next = append(next, member{owner: embedded, selector: selector, pointers: pointers})
		keys = append(keys, key)
	}
	return next, keys, nil
}
