package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/happytoolin/velo"
)

type jsonResult struct {
	frames  []pathFrame       // Instance path of the value that decoder reads.
	decoder *jsontext.Decoder // Nil when issue paths are relative to frames.
	issues  []velo.Issue
	limit   int
	check   bool
	failed  bool
	// Unfinished is nil until a pattern match or the walk reaches a limit.
	// Then r is full.
	unfinished *unfinishedWalk
	// Work is the rest of the work budget. A probe starts with the rest of
	// its result and returns what it leaves.
	work int
}

func (r *jsonResult) full() bool {
	return r.check && r.failed || r.limit > 0 && len(r.issues) >= r.limit || r.unfinished != nil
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

// pathFrame is one step of the instance path above the value that a result
// reads: the value that a decoder read last, or a member name or item index.
// The text of the path is built only for an issue, so a deep walk does not
// build a path at each level.
type pathFrame struct {
	decoder *jsontext.Decoder
	name    string
	index   int // -1 for a member name.
}

// at returns the instance path of path, which is relative to the value that r
// reads.
func (r *jsonResult) at(path string) string {
	if len(r.frames) == 0 {
		if r.decoder != nil {
			return string(r.decoder.StackPointer()) + path
		}
		return path
	}
	var b []byte
	for _, f := range r.frames {
		switch {
		case f.decoder != nil:
			b = append(b, f.decoder.StackPointer()...)
		case f.index >= 0:
			b = strconv.AppendInt(append(b, '/'), int64(f.index), 10)
		default:
			b = append(append(b, '/'), velo.EscapePointerToken(f.name)...)
		}
	}
	if r.decoder != nil {
		b = append(b, r.decoder.StackPointer()...)
	}
	return string(append(b, path...))
}

// place is the position of a result in the instance, which leave restores.
type place struct {
	decoder *jsontext.Decoder
	frames  int
}

// enter makes issue paths relative to the value that d read last, which r
// then reads from its raw bytes. A nil d keeps the path.
func (r *jsonResult) enter(d *jsontext.Decoder) place {
	saved := place{r.decoder, len(r.frames)}
	if d != nil && !r.check {
		r.frames = append(r.frames, pathFrame{decoder: d})
	}
	r.decoder = nil
	return saved
}

// enterChild makes issue paths relative to a member or item of the value
// that r reads from its raw bytes.
func (r *jsonResult) enterChild(name string, index int) place {
	saved := place{r.decoder, len(r.frames)}
	if !r.check {
		r.frames = append(r.frames, pathFrame{name: name, index: index})
	}
	return saved
}

// leave restores the position that enter returned.
func (r *jsonResult) leave(p place) {
	r.decoder, r.frames = p.decoder, r.frames[:p.frames]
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
	return n.walkRaw(raw, d, r)
}

// walkRaw checks a value that d returned as raw. A nil d means the value that
// r reads. Each schema has its own object closure and required state, so $ref
// siblings and composition keywords read the value again. Merging rules would
// change additionalProperties semantics and the documented diagnostic order.
func (n *schemaNode) walkRaw(raw []byte, d *jsontext.Decoder, r *jsonResult) error {
	defer r.leave(r.enter(d))
	r.spend(len(raw))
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
	if err := n.applySubschemas(raw, r); err != nil {
		return err
	}
	if err := n.probeSubschemas(raw, r); err != nil {
		return err
	}
	if (n.unevalObj != nil || n.unevalArr != nil) && !r.full() {
		return n.walkUnevaluated(raw, r)
	}
	return nil
}

// applySubschemas applies to raw the allOf schemas, the then or else schema
// that the if schema selects, and the dependentSchemas schema of each present
// name. These schemas add their own issues. Raw is the value at the path of r,
// and r.decoder is nil.
func (n *schemaNode) applySubschemas(raw []byte, r *jsonResult) error {
	for _, sub := range n.allOf {
		if err := r.apply(sub, raw); err != nil {
			return err
		}
	}
	if n.ifNode != nil && !r.full() {
		if err := n.applyIf(raw, r); err != nil {
			return err
		}
	}
	if len(n.dependents) > 0 && jsontext.Value(raw).Kind() == '{' {
		return n.applyDependents(raw, r)
	}
	return nil
}

// applyIf applies the then schema of n to raw when raw satisfies the if
// schema, and the else schema otherwise.
func (n *schemaNode) applyIf(raw []byte, r *jsonResult) error {
	passed, err := r.probe(n.ifNode, raw)
	if err != nil {
		return err
	}
	branch := n.elseNode
	if passed {
		branch = n.thenNode
	}
	if branch == nil {
		return nil
	}
	return r.apply(branch, raw)
}

// applyDependents applies to the object raw the dependentSchemas schema of
// each name that it has.
func (n *schemaNode) applyDependents(raw []byte, r *jsonResult) error {
	r.spend(n.watched)
	present, err := n.presentNames(raw)
	if err != nil {
		return err
	}
	for _, dep := range n.dependents {
		if r.full() {
			break
		}
		if present[dep.seen] {
			if err := r.apply(dep.node, raw); err != nil {
				return err
			}
		}
	}
	return nil
}

// probeSubschemas checks raw against anyOf, not, the draft 3 disallow, and
// oneOf. These keywords only probe their schemas, and add their own rule.
func (n *schemaNode) probeSubschemas(raw []byte, r *jsonResult) error {
	if len(n.anyOf) > 0 && !r.full() {
		if err := n.probeAnyOf(raw, r); err != nil {
			return err
		}
	}
	if n.not != nil && !r.full() {
		if err := r.forbid(n.not, raw, "not"); err != nil {
			return err
		}
	}
	if n.disallow != nil && !r.full() {
		if err := r.forbid(n.disallow, raw, "disallow"); err != nil {
			return err
		}
	}
	if len(n.oneOf) > 0 && !r.full() {
		return n.probeOneOf(raw, r)
	}
	return nil
}

// probeAnyOf adds anyOf when raw satisfies no anyOf schema of n.
func (n *schemaNode) probeAnyOf(raw []byte, r *jsonResult) error {
	for _, sub := range n.anyOf {
		if passed, err := r.probe(sub, raw); passed || err != nil {
			return err
		}
	}
	r.add("", "anyOf")
	return nil
}

// forbid adds rule when raw satisfies n, as not and disallow require.
func (r *jsonResult) forbid(n *schemaNode, raw []byte, rule string) error {
	passed, err := r.probe(n, raw)
	if err != nil {
		return err
	}
	if passed {
		r.add("", rule)
	}
	return nil
}

// probeOneOf adds oneOf unless raw satisfies exactly one oneOf schema of n.
func (n *schemaNode) probeOneOf(raw []byte, r *jsonResult) error {
	count := 0
	for _, sub := range n.oneOf {
		passed, err := r.probe(sub, raw)
		if err != nil {
			return err
		}
		if passed {
			count++
		}
		if count > 1 {
			break
		}
	}
	if count != 1 {
		r.add("", "oneOf")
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
// the path of r, and r.decoder is nil.
func (r *jsonResult) apply(n *schemaNode, raw []byte) error {
	r.spend(len(raw))
	child := borrowDecoder(raw)
	defer child.release()
	r.decoder = child.decoder
	err := n.walk(child.decoder, r)
	r.decoder = nil
	return err
}

// presentNames reads raw once and reports, by index in the presence list,
// which watched names it has as members. A value that is not an object has
// none.
func (n *schemaNode) presentNames(raw []byte) ([]bool, error) {
	present := make([]bool, n.watched)
	if jsontext.Value(raw).Kind() != '{' {
		return present, nil
	}
	r := borrowDecoder(raw)
	defer r.release()
	d := r.decoder
	if _, err := d.ReadToken(); err != nil {
		return nil, err
	}
	for d.PeekKind() != '}' {
		key, err := d.ReadToken()
		if err != nil {
			return nil, err
		}
		if p, ok := n.properties[key.String()]; ok && p.seen >= 0 {
			present[p.seen] = true
		}
		if err := d.SkipValue(); err != nil {
			return nil, err
		}
	}
	return present, nil
}

// probe reports whether raw satisfies n. It adds no issues. Raw is the value
// that r reads.
func (r *jsonResult) probe(n *schemaNode, raw []byte) (bool, error) {
	r.spend(len(raw))
	child := borrowDecoder(raw)
	defer child.release()
	p := jsonResult{check: true, decoder: child.decoder, unfinished: r.unfinished, work: r.work}
	err := n.walk(child.decoder, &p)
	r.unfinished, r.work = p.unfinished, p.work
	r.stopAtLimit()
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
		return r.skip(d, "false")
	}
	typeFailed := n.typeFails(bit)
	if n.typeSchemas != nil {
		// Raw is set, because the type schemas read the value again.
		matched, err := n.typeMatch(r, raw)
		if err != nil {
			return true, err
		}
		typeFailed = !matched
	}
	if typeFailed {
		return r.skip(d, "type")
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
		if n.integerOnly() && !n.isInteger(number, num) {
			r.add("", "type")
			return true, nil
		}
	}
	if len(n.values) > 0 {
		if err := n.checkValues(r, kind, text, num, raw); err != nil {
			return true, err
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

// skip skips the value that d reads next and adds rule. It reports a stop, as
// walkLocal does.
func (r *jsonResult) skip(d *jsontext.Decoder, rule string) (bool, error) {
	if err := d.SkipValue(); err != nil {
		return true, err
	}
	r.add("", rule)
	return true, nil
}

// typeFails reports whether a value of the type bit fails the type names of n.
// Here a number passes integer, because walkLocal checks it after reading the
// number.
func (n *schemaNode) typeFails(bit uint8) bool {
	return n.types != 0 && n.types&bit == 0 && !(bit == numberType && n.types&integerType != 0)
}

// integerOnly reports whether the type names of n allow integers and no other
// numbers. Draft 3 type schemas check numbers in typeMatch instead.
func (n *schemaNode) integerOnly() bool {
	return n.typeSchemas == nil && n.types&integerType != 0 && n.types&numberType == 0
}

// checkValues checks const and enum. Kind, text, and num describe the value,
// as in walkLocal. Raw holds an object or array when n has container values.
func (n *schemaNode) checkValues(r *jsonResult, kind jsontext.Kind, text []byte, num decimal, raw []byte) error {
	var canonical []byte
	if n.containers && (kind == '{' || kind == '[') {
		var err error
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
	return nil
}

// walkObject checks the members of the object that d reads next, then the
// required names, the dependencies, and the member count.
func (n *schemaNode) walkObject(d *jsontext.Decoder, r *jsonResult, bit uint8) error {
	// Required state belongs to this call. No state is stored in Schema. The
	// presence list and the dependentRequired entries are work for each
	// object, so a large list cannot make the call cost objects × list.
	if n.watched > 0 {
		r.spend(n.watched + len(n.dependent))
	}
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
		switch {
		case n.names != nil || n.patterns != nil:
			// The copy keeps name off the heap when no pattern applies.
			err = n.walkMember(d, r, strings.Clone(name), p.node)
		case p.node != nil:
			err = p.node.walk(d, r)
		default:
			if n.closed {
				r.add("", "additionalProperties")
			}
			err = n.additional.walk(d, r)
		}
		if err != nil {
			return err
		}
		count++
	}
	n.checkRequired(r, seen)
	n.checkCount(r, "", bit, count)
	return nil
}

// checkRequired adds an issue for each required name and each dependentRequired
// target that the object lacks. Seen holds the presence of each watched name.
func (n *schemaNode) checkRequired(r *jsonResult, seen []bool) {
	for i, name := range n.required {
		if !seen[i] && !r.full() {
			r.addMember(name, "required")
		}
	}
	for _, dep := range n.dependent {
		if !seen[dep.seen] {
			continue
		}
		for i, target := range dep.targets {
			if !seen[dep.targetSeen[i]] && !r.full() {
				r.addMember(target, dep.rule)
			}
		}
	}
}

// addMember adds rule at the member name of the value that r reads. A check
// adds no issues, so it skips the path.
func (r *jsonResult) addMember(name, rule string) {
	path := ""
	if !r.check {
		path = pointerChild("", name)
	}
	r.add(path, rule)
}

// walkArray checks the items of the array that d reads next, then the item
// count, contains, and uniqueItems.
func (n *schemaNode) walkArray(d *jsontext.Decoder, r *jsonResult, raw []byte, bit uint8) error {
	count, matches := 0, 0
	for d.PeekKind() != ']' {
		var err error
		item, closed := n.itemSchema(count)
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
		return r.checkUnique(raw)
	}
	return nil
}

// itemSchema returns the schema of the array item at index. Closed reports an
// item that additionalItems false forbids. Its schema is then nil, so the walk
// only skips the item.
func (n *schemaNode) itemSchema(index int) (item *schemaNode, closed bool) {
	switch {
	case index < len(n.prefix):
		return n.prefix[index], false
	case n.closedItems:
		return nil, true
	}
	return n.items, false
}

// checkUnique adds uniqueItems when the array raw has two equal items.
func (r *jsonResult) checkUnique(raw []byte) error {
	unique, err := uniqueItems(raw)
	if err != nil {
		return err
	}
	if !unique {
		r.add("", "uniqueItems")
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
		saved := r.enter(d)
		err = r.apply(item, raw)
		r.leave(saved)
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
		if err := r.checkName(n.names, name); err != nil {
			return err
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
	return n.walkMatches(d, r, name, p)
}

// checkName adds propertyNames when the member name fails names, the
// propertyNames schema.
func (r *jsonResult) checkName(names *schemaNode, name string) error {
	quoted, err := jsontext.AppendQuote(nil, name)
	if err != nil {
		return err
	}
	passed, err := r.probe(names, quoted)
	if err != nil {
		return err
	}
	if !passed {
		r.add("", "propertyNames")
	}
	return nil
}

// walkMatches checks the member value that d reads next against p and each
// patternProperties schema whose pattern matches name. Each schema has its own
// state, so the value is read again for each one.
func (n *schemaNode) walkMatches(d *jsontext.Decoder, r *jsonResult, name string, p *schemaNode) error {
	raw, err := d.ReadValue()
	if err != nil {
		return err
	}
	defer r.leave(r.enter(d))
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
