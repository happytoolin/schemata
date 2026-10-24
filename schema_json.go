package velo

import (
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
	if n.refOnly {
		return n.ref.walk(d, r)
	}
	if kind := d.PeekKind(); n.ref == nil && !(n.containers && (kind == '{' || kind == '[')) {
		return n.walkLocal(d, r, nil)
	}
	raw, err := d.ReadValue()
	if err != nil {
		return err
	}
	return n.walkRaw(raw, d.StackPointer(), r)
}

// walkRaw checks a value that an earlier read returned as raw, at pointer below
// r.prefix. Each applicator has its own object closure and required state, so
// a $ref with siblings reads the value again. Merging rules would change
// additionalProperties semantics and the documented diagnostic order.
func (n *schemaNode) walkRaw(raw []byte, pointer jsontext.Pointer, r *jsonResult) error {
	decoder, prefix := r.decoder, r.prefix
	if !r.check {
		r.prefix += string(pointer)
	}
	defer func() { r.decoder, r.prefix = decoder, prefix }()
	if n.ref != nil {
		child := replay(raw)
		r.decoder = child.decoder
		err := n.ref.walk(child.decoder, r)
		child.release()
		if err != nil {
			return err
		}
	}
	child := replay(raw)
	defer child.release()
	r.decoder = child.decoder
	return n.walkLocal(child.decoder, r, raw)
}

// walkLocal checks the keywords of n other than $ref. Raw holds the value when
// an earlier read returned it, and is nil otherwise.
func (n *schemaNode) walkLocal(d *jsontext.Decoder, r *jsonResult, raw []byte) error {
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
	if kind == '0' || kind == '"' || len(n.values) > 0 {
		text = t.String()
	}
	if kind == '0' {
		num = parseDecimal(text)
		if n.types&integerType != 0 && n.types&numberType == 0 && !num.integer() {
			r.add("", "type")
			return nil
		}
	}
	if len(n.values) > 0 {
		var canonical []byte
		if n.containers && (kind == '{' || kind == '[') {
			if canonical, err = canonicalValue(raw); err != nil {
				return err
			}
		}
		for i := range n.values {
			v := &n.values[i]
			if canonical != nil && !v.matchContainer(canonical) || canonical == nil && !v.matchScalar(kind, text, num) {
				r.add("", v.rule)
			}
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
