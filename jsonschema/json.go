package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/happytoolin/velo"
)

type jsonResult struct {
	prefix  string            // Instance path of the value that decoder reads.
	decoder *jsontext.Decoder // Nil when issue paths are relative to prefix.
	issues  []velo.Issue
	start   int
	limit   int
	check   bool
	failed  bool
	runs    *patternRuns // Nil until a match reaches the step or memory limit.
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
		r.issues = append(r.issues, velo.Issue{Path: r.at(path), Rule: rule})
	}
}

// at returns the instance path of path, which is relative to the value that r
// reads.
func (r *jsonResult) at(path string) string {
	if r.decoder != nil {
		path = string(r.decoder.StackPointer()) + path
	}
	return r.prefix + path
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
	if kind := d.PeekKind(); !n.replay && !(n.containers && (kind == '{' || kind == '[')) && !(n.unique && kind == '[') {
		_, err := n.walkLocal(d, r, nil)
		return err
	}
	raw, err := d.ReadValue()
	if err != nil {
		return err
	}
	return n.walkRaw(raw, d.StackPointer(), r)
}

// walkRaw checks a value that an earlier read returned as raw, at pointer below
// r.prefix. Each schema has its own object closure and required state, so $ref
// siblings and composition keywords read the value again. Merging rules would
// change additionalProperties semantics and the documented diagnostic order.
func (n *schemaNode) walkRaw(raw []byte, pointer jsontext.Pointer, r *jsonResult) error {
	decoder, prefix := r.decoder, r.prefix
	if !r.check {
		r.prefix += string(pointer)
	}
	r.decoder = nil
	defer func() { r.decoder, r.prefix = decoder, prefix }()
	if n.ref != nil {
		if err := r.apply(n.ref, raw); err != nil {
			return err
		}
	}
	child := borrowDecoder(raw)
	r.decoder = child.decoder
	stop, err := n.walkLocal(child.decoder, r, raw)
	r.decoder = nil
	child.release()
	if stop || err != nil {
		return err
	}
	for _, sub := range n.allOf {
		if err := r.apply(sub, raw); err != nil {
			return err
		}
	}
	if n.ifNode != nil && !r.full() {
		passed, err := r.probe(n.ifNode, raw)
		if err != nil {
			return err
		}
		branch := n.elseNode
		if passed {
			branch = n.thenNode
		}
		if branch != nil {
			if err := r.apply(branch, raw); err != nil {
				return err
			}
		}
	}
	if len(n.dependents) > 0 && jsontext.Value(raw).Kind() == '{' {
		for _, dep := range n.dependents {
			if r.full() {
				break
			}
			present, err := hasMember(raw, dep.name)
			if err == nil && present {
				err = r.apply(dep.node, raw)
			}
			if err != nil {
				return err
			}
		}
	}
	if len(n.anyOf) > 0 && !r.full() {
		passed := false
		for _, sub := range n.anyOf {
			if passed, err = r.probe(sub, raw); passed || err != nil {
				break
			}
		}
		if err != nil {
			return err
		}
		if !passed {
			r.add("", "anyOf")
		}
	}
	if n.not != nil && !r.full() {
		passed, err := r.probe(n.not, raw)
		if err != nil {
			return err
		}
		if passed {
			r.add("", "not")
		}
	}
	if n.disallow != nil && !r.full() {
		passed, err := r.probe(n.disallow, raw)
		if err != nil {
			return err
		}
		if passed {
			r.add("", "disallow")
		}
	}
	if len(n.oneOf) > 0 && !r.full() {
		count := 0
		for _, sub := range n.oneOf {
			passed, err := r.probe(sub, raw)
			if err != nil {
				return err
			}
			if passed {
				count++
				if count > 1 {
					break
				}
			}
		}
		if count != 1 {
			r.add("", "oneOf")
		}
	}
	if (n.unevalObj != nil || n.unevalArr != nil) && !r.full() {
		return n.walkUnevaluated(raw, r)
	}
	return nil
}

