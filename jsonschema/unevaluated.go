package jsonschema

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
}

// evaluate adds to e the members or items of raw that n evaluates. Self
// excludes the unevaluated keywords of n itself. Raw is the value that r reads.
//
// A schema that applies only under a condition, such as an anyOf entry or the
// if schema, counts only when raw satisfies it. A schema that always applies,
// such as a $ref or allOf entry, counts even when raw fails it, because n then
// fails too. This changes the issues of a failed value, never its acceptance.
func (n *schemaNode) evaluate(r *jsonResult, raw []byte, kind jsontext.Kind, e *evaluation, self bool) error {
	if n == nil || n.reject || e.all {
		return nil
	}
	var err error
	switch kind {
	case '{':
		err = n.evaluateMembers(r, raw, e, self)
	case '[':
		err = n.evaluateItems(r, raw, e, self)
	}
	if err != nil || e.all {
		return err
	}
	if err := n.ref.evaluate(r, raw, kind, e, false); err != nil {
		return err
	}
	for _, sub := range n.allOf {
		if err := sub.evaluate(r, raw, kind, e, false); err != nil {
			return err
		}
	}
	if err := n.evaluateBranches(r, raw, kind, e); err != nil {
		return err
	}
	if n.ifNode != nil {
		if err := n.evaluateIf(r, raw, kind, e); err != nil {
			return err
		}
	}
	if len(n.dependents) > 0 && kind == '{' {
		return n.evaluateDependents(r, raw, e)
	}
	return nil
}

// evaluateMembers adds to e the members of the object raw that the properties,
// patternProperties, and additionalProperties of n evaluate. A nested
// unevaluatedProperties evaluates all members. Self excludes the
// unevaluatedProperties of n itself.
func (n *schemaNode) evaluateMembers(r *jsonResult, raw []byte, e *evaluation, self bool) error {
	if n.anyExtra || n.unevalObj != nil && !self {
		e.all = true
		return nil
	}
	if len(n.properties) == 0 && len(n.patterns) == 0 {
		return nil
	}
	return eachChild(raw, func(name string, _ int, _ []byte) error {
		if p := n.properties[name]; p.node != nil {
			e.names[name] = true
		}
		for i := range n.patterns {
			if r.match(&n.patterns[i].re, name) {
				e.names[name] = true
			}
		}
		return nil
	})
}

// evaluateItems adds to e the items of the array raw that the prefixItems,
// items, and contains of n evaluate. A nested unevaluatedItems evaluates all
// items. Self excludes the unevaluatedItems of n itself.
func (n *schemaNode) evaluateItems(r *jsonResult, raw []byte, e *evaluation, self bool) error {
	if n.items != nil || n.unevalArr != nil && !self {
		e.all = true
		return nil
	}
	e.items = max(e.items, len(n.prefix))
	if n.contains == nil || n.oldContains {
		return nil
	}
	return eachChild(raw, func(_ string, i int, item []byte) error {
		passed, err := r.probe(n.contains, item)
		if passed {
			e.indexes[i] = true
		}
		return err
	})
}

// evaluateBranches adds to e what each anyOf, oneOf, and draft 3 type schema
// of n evaluates, when raw satisfies that schema.
func (n *schemaNode) evaluateBranches(r *jsonResult, raw []byte, kind jsontext.Kind, e *evaluation) error {
	for _, branches := range [][]*schemaNode{n.anyOf, n.oneOf, n.typeSchemas} {
		for _, sub := range branches {
			passed, err := r.probe(sub, raw)
			if err == nil && passed {
				err = sub.evaluate(r, raw, kind, e, false)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// evaluateIf adds to e what the if and then schemas of n evaluate when raw
// satisfies the if schema, and what the else schema evaluates otherwise.
func (n *schemaNode) evaluateIf(r *jsonResult, raw []byte, kind jsontext.Kind, e *evaluation) error {
	passed, err := r.probe(n.ifNode, raw)
	if err != nil {
		return err
	}
	if !passed {
		return n.elseNode.evaluate(r, raw, kind, e, false)
	}
	if err := n.ifNode.evaluate(r, raw, kind, e, false); err != nil {
		return err
	}
	return n.thenNode.evaluate(r, raw, kind, e, false)
}

// evaluateDependents adds to e what the dependentSchemas schema of each name
// that the object raw has evaluates.
func (n *schemaNode) evaluateDependents(r *jsonResult, raw []byte, e *evaluation) error {
	for _, dep := range n.dependents {
		present, err := hasMember(raw, dep.name)
		if err == nil && present {
			err = dep.node.evaluate(r, raw, '{', e, false)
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
	if err := n.evaluate(r, raw, kind, &e, true); err != nil || e.all {
		return err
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
	child := borrowDecoder(raw)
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
