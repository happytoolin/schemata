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
			for _, f := range fields(at.owner) {
				if f.name == name {
					found = append(found, member{field: f, owner: at.owner, selector: at.selector + "." + name, pointers: at.pointers})
				}
			}
			for _, f := range at.owner.contextFields {
				if !f.embedded {
					continue
				}
				typ, err := g.qualify(f.typ, at.owner)
				if err != nil {
					return member{}, false, err
				}
				// A type at a shallower depth already hides these fields.
				key, embedded, ok := g.embeddedModel(typ)
				if !ok || visited[key] {
					continue
				}
				if embedded.err != nil {
					return member{}, false, embedded.err
				}
				selector := at.selector + "." + f.name
				pointers := at.pointers
				if _, ok := typ.(*ast.StarExpr); ok {
					pointers = append(slices.Clip(pointers), selector)
				}
				next = append(next, member{owner: embedded, selector: selector, pointers: pointers})
				keys = append(keys, key)
			}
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
