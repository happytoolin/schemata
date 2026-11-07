package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"
	"strconv"
	"sync"
)

// schemaValues holds the alternatives of const (one value) or enum.
type schemaValues struct {
	rule       string // "const" or "enum"
	scalars    []schemaScalar
	containers []string // Canonical forms of object and array alternatives.
	// A large enum holds its string alternatives in strings, and the
	// canonical forms of its other alternatives in others.
	strings, others map[string]struct{}
}

// valueIndexSize is the number of alternatives at which an enum uses maps.
const valueIndexSize = 16

type schemaScalar struct {
	kind jsontext.Kind
	text string
	num  decimal
}

// read reads one JSON value of a const or enum from d into v.
func (v *schemaValues) read(d *jsontext.Decoder) error {
	switch d.PeekKind() {
	case '{', '[':
		canonical, err := appendCanonical(nil, d)
		if err != nil {
			return err
		}
		v.containers = append(v.containers, string(canonical))
		return nil
	}
	t, err := d.ReadToken()
	if err != nil {
		return err
	}
	s := schemaScalar{kind: t.Kind(), text: t.String()}
	if s.kind == '0' {
		s.num = parseDecimal(s.text)
	}
	v.scalars = append(v.scalars, s)
	return nil
}

// matchScalar reports whether a scalar instance equals an alternative.
func (v *schemaValues) matchScalar(kind jsontext.Kind, text []byte, num decimal) bool {
	if v.strings != nil {
		if kind == '"' {
			_, ok := v.strings[string(text)]
			return ok
		}
		var key [32]byte
		_, ok := v.others[string(appendScalarKey(key[:0], kind, num))]
		return ok
	}
	for _, option := range v.scalars {
		if option.kind == kind && (kind == '0' && num.compare(option.num) == 0 || kind != '0' && string(text) == option.text) {
			return true
		}
	}
	return false
}

// buildIndex builds the maps of a large enum.
func (v *schemaValues) buildIndex() {
	if len(v.scalars)+len(v.containers) < valueIndexSize {
		return
	}
	v.strings = map[string]struct{}{}
	v.others = map[string]struct{}{}
	for _, option := range v.scalars {
		if option.kind == '"' {
			v.strings[option.text] = struct{}{}
		} else {
			v.others[string(appendScalarKey(nil, option.kind, option.num))] = struct{}{}
		}
	}
	for _, c := range v.containers {
		v.others[c] = struct{}{}
	}
}

func (v *schemaValues) matchContainer(canonical []byte) bool {
	if v.others != nil {
		_, ok := v.others[string(canonical)]
		return ok
	}
	return slices.Contains(v.containers, string(canonical))
}

// appendScalarKey appends the canonical form of a number or literal, as
// appendCanonicalScalar writes it.
func appendScalarKey(dst []byte, kind jsontext.Kind, num decimal) []byte {
	switch kind {
	case '0':
		return num.appendCanonical(dst)
	case 'n':
		return append(dst, 'z')
	}
	return append(dst, byte(kind)) // 't' or 'f'
}

// appendCanonical appends one JSON value read from d in a form where equal JSON
// values have equal bytes. Numbers compare by mathematical value, strings after
// decoding escapes, and objects without regard to member order.
func appendCanonical(dst []byte, d *jsontext.Decoder) ([]byte, error) {
	var t canonicalTree
	root, err := t.read(d)
	if err != nil {
		return dst, err
	}
	return t.append(dst, root), nil
}

// canonicalTree holds JSON values as trees, so that the canonical form of a
// value costs time linear in its length. A form built level by level copies
// the bytes of a nested value once for each level above it.
type canonicalTree struct {
	text  []byte // The scalar forms and the quoted member names, in input order.
	nodes []canonicalNode
	kids  []int // The children of each container, in canonical order.
	open  []int // The children of the containers that read has not closed.
}

// canonicalNode is a value in a canonicalTree. A scalar has its form at
// text[from:to], and a container has its children at kids[from:to]. A member
// value has its quoted name at text[name:nameEnd].
type canonicalNode struct {
	kind          jsontext.Kind // '{', '[', or 0 for a scalar.
	from, to      int
	name, nameEnd int
}

// reset empties t and keeps its buffers.
func (t *canonicalTree) reset() {
	t.text, t.nodes, t.kids, t.open = t.text[:0], t.nodes[:0], t.kids[:0], t.open[:0]
}