// typeMatch reports whether raw, a value, has a type name of n or satisfies a
// type schema of n. Only draft 3 has type schemas.
func (n *schemaNode) typeMatch(r *jsonResult, raw []byte) (bool, error) {
	bit := kindType(jsontext.Value(raw).Kind())
	if n.types&bit != 0 || bit == numberType && n.types&integerType != 0 && n.isInteger(string(raw), parseDecimal(string(raw))) {
		return true, nil
	}
	for _, sub := range n.typeSchemas {
		if passed, err := r.probe(sub, raw); passed || err != nil {
			return passed, err
		}
	}
	return false, nil
}

// isInteger reports whether the number text, with the value num, is an integer
// for type integer.
func (n *schemaNode) isInteger(text string, num decimal) bool {
	return num.integer() && (!n.wholeInt || wholeInteger(text))
}

// apply checks raw against n and adds its issues to r. Raw is the value at
// r.prefix, and r.decoder is nil.
func (r *jsonResult) apply(n *schemaNode, raw []byte) error {
	child := borrowDecoder(raw)
	defer child.release()
	r.decoder = child.decoder
	err := n.walk(child.decoder, r)
	r.decoder = nil
	return err
}

// hasMember reports whether the object in raw has a member with name.
func hasMember(raw []byte, name string) (bool, error) {
	r := borrowDecoder(raw)
	defer r.release()
	d := r.decoder
	if _, err := d.ReadToken(); err != nil {
		return false, err
	}
	for d.PeekKind() != '}' {
		key, err := d.ReadToken()
		if err != nil {
			return false, err
		}
		if key.String() == name {
			return true, nil
		}
		if err := d.SkipValue(); err != nil {
			return false, err
		}
	}
	return false, nil
}

// probe reports whether raw satisfies n. It adds no issues. Raw is the value
// that r reads.
func (r *jsonResult) probe(n *schemaNode, raw []byte) (bool, error) {
	child := borrowDecoder(raw)
	defer child.release()
	p := jsonResult{check: true, decoder: child.decoder, runs: r.runs}
	err := n.walk(child.decoder, &p)
	if r.runs == nil {
		r.runs = p.runs
	}
	r.locate()
	return !p.failed, err
}

