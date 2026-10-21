package velo

import (
	"bytes"
	"encoding/json/jsontext"
	"strconv"
)

type jsonResult struct {
	prefix  string            // Instance path of a replayed value with reference siblings.
	decoder *jsontext.Decoder // Non-nil only during streaming validation.
	issues  []Issue
	start   int
	limit   int
	check   bool
	failed  bool
}

func (r *jsonResult) full() bool {
	return r.check && r.failed || r.limit > 0 && len(r.issues)-r.start >= r.limit
}

func (r *jsonResult) add(path, rule string) {
	if r.full() {
		return
	}
	r.failed = true
	if !r.check {
		if r.decoder != nil {
			path = r.prefix + string(r.decoder.StackPointer()) + path
		}
		r.issues = append(r.issues, Issue{Path: path, Rule: rule})
	}
}

func kindType(kind jsontext.Kind) uint8 {
	switch kind {
	case '{':
		return objectType
	case '[':
		return arrayType
	case '"':
		return stringType
	case '0':
		return numberType
	case 't', 'f':
		return booleanType
	case 'n':
		return nullType
	}
	return 0
}

func (n *schemaNode) walk(d *jsontext.Decoder, r *jsonResult) error {
	if n == nil || r.full() {
		return d.SkipValue()
	}
	if n.ref != nil {
		if n.types == 0 && !n.reject && n.enum == nil && len(n.bounds) == 0 && len(n.properties) == 0 && len(n.required) == 0 && !n.closed && n.items == nil {
			return n.ref.walk(d, r)
		}
		// Each applicator has its own object closure and required state. Replay
		// this value when $ref has assertion siblings; merging rules would change
		// additionalProperties semantics and the documented diagnostic order.
		raw, err := d.ReadValue()
		if err != nil {
			return err
		}
		decoder, prefix := r.decoder, r.prefix
		r.prefix += string(d.StackPointer())
		defer func() { r.decoder, r.prefix = decoder, prefix }()
		child := jsontext.NewDecoder(bytes.NewReader(raw))
		r.decoder = child
		if err := n.ref.walk(child, r); err != nil {
			return err
		}
		child = jsontext.NewDecoder(bytes.NewReader(raw))
		r.decoder = child
		return n.walkLocal(child, r)
	}
	return n.walkLocal(d, r)
}

func (n *schemaNode) walkLocal(d *jsontext.Decoder, r *jsonResult) error {
	if r.full() {
		return d.SkipValue()
	}
	kind := d.PeekKind()
	bit := kindType(kind)
	if n.reject {
		if err := d.SkipValue(); err != nil {
			return err
		}
		r.add("", "false")
		return nil
	}
	if n.types != 0 && n.types&bit == 0 && !(bit == numberType && n.types&integerType != 0) {
		if err := d.SkipValue(); err != nil {
			return err
		}
		r.add("", "type")
		return nil
	}
	t, err := d.ReadToken()
	if err != nil {
		return err
	}
	var text string
	var num decimal
	if kind == '0' || kind == '"' || len(n.enum) > 0 {
		text = t.String()
	}
	if kind == '0' {
		num = parseDecimal(text)
		if n.types&integerType != 0 && n.types&numberType == 0 && !num.integer() {
			r.add("", "type")
			return nil
		}
	}
	if n.enum != nil {
		// ponytail: linear enum scan; add an index only if large enums dominate
		// complete-request measurements.
		found := false
		for _, option := range n.enum {
			if option.kind == kind && (kind == '0' && num.compare(option.num) == 0 || kind != '0' && text == option.text) {
				found = true
				break
			}
		}
		if !found {
			r.add("", "enum")
		}
	}
	switch kind {
	case '{':
		// Required state belongs to this call. No state is stored in Schema.
		var small [64]bool
		seen := small[:min(len(n.required), len(small))]
		if len(n.required) > len(small) {
			seen = make([]bool, len(n.required))
		}
		count := 0
		for d.PeekKind() != '}' {
			key, err := d.ReadToken()
			if err != nil {
				return err
			}
			name := key.String()
			p, exists := n.properties[name]
			if exists && p.required >= 0 {
				seen[p.required] = true
			}
			if p.node == nil && n.closed {
				r.add("", "additionalProperties")
			}
			if err := p.node.walk(d, r); err != nil {
				return err
			}
			count++
		}
		if _, err := d.ReadToken(); err != nil {
			return err
		}
		for i, name := range n.required {
			if !seen[i] {
				if !r.full() {
					path := ""
					if !r.check {
						path = pointerChild("", name)
					}
					r.add(path, "required")
				}
			}
		}
		n.checkBounds(r, "", bit, parseDecimal(strconv.Itoa(count)))
	case '[':
		count := 0
		for d.PeekKind() != ']' {
			if err := n.items.walk(d, r); err != nil {
				return err
			}
			count++
		}
		if _, err := d.ReadToken(); err != nil {
			return err
		}
		n.checkBounds(r, "", bit, parseDecimal(strconv.Itoa(count)))
	case '"':
		if len(n.bounds) > 0 {
			n.checkBounds(r, "", bit, parseDecimal(strconv.Itoa(RuneLength(text))))
		}
	case '0':
		n.checkBounds(r, "", bit, num)
	}
	return nil
}

func (n *schemaNode) checkBounds(r *jsonResult, path string, kind uint8, value decimal) {
	for _, b := range n.bounds {
		if b.kind != kind || r.full() {
			continue
		}
		c := value.compare(b.value)
		if b.lower && c < 0 || !b.lower && c > 0 || b.exclusive && c == 0 {
			r.add(path, b.rule)
		}
	}
}
