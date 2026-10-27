package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/ecmaregex"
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

// key returns a form of v that is equal for equal JSON values: numbers by
// value, and object members in name order.
func (v referenceValue) key() string {
	var parts []string
	switch v.kind {
	case '{':
		members := slices.Clone(v.members)
		slices.SortFunc(members, func(a, b referenceMember) int { return strings.Compare(a.name, b.name) })
		for _, m := range members {
			parts = append(parts, strconv.Quote(m.name)+":"+m.value.key())
		}
		return "{" + strings.Join(parts, ",") + "}"
	case '[':
		for _, e := range v.elements {
			parts = append(parts, e.key())
		}
		return "[" + strings.Join(parts, ",") + "]"
	case '0':
		return string(parseDecimal(v.text).appendCanonical(nil))
	case '"':
		return strconv.Quote(v.text)
	}
	return string(v.kind)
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
	r.add(jsonErrorPath(body), "json")
}

// patternMatches reports whether p matches s. The reference schemas use only
// patterns that RE2 runs, so no match reaches a limit.
func patternMatches(p *ecmaregex.Pattern, s string) bool {
	matched, _ := p.Match(s)
	return matched
}

func walkReference(n *schemaNode, v referenceValue, r *jsonResult, path string) {
	if n == nil || r.full() {
		return
	}
	if n.ref != nil {
		walkReference(n.ref, v, r, path)
	}
	if r.full() {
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
	if n.types != 0 && n.types&bit == 0 && !(bit == numberType && n.types&integerType != 0 && num.integer() && (!n.wholeInt || wholeInteger(v.text))) {
		r.add(path, "type")
		return
	}
	for i := range n.values {
		if !n.values[i].matchScalar(v.kind, []byte(v.text), num) {
			r.add(path, n.values[i].rule)
		}
	}
	switch v.kind {
	case '{':
		present := map[string]bool{}
		for _, member := range v.members {
			present[member.name] = true
			p := n.properties[member.name]
			childPath := r.child(path, member.name)
			if n.names != nil {
				names := jsonResult{check: true}
				walkReference(n.names, referenceValue{kind: '"', text: member.name}, &names, "")
				if names.failed {
					r.add(childPath, "propertyNames")
				}
			}
			matched := p.node != nil
			for _, pattern := range n.patterns {
				matched = matched || patternMatches(&pattern.re, member.name)
			}
			if !matched && n.closed {
				r.add(childPath, "additionalProperties")
			}
			if !matched {
				walkReference(n.additional, member.value, r, childPath)
			}
			walkReference(p.node, member.value, r, childPath)
			for _, pattern := range n.patterns {
				if patternMatches(&pattern.re, member.name) {
					walkReference(pattern.node, member.value, r, childPath)
				}
			}
		}
		for _, name := range n.required {
			if !present[name] {
				r.add(r.child(path, name), "required")
			}
		}
		for _, dep := range n.dependent {
			for _, target := range dep.targets {
				if present[dep.name] && !present[target] {
					r.add(r.child(path, target), dep.rule)
				}
			}
		}
		n.checkBounds(r, path, bit, parseDecimal(strconv.Itoa(len(v.members))))
	case '[':
		matches := 0
		for i, element := range v.elements {
			childPath := ""
			if !r.check && !r.full() {
				childPath = r.child(path, strconv.Itoa(i))
			}
			item := n.items
			if i < len(n.prefix) {
				item = n.prefix[i]
			} else if n.closedItems {
				item = nil
				r.add(childPath, "additionalItems")
			}
			walkReference(item, element, r, childPath)
			if n.contains != nil {
				probe := jsonResult{check: true}
				walkReference(n.contains, element, &probe, "")
				if !probe.failed {
					matches++
				}
			}
		}
		n.checkBounds(r, path, bit, parseDecimal(strconv.Itoa(len(v.elements))))
		if n.contains != nil {
			n.checkContains(r, path, matches)
		}
		if n.unique {
			seen := map[string]bool{}
			for _, element := range v.elements {
				key := element.key()
				if seen[key] {
					r.add(path, "uniqueItems")
					break
				}
				seen[key] = true
			}
		}
	case '"':
		if len(n.bounds) > 0 {
			n.checkBounds(r, path, bit, parseDecimal(strconv.Itoa(velo.RuneLength(v.text))))
		}
		if n.pattern != nil && !patternMatches(n.pattern, v.text) {
			r.add(path, "pattern")
		}
	case '0':
		n.checkBounds(r, path, bit, num)
	}
}
