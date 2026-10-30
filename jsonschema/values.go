package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// schemaValues holds the alternatives of const (one value) or enum.
type schemaValues struct {
	rule       string // "const" or "enum"
	scalars    []schemaScalar
	containers []string // Canonical forms of object and array alternatives.
	// index holds the string alternatives of a large enum.
	index map[string]struct{}
}

// valueIndexSize is the number of string alternatives at which an enum uses a
// map.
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
	if kind == '"' && v.index != nil {
		_, ok := v.index[string(text)]
		return ok
	}
	for _, option := range v.scalars {
		if option.kind == kind && (kind == '0' && num.compare(option.num) == 0 || kind != '0' && string(text) == option.text) {
			return true
		}
	}
	return false
}

// buildIndex builds the index of a large enum.
func (v *schemaValues) buildIndex() {
	count := 0
	for _, option := range v.scalars {
		if option.kind == '"' {
			count++
		}
	}
	if count < valueIndexSize {
		return
	}
	v.index = make(map[string]struct{}, count)
	for _, option := range v.scalars {
		if option.kind == '"' {
			v.index[option.text] = struct{}{}
		}
	}
}

func (v *schemaValues) matchContainer(canonical []byte) bool {
	return slices.Contains(v.containers, string(canonical))
}

// appendCanonical appends one JSON value read from d in a form where equal JSON
// values have equal bytes. Numbers compare by mathematical value, strings after
// decoding escapes, and objects without regard to member order.
func appendCanonical(dst []byte, d *jsontext.Decoder) ([]byte, error) {
	t, err := d.ReadToken()
	if err != nil {
		return dst, err
	}
	switch t.Kind() {
	case '{':
		return appendCanonicalObject(dst, d)
	case '[':
		dst = append(dst, '[')
		for i := 0; d.PeekKind() != ']'; i++ {
			if i > 0 {
				dst = append(dst, ',')
			}
			if dst, err = appendCanonical(dst, d); err != nil {
				return dst, err
			}
		}
		if _, err := d.ReadToken(); err != nil {
			return dst, err
		}
		return append(dst, ']'), nil
	case '"':
		dst, err = jsontext.AppendQuote(dst, t.String())
		return dst, err
	case '0':
		return parseDecimal(t.String()).appendCanonical(dst), nil
	case 'n':
		return append(dst, 'z'), nil
	}
	return append(dst, byte(t.Kind())), nil // 't' or 'f'
}

// appendCanonicalObject appends the rest of the object whose '{' d read last,
// with the members sorted by name.
func appendCanonicalObject(dst []byte, d *jsontext.Decoder) ([]byte, error) {
	type member struct{ name, value string }
	var members []member
	for d.PeekKind() != '}' {
		t, err := d.ReadToken()
		if err != nil {
			return dst, err
		}
		name := t.String() // The next read voids t.
		value, err := appendCanonical(nil, d)
		if err != nil {
			return dst, err
		}
		members = append(members, member{name, string(value)})
	}
	if _, err := d.ReadToken(); err != nil {
		return dst, err
	}
	slices.SortFunc(members, func(a, b member) int { return strings.Compare(a.name, b.name) })
	dst = append(dst, '{')
	for i, m := range members {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst, _ = jsontext.AppendQuote(dst, m.name)
		dst = append(dst, ':')
		dst = append(dst, m.value...)
	}
	return append(dst, '}'), nil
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
	for d.PeekKind() != ']' {
		start := len(buf)
		var err error
		if buf, err = appendCanonical(buf, d); err != nil {
			return false, err
		}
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