// read reads one JSON value from d and returns its node.
func (t *canonicalTree) read(d *jsontext.Decoder) (int, error) {
	tok, err := d.ReadToken()
	if err != nil {
		return 0, err
	}
	kind := tok.Kind()
	if kind != '{' && kind != '[' {
		from := len(t.text)
		if t.text, err = appendCanonicalScalar(t.text, tok); err != nil {
			return 0, err
		}
		t.nodes = append(t.nodes, canonicalNode{from: from, to: len(t.text)})
		return len(t.nodes) - 1, nil
	}
	mark := len(t.open)
	for d.PeekKind() != kind+2 { // '}' is '{'+2, and ']' is '['+2.
		name, nameEnd := 0, 0
		if kind == '{' {
			if tok, err = d.ReadToken(); err != nil {
				return 0, err
			}
			name = len(t.text)
			if t.text, err = jsontext.AppendQuote(t.text, tok.String()); err != nil {
				return 0, err
			}
			nameEnd = len(t.text)
		}
		child, err := t.read(d)
		if err != nil {
			return 0, err
		}
		t.nodes[child].name, t.nodes[child].nameEnd = name, nameEnd
		t.open = append(t.open, child)
	}
	if _, err := d.ReadToken(); err != nil {
		return 0, err
	}
	kids := t.open[mark:]
	if kind == '{' {
		slices.SortFunc(kids, func(a, b int) int { return bytes.Compare(t.memberName(a), t.memberName(b)) })
	}
	from := len(t.kids)
	t.kids = append(t.kids, kids...)
	t.open = t.open[:mark]
	t.nodes = append(t.nodes, canonicalNode{kind: kind, from: from, to: len(t.kids)})
	return len(t.nodes) - 1, nil
}

// memberName returns the quoted name of member value i. AppendQuote writes each
// name in one form, so equal objects sort their members in the same order.
func (t *canonicalTree) memberName(i int) []byte {
	return t.text[t.nodes[i].name:t.nodes[i].nameEnd]
}

// append appends the canonical form of node i.
func (t *canonicalTree) append(dst []byte, i int) []byte {
	n := t.nodes[i]
	if n.kind == 0 {
		return append(dst, t.text[n.from:n.to]...)
	}
	dst = append(dst, byte(n.kind))
	for j, kid := range t.kids[n.from:n.to] {
		if j > 0 {
			dst = append(dst, ',')
		}
		if n.kind == '{' {
			dst = append(append(dst, t.memberName(kid)...), ':')
		}
		dst = t.append(dst, kid)
	}
	return append(dst, byte(n.kind+2))
}

// appendCanonicalScalar appends the canonical form of a string, number, or
// literal token.
func appendCanonicalScalar(dst []byte, tok jsontext.Token) ([]byte, error) {
	switch tok.Kind() {
	case '"':
		return jsontext.AppendQuote(dst, tok.String())
	case '0':
		return appendScalarKey(dst, '0', parseDecimal(tok.String())), nil
	}
	return appendScalarKey(dst, tok.Kind(), decimal{}), nil
}

// appendCanonical appends sign, digits, and exponent. Zero has one form.
func (n decimal) appendCanonical(dst []byte) []byte {
	if n.digits == "" {
		return append(dst, '0')
	}
	if n.neg {
		dst = append(dst, '-')
	}
	dst = append(append(dst, n.digits...), 'e')
	if n.large != nil && !n.large.IsInt64() {
		return n.large.Append(dst, 10)
	}
	exp := n.exp
	if n.large != nil {
		exp = n.large.Int64()
	}
	return strconv.AppendInt(dst, exp, 10)
}

// pooledDecoder reads JSON from a byte slice. jsontext reads a bytes.Buffer
// without a copy, and a reused decoder keeps its state buffers. Release it
// after use.
type pooledDecoder struct {
	buffer  bytes.Buffer
	decoder *jsontext.Decoder
}

var decoderPool = sync.Pool{New: func() any {
	r := new(pooledDecoder)
	r.decoder = jsontext.NewDecoder(&r.buffer)
	return r
}}

func borrowDecoder(raw []byte) *pooledDecoder {
	r := decoderPool.Get().(*pooledDecoder)
	r.buffer = *bytes.NewBuffer(raw)
	r.decoder.Reset(&r.buffer)
	return r
}

func (r *pooledDecoder) release() {
	r.buffer = bytes.Buffer{}
	r.decoder.Reset(&r.buffer)
	decoderPool.Put(r)
}

// canonicalValue returns the canonical form of the JSON value in raw.
func canonicalValue(raw []byte) ([]byte, error) {
	r := borrowDecoder(raw)
	defer r.release()
	return appendCanonical(nil, r.decoder)
}

// uniqueItems reports whether the array in raw has no two equal items. Items
// compare in their canonical form, as const and enum values do.
func uniqueItems(raw []byte) (bool, error) {
	r := borrowDecoder(raw)
	defer r.release()
	d := r.decoder
	if _, err := d.ReadToken(); err != nil {
		return false, err
	}
	// One buffer holds the canonical forms of all items.
	type span struct{ start, end int }
	buf := make([]byte, 0, len(raw))
	var items []span
	var tree canonicalTree
	for d.PeekKind() != ']' {
		tree.reset()
		root, err := tree.read(d)
		if err != nil {
			return false, err
		}
		start := len(buf)
		buf = tree.append(buf, root)
		items = append(items, span{start, len(buf)})
	}
	slices.SortFunc(items, func(a, b span) int { return bytes.Compare(buf[a.start:a.end], buf[b.start:b.end]) })
	for i := 1; i < len(items); i++ {
		if bytes.Equal(buf[items[i].start:items[i].end], buf[items[i-1].start:items[i-1].end]) {
			return false, nil
		}
	}
	return true, nil
}
