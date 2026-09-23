package velo

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"strconv"
)

// Test-only tree reference. It uses the same parser, compiled rules, exact
// decimal checks, issue order, and result modes. It materializes every value
// before checking rules. This isolates the cost of the streaming executor;
// it is not a claim about the performance of third-party schema libraries.
type referenceValue struct {
	kind     jsontext.Kind
	text     string
	members  []referenceMember
	elements []referenceValue
}

type referenceMember struct {
	name  string
	value referenceValue
}

func (r *jsonResult) child(path, name string) string {
	if r.check || r.full() {
		return ""
	}
	return pointerChild(path, name)
}

func readReference(d *jsontext.Decoder) (referenceValue, error) {
	t, err := d.ReadToken()
	if err != nil {
		return referenceValue{}, err
	}
	v := referenceValue{kind: t.Kind()}
	switch v.kind {
	case '{':
		for d.PeekKind() != '}' {
			key, err := d.ReadToken()
			if err != nil {
				return v, err
			}
			name := key.String()
			child, err := readReference(d)
			if err != nil {
				return v, err
			}
			v.members = append(v.members, referenceMember{name, child})
		}
		_, err = d.ReadToken()
	case '[':
		for d.PeekKind() != ']' {
			child, err := readReference(d)
			if err != nil {
				return v, err
			}
			v.elements = append(v.elements, child)
		}
		_, err = d.ReadToken()
	default:
		v.text = t.String()
	}
	return v, err
}

func evaluateReference(s *Schema, body []byte, r *jsonResult) {
	d := jsontext.NewDecoder(bytes.NewReader(body))
	v, err := readReference(d)
	if err == nil {
		_, err = d.ReadToken()
		if errors.Is(err, io.EOF) {
			walkReference(s.root, v, r, "")
			return
		}
	}
	path := ""
	if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		path = string(e.JSONPointer)
	}
	r.add(path, "json")
}

func walkReference(n *schemaNode, v referenceValue, r *jsonResult, path string) {
	if n == nil || r.full() {
		return
	}
	if n.reject {
		r.add(path, "false")
		return
	}
	bit := kindType(v.kind)
	var num decimal
	if v.kind == '0' {
		num = parseDecimal(v.text)
	}
	if n.types != 0 && n.types&bit == 0 && !(bit == numberType && n.types&integerType != 0 && num.integer()) {
		r.add(path, "type")
		return
	}
	if n.enum != nil {
		found := false
		for _, option := range n.enum {
			if option.kind == v.kind && (v.kind == '0' && num.compare(option.num) == 0 || v.kind != '0' && v.text == option.text) {
				found = true
				break
			}
		}
		if !found {
			r.add(path, "enum")
		}
	}
	switch v.kind {
	case '{':
		var small [64]bool
		seen := small[:min(len(n.required), len(small))]
		if len(n.required) > len(small) {
			seen = make([]bool, len(n.required))
		}
		for _, member := range v.members {
			p, exists := n.properties[member.name]
			if exists && p.required >= 0 {
				seen[p.required] = true
			}
			childPath := r.child(path, member.name)
			if p.node == nil && n.closed {
				r.add(childPath, "additionalProperties")
			}
			walkReference(p.node, member.value, r, childPath)
		}
		for i, name := range n.required {
			if !seen[i] {
				r.add(r.child(path, name), "required")
			}
		}
		n.checkBounds(r, path, bit, parseDecimal(strconv.Itoa(len(v.members))))
	case '[':
		for i, element := range v.elements {
			childPath := ""
			if !r.check && !r.full() {
				childPath = r.child(path, strconv.Itoa(i))
			}
			walkReference(n.items, element, r, childPath)
		}
		n.checkBounds(r, path, bit, parseDecimal(strconv.Itoa(len(v.elements))))
	case '"':
		if len(n.bounds) > 0 {
			n.checkBounds(r, path, bit, parseDecimal(strconv.Itoa(RuneLength(v.text))))
		}
	case '0':
		n.checkBounds(r, path, bit, num)
	}
}
