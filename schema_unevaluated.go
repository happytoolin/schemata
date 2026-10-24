package velo

import (
	"encoding/json/jsontext"
	"strconv"
)

// evaluation records the members or items of one value that a schema and its
// in-place schemas evaluate.
type evaluation struct {
	all     bool
	names   map[string]bool // Object members.
	items   int             // Array items before this index.
	indexes map[int]bool    // Array items that satisfy a contains schema.
	limited bool            // A pattern reached the step limit.
}

// evaluate adds to e the members or items of raw that n evaluates. Self
// excludes the unevaluated keywords of n itself.
//
// A schema that applies only under a condition, such as an anyOf entry or the
// if schema, counts only when raw satisfies it. A schema that always applies,
// such as a $ref or allOf entry, counts even when raw fails it, because n then
// fails too. This changes the issues of a failed value, never its acceptance.
func (n *schemaNode) evaluate(raw []byte, kind jsontext.Kind, e *evaluation, self bool) error {
	if n == nil || n.reject || e.all {
		return nil
	}
	switch kind {
	case '{':
		if n.anyExtra || n.unevalObj != nil && !self {
			e.all = true
			return nil
		}
		if len(n.properties) > 0 || len(n.patterns) > 0 {
			err := eachChild(raw, func(name string, _ int, _ []byte) error {
				if p := n.properties[name]; p.node != nil {
					e.names[name] = true
				}
				for _, pattern := range n.patterns {
					matched, limited := pattern.re.match(name)
					e.limited = e.limited || limited
					if matched {
						e.names[name] = true
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
	case '[':
		if n.items != nil || n.unevalArr != nil && !self {
			e.all = true
			return nil
		}
		e.items = max(e.items, len(n.prefix))
		if n.contains != nil && !n.oldContains {
			err := eachChild(raw, func(_ string, i int, item []byte) error {
				passed, limited, err := probe(n.contains, item)
				e.limited = e.limited || limited
				if passed {
					e.indexes[i] = true
				}
				return err
			})
			if err != nil {
				return err
			}
		}
	}
	if err := n.ref.evaluate(raw, kind, e, false); err != nil {
		return err
	}
	for _, sub := range n.allOf {
		if err := sub.evaluate(raw, kind, e, false); err != nil {
			return err
		}
	}
	for _, branches := range [][]*schemaNode{n.anyOf, n.oneOf} {
		for _, sub := range branches {
			passed, limited, err := probe(sub, raw)
			e.limited = e.limited || limited
			if err == nil && passed {
				err = sub.evaluate(raw, kind, e, false)
			}
			if err != nil {
				return err
			}
		}
	}
	if n.ifNode != nil {
		passed, limited, err := probe(n.ifNode, raw)
		e.limited = e.limited || limited
		if err == nil && passed {
			err = n.ifNode.evaluate(raw, kind, e, false)
			if err == nil {
				err = n.thenNode.evaluate(raw, kind, e, false)
			}
		} else if err == nil {
			err = n.elseNode.evaluate(raw, kind, e, false)
		}
		if err != nil {
			return err
		}
	}
	for _, dep := range n.dependents {
		present, err := false, error(nil)
		if kind == '{' {
			present, err = hasMember(raw, dep.name)
		}
		if err == nil && present {
			err = dep.node.evaluate(raw, kind, e, false)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// walkUnevaluated applies unevaluatedProperties or unevaluatedItems of n to the
// members or items of raw that no other keyword evaluates. Raw is the value at
// r.prefix, and r.decoder is nil.
func (n *schemaNode) walkUnevaluated(raw []byte, r *jsonResult) error {
	kind := jsontext.Value(raw).Kind()
	rest, rule := n.unevalObj, "unevaluatedProperties"
	if kind == '[' {
		rest, rule = n.unevalArr, "unevaluatedItems"
	}
	if rest == nil || kind != '{' && kind != '[' {
		return nil
	}
	e := evaluation{names: map[string]bool{}, indexes: map[int]bool{}}
	if err := n.evaluate(raw, kind, &e, true); err != nil || e.all {
		return err
	}
	// A member or item that a limited match leaves out counts as unevaluated,
	// and the value fails.
	if e.limited {
		r.add("", "patternLimit")
	}
	prefix := r.prefix
	defer func() { r.prefix = prefix }()
	return eachChild(raw, func(name string, i int, value []byte) error {
		if kind == '{' && e.names[name] || kind == '[' && (i < e.items || e.indexes[i]) || r.full() {
			return nil
		}
		if !r.check {
			if kind == '{' {
				r.prefix = pointerChild(prefix, name)
			} else {
				r.prefix = pointerChild(prefix, strconv.Itoa(i))
			}
		}
		if rest.reject {
			r.add("", rule)
			return nil
		}
		return r.apply(rest, value)
	})
}

// eachChild calls f for each member or item of the object or array in raw.
// Name is empty for an item, and index counts from zero.
func eachChild(raw []byte, f func(name string, index int, value []byte) error) error {
	child := replay(raw)
	defer child.release()
	d := child.decoder
	t, err := d.ReadToken()
	if err != nil {
		return err
	}
	for i := 0; d.PeekKind() != '}' && d.PeekKind() != ']'; i++ {
		var name string
		if t.Kind() == '{' {
			key, err := d.ReadToken()
			if err != nil {
				return err
			}
			name = key.String()
		}
		value, err := d.ReadValue()
		if err != nil {
			return err
		}
		if err := f(name, i, value); err != nil {
			return err
		}
	}
	return nil
}