// walkLocal checks the keywords of n that apply to the value itself and to its
// members or items. Raw holds the value when an earlier read returned it, and is
// nil otherwise. Stop reports a failed boolean schema or type, which stops the
// remaining rules of n.
func (n *schemaNode) walkLocal(d *jsontext.Decoder, r *jsonResult, raw []byte) (stop bool, err error) {
	if r.full() {
		return true, d.SkipValue()
	}
	kind := d.PeekKind()
	bit := kindType(kind)
	if n.reject {
		if err := d.SkipValue(); err != nil {
			return true, err
		}
		r.add("", "false")
		return true, nil
	}
	typeFailed := n.types != 0 && n.types&bit == 0 && !(bit == numberType && n.types&integerType != 0)
	if n.typeSchemas != nil {
		// Raw is set, because the type schemas read the value again.
		matched, err := n.typeMatch(r, raw)
		if err != nil {
			return true, err
		}
		typeFailed = !matched
	}
	if typeFailed {
		if err := d.SkipValue(); err != nil {
			return true, err
		}
		r.add("", "type")
		return true, nil
	}
	var value jsontext.Value
	if kind == '{' || kind == '[' {
		_, err = d.ReadToken()
	} else {
		value, err = d.ReadValue()
	}
	if err != nil {
		return true, err
	}
	// Text holds the contents of a string, or the text of another scalar.
	var unquoted [64]byte // Holds a short string with escapes.
	text := []byte(value)
	if kind == '"' {
		text = unquote(unquoted[:0], value)
	}
	var num decimal
	if kind == '0' {
		number := string(text)
		num = parseDecimal(number)
		if n.typeSchemas == nil && n.types&integerType != 0 && n.types&numberType == 0 && !n.isInteger(number, num) {
			r.add("", "type")
			return true, nil
		}
	}
	if len(n.values) > 0 {
		var canonical []byte
		if n.containers && (kind == '{' || kind == '[') {
			if canonical, err = canonicalValue(raw); err != nil {
				return true, err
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
		err = n.walkObject(d, r, bit)
	case '[':
		err = n.walkArray(d, r, raw, bit)
	case '"':
		n.checkString(r, text, bit)
	case '0':
		n.checkBounds(r, "", bit, num)
	}
	return false, err
}

// walkObject checks the members of the object that d reads next, then the
// required names, the dependencies, and the member count.
func (n *schemaNode) walkObject(d *jsontext.Decoder, r *jsonResult, bit uint8) error {
	// Required state belongs to this call. No state is stored in Schema.
	var small [64]bool
	seen := small[:min(n.watched, len(small))]
	if n.watched > len(small) {
		seen = make([]bool, n.watched)
	}
	count := 0
	for {
		// ReadToken returns the next name or the end of the object.
		key, err := d.ReadToken()
		if err != nil {
			return err
		}
		if key.Kind() == '}' {
			break
		}
		name := key.String()
		p, exists := n.properties[name]
		if exists && p.seen >= 0 {
			seen[p.seen] = true
		}
		if n.names == nil && n.patterns == nil {
			node := p.node
			if node == nil {
				if n.closed {
					r.add("", "additionalProperties")
				}
				node = n.additional
			}
			err = node.walk(d, r)
		} else {
			// The copy keeps name off the heap when no pattern applies.
			err = n.walkMember(d, r, strings.Clone(name), p.node)
		}
		if err != nil {
			return err
		}
		count++
	}
	for i, name := range n.required {
		if !seen[i] && !r.full() {
			path := ""
			if !r.check {
				path = pointerChild("", name)
			}
			r.add(path, "required")
		}
	}
	for _, dep := range n.dependent {
		if !seen[dep.seen] {
			continue
		}
		for i, target := range dep.targets {
			if !seen[dep.targetSeen[i]] && !r.full() {
				path := ""
				if !r.check {
					path = pointerChild("", target)
				}
				r.add(path, dep.rule)
			}
		}
	}
	n.checkCount(r, "", bit, count)
	return nil
}

// walkArray checks the items of the array that d reads next, then the item
// count, contains, and uniqueItems.
func (n *schemaNode) walkArray(d *jsontext.Decoder, r *jsonResult, raw []byte, bit uint8) error {
	count, matches := 0, 0
	for d.PeekKind() != ']' {
		var err error
		item, closed := n.items, false
		if count < len(n.prefix) {
			item = n.prefix[count]
		} else if n.closedItems {
			item, closed = nil, true
		}
		// Without count bounds, one item that satisfies contains is enough.
		if n.contains == nil || matches > 0 && !n.minContain && !n.maxContain {
			err = item.walk(d, r)
		} else {
			var passed bool
			if passed, err = n.walkItem(d, r, item); passed {
				matches++
			}
		}
		if err != nil {
			return err
		}
		if closed {
			r.add("", "additionalItems")
		}
		count++
	}
	if _, err := d.ReadToken(); err != nil {
		return err
	}
	n.checkCount(r, "", bit, count)
	if n.contains != nil && !r.full() {
		n.checkContains(r, "", matches)
	}
	if n.unique && !r.full() {
		unique, err := uniqueItems(raw)
		if err != nil {
			return err
		}
		if !unique {
			r.add("", "uniqueItems")
		}
	}
	return nil
}

// unquote returns the contents of the JSON string v. It appends a string with
// escapes to dst, and returns other strings without a copy.
func unquote(dst []byte, v jsontext.Value) []byte {
	if bytes.IndexByte(v, '\\') < 0 {
		return v[1 : len(v)-1]
	}
	b, _ := jsontext.AppendUnquote(dst, v)
	return b
}

// checkString checks the content, format, length, and pattern of the string
// s. The decoder checked that s is valid UTF-8.
func (n *schemaNode) checkString(r *jsonResult, s []byte, bit uint8) {
	var text string
	if (n.base64 || n.jsonContent) && !n.apart || n.format != nil || n.pattern != nil {
		// These checks keep the string, so only they copy it.
		text = string(s)
	}
	if (n.base64 || n.jsonContent) && !n.apart && !r.full() {
		if _, rule := n.decodeContent(text); rule != "" {
			r.add("", rule)
		}
	}
	if n.format != nil && !r.full() && !n.format(text) {
		r.add("", "format")
	}
	if len(n.bounds) > 0 {
		n.checkCount(r, "", bit, utf8.RuneCount(s))
	}
	if n.pattern != nil && !r.full() && !r.match(n.pattern, text) {
		r.add("", "pattern")
	}
}

// walkItem checks the item that d reads next against item, and reports whether
// the item satisfies contains.
func (n *schemaNode) walkItem(d *jsontext.Decoder, r *jsonResult, item *schemaNode) (bool, error) {
	raw, err := d.ReadValue()
	if err != nil || r.full() {
		return false, err
	}
	if item != nil {
		decoder, prefix := r.decoder, r.prefix
		if !r.check {
			r.prefix += string(d.StackPointer())
		}
		r.decoder = nil
		err = r.apply(item, raw)
		r.decoder, r.prefix = decoder, prefix
		if err != nil {
			return false, err
		}
	}
	return r.probe(n.contains, raw)
}

// walkMember checks the member value that d reads next. Name selects the
// properties entry p and the matching patternProperties entries.
func (n *schemaNode) walkMember(d *jsontext.Decoder, r *jsonResult, name string, p *schemaNode) error {
	if n.names != nil && !r.full() {
		quoted, err := jsontext.AppendQuote(nil, name)
		if err != nil {
			return err
		}
		passed, err := r.probe(n.names, quoted)
		if err != nil {
			return err
		}
		if !passed {
			r.add("", "propertyNames")
		}
	}
	only, count := p, 0
	if p != nil {
		count++
	}
	for i := range n.patterns {
		if r.match(&n.patterns[i].re, name) {
			count++
			if count == 1 {
				only = n.patterns[i].node
			}
		}
	}
	if count == 0 {
		if n.closed {
			r.add("", "additionalProperties")
		}
		only = n.additional
	}
	if count < 2 || r.full() {
		return only.walk(d, r)
	}
	// Each schema has its own state, so the value is read again for each one.
	raw, err := d.ReadValue()
	if err != nil {
		return err
	}
	decoder, prefix := r.decoder, r.prefix
	if !r.check {
		r.prefix += string(d.StackPointer())
	}
	r.decoder = nil
	defer func() { r.decoder, r.prefix = decoder, prefix }()
	if p != nil {
		if err := r.apply(p, raw); err != nil {
			return err
		}
	}
	for i := range n.patterns {
		if r.match(&n.patterns[i].re, name) {
			if err := r.apply(n.patterns[i].node, raw); err != nil {
				return err
			}
		}
	}
	return nil
}

func (n *schemaNode) checkBounds(r *jsonResult, path string, kind uint8, value decimal) {
	for _, b := range n.bounds {
		if b.kind == kind && !r.full() && b.fails(value) {
			r.add(path, b.rule)
		}
	}
}

// fails reports whether value breaks b.
func (b schemaBound) fails(value decimal) bool {
	if b.multiple {
		return !value.multipleOf(b.value)
	}
	c := value.compare(b.value)
	return b.lower && c < 0 || !b.lower && c > 0 || b.exclusive && c == 0
}

// checkCount checks the bounds of kind against count: a number of runes,
// items, members, or items that satisfy contains.
func (n *schemaNode) checkCount(r *jsonResult, path string, kind uint8, count int) {
	for _, b := range n.bounds {
		if b.kind == kind && !r.full() && b.failsCount(count) {
			r.add(path, b.rule)
		}
	}
}

// failsCount reports whether count breaks the count bound b.
func (b schemaBound) failsCount(count int) bool {
	return b.lower && int64(count) < b.count || !b.lower && int64(count) > b.count
}

// checkContains checks matches, the number of items that satisfy contains.
// Without minContains, the minimum is 1.
func (n *schemaNode) checkContains(r *jsonResult, path string, matches int) {
	switch {
	case matches == 0 && !n.minContain:
		r.add(path, "contains")
	case n.oneContains:
		// In v1, minContains and maxContains change the contains result.
		if slices.ContainsFunc(n.bounds, func(b schemaBound) bool { return b.kind == containsKind && b.failsCount(matches) }) {
			r.add(path, "contains")
		}
	default:
		n.checkCount(r, path, containsKind, matches)
	}
}
