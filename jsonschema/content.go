package jsonschema

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/happytoolin/velo"
)

// ContentIssue is one failure of a string-encoded document: the content of a
// string that contentEncoding and contentMediaType describe.
type ContentIssue struct {
	// Path is a JSON Pointer to the string in the body.
	Path string `json:"path"`
	// ContentPath is a JSON Pointer into the decoded content. It is empty for
	// a failure of the whole string.
	ContentPath string `json:"contentPath"`
	// Rule is the failure. Rule contentEncoding means that the string does
	// not decode, and rule contentMediaType means that the content is not
	// JSON. Other rules come from contentSchema. Rule patternLimit means that
	// a pattern match reached its step limit, so Velo cannot tell which
	// content keywords apply. Rule evaluationLimit means that the check used
	// its work budget, and then the check stops.
	Rule string `json:"rule"`
}

// ValidateContent checks the string-encoded documents in body and returns
// their failures in document order of the strings, or nil.
//
// It needs CompileOptions.AssertContent, and checks the content keywords of
// 2019-09 and later. Draft 7 content keywords are assertions instead.
//
// The content keywords are annotations, so Velo checks a string only when the
// schema with the keywords and each schema that applies it pass. A failed
// anyOf branch or a not schema adds nothing, and a body that fails the schema
// has no content issues. Velo does not check the string-encoded documents in
// a content. See docs/json-schema.md.
func (s *Schema) ValidateContent(body []byte) []ContentIssue {
	if s == nil || s.content == nil || !s.IsValid(body) {
		return nil
	}
	w := contentWalk{carries: s.content, r: jsonResult{check: true}}
	w.r.startWork(len(body))
	w.visit([]*schemaNode{s.root}, bytes.Trim(body, " \t\r\n"), "")
	return w.issues
}

// contentCarriers returns the schemas whose annotations can hold apart content
// keywords: the schemas with such keywords, and each schema that applies one
// of them in place or to a member or item. It returns nil when no schema has
// apart content keywords.
func contentCarriers(root *schemaNode) map[*schemaNode]bool {
	users := map[*schemaNode][]*schemaNode{}
	seen := map[*schemaNode]bool{}
	var marked []*schemaNode
	for stack := []*schemaNode{root}; len(stack) > 0; {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == nil || seen[n] {
			continue
		}
		seen[n] = true
		if n.apart {
			marked = append(marked, n)
		}
		for _, sub := range n.annotating(nil) {
			if sub != nil {
				users[sub] = append(users[sub], n)
				stack = append(stack, sub)
			}
		}
	}
	if len(marked) == 0 {
		return nil
	}
	carries := map[*schemaNode]bool{}
	for len(marked) > 0 {
		n := marked[len(marked)-1]
		marked = marked[:len(marked)-1]
		if !carries[n] {
			carries[n] = true
			marked = append(marked, users[n]...)
		}
	}
	return carries
}

// annotating appends the schemas whose annotations n can keep: the in-place
// schemas except not, and the schemas of members and items. propertyNames
// applies to names, which have no instance location. contentSchema applies to
// a separate document.
func (n *schemaNode) annotating(dst []*schemaNode) []*schemaNode {
	dst = append(dst, n.ref, n.ifNode, n.thenNode, n.elseNode, n.additional, n.unevalObj, n.unevalArr, n.items, n.contains)
	for _, list := range [][]*schemaNode{n.allOf, n.anyOf, n.oneOf, n.typeSchemas, n.prefix} {
		dst = append(dst, list...)
	}
	for _, dep := range n.dependents {
		dst = append(dst, dep.node)
	}
	for _, p := range n.properties {
		dst = append(dst, p.node)
	}
	for _, p := range n.patterns {
		dst = append(dst, p.node)
	}
	return dst
}

// decodeContent returns the content of the string text, decoded as
// contentEncoding says, and checks that it has the media type of
// contentMediaType. Rule is the first content keyword that fails, or empty.
func (n *schemaNode) decodeContent(text string) (content []byte, rule string) {
	if !n.base64 {
		content = []byte(text)
	} else if decoded, err := base64.StdEncoding.DecodeString(text); err == nil {
		content = decoded
	} else {
		return nil, "contentEncoding"
	}
	// The content must be strict JSON, as the body must.
	if n.jsonContent && !jsontext.Value(content).IsValid() {
		return nil, "contentMediaType"
	}
	return content, ""
}

// errStopped ends the members or items of a content walk that stopped.
var errStopped = errors.New("content walk stopped")

// contentWalk collects the content issues of one body. IsValid read all of
// the body, so the body is valid JSON, and its reads and probes return no
// error.
type contentWalk struct {
	carries map[*schemaNode]bool // Schema.content.
	r       jsonResult           // Probes and pattern matches.
	issues  []ContentIssue
	limited map[string]bool // Paths with a patternLimit issue.
}

func (w *contentWalk) add(path string, issue velo.Issue) {
	w.issues = append(w.issues, ContentIssue{Path: path, ContentPath: issue.Path, Rule: issue.Rule})
}

// stopped reports whether the walk used its work budget.
func (w *contentWalk) stopped() bool { return w.r.work < 0 }

// begin starts the probes and matches that decide which schemas apply.
func (w *contentWalk) begin() {
	w.r.unfinished, w.r.failed = nil, false
}

// unsure reports whether a probe or match since begin reached the step or
// memory limit. The result then does not tell which schemas apply, so unsure
// adds patternLimit at path, once for each path.
func (w *contentWalk) unsure(path string) bool {
	if w.r.unfinished == nil {
		return false
	}
	if !w.limited[path] {
		if w.limited == nil {
			w.limited = map[string]bool{}
		}
		w.limited[path] = true
		w.add(path, velo.Issue{Rule: w.r.unfinished.rule})
	}
	return true
}

// applies reports whether raw, the value at path, satisfies sub, which applies
// only under that condition.
func (w *contentWalk) applies(sub *schemaNode, raw []byte, path string) bool {
	w.begin()
	passed, _ := w.r.probe(sub, raw)
	return !w.unsure(path) && passed
}

// visit adds the content issues of raw, the value at path, for the schemas in
// set. Raw satisfies each schema in set. A visit reads the members or items of
// raw again, so it spends the length of raw from the work budget. After the
// budget runs out, the walk stops.
func (w *contentWalk) visit(set []*schemaNode, raw []byte, path string) {
	if w.stopped() {
		return
	}
	if set = w.expand(set, raw, path); len(set) == 0 || w.stopped() {
		return
	}
	kind := jsontext.Value(raw).Kind()
	if kind == '{' || kind == '[' {
		w.begin()
		w.r.spend(len(raw))
		if w.unsure(path) {
			return
		}
	}
	switch kind {
	case '"':
		text, _ := jsontext.AppendUnquote(nil, raw)
		first := len(w.issues)
		for _, n := range set {
			if n.apart {
				w.check(n, string(text), path, first)
			}
		}
	case '{':
		w.members(set, raw, path)
	case '[':
		w.items(set, raw, path)
	}
}

// expand returns the schemas of set that carry content keywords, each with the
// in-place schemas that apply to raw, in validation order. Each schema
// appears once.
func (w *contentWalk) expand(set []*schemaNode, raw []byte, path string) []*schemaNode {
	var out []*schemaNode
	seen := map[*schemaNode]bool{}
	for _, n := range set {
		out = w.expandNode(out, seen, n, raw, path)
	}
	return out
}

// expandNode appends n to out, then the in-place schemas of n that apply to
// raw, the value at path. It skips a schema that carries no content keywords
// or that seen holds, and adds each schema that it appends to seen.
func (w *contentWalk) expandNode(out []*schemaNode, seen map[*schemaNode]bool, n *schemaNode, raw []byte, path string) []*schemaNode {
	if !w.carries[n] || seen[n] {
		return out
	}
	seen[n] = true
	out = append(out, n)
	// n passes, so each schema that always applies passes too.
	out = w.expandNode(out, seen, n.ref, raw, path)
	for _, sub := range n.allOf {
		out = w.expandNode(out, seen, sub, raw, path)
	}
	if n.ifNode != nil && (w.carries[n.ifNode] || w.carries[n.thenNode] || w.carries[n.elseNode]) {
		out = w.expandIf(out, seen, n, raw, path)
	}
	out = w.expandDependents(out, seen, n, raw, path)
	for _, branches := range [][]*schemaNode{n.anyOf, n.oneOf, n.typeSchemas} {
		for _, sub := range branches {
			if w.carries[sub] && w.applies(sub, raw, path) {
				out = w.expandNode(out, seen, sub, raw, path)
			}
		}
	}
	return out
}

// expandDependents expands the dependentSchemas schema of each name that the
// object raw has.
func (w *contentWalk) expandDependents(out []*schemaNode, seen map[*schemaNode]bool, n *schemaNode, raw []byte, path string) []*schemaNode {
	if len(n.dependents) == 0 {
		return out
	}
	present, err := n.presentNames(raw)
	if err != nil {
		return out
	}
	for _, dep := range n.dependents {
		if w.carries[dep.node] && present[dep.seen] {
			out = w.expandNode(out, seen, dep.node, raw, path)
		}
	}
	return out
}

// expandIf expands the if and then schemas of n when raw satisfies the if
// schema, and the else schema otherwise. It expands none when the probe is
// unsure.
func (w *contentWalk) expandIf(out []*schemaNode, seen map[*schemaNode]bool, n *schemaNode, raw []byte, path string) []*schemaNode {
	w.begin()
	passed, _ := w.r.probe(n.ifNode, raw)
	switch {
	case w.unsure(path):
		return out
	case passed:
		out = w.expandNode(out, seen, n.ifNode, raw, path)
		return w.expandNode(out, seen, n.thenNode, raw, path)
	}
	return w.expandNode(out, seen, n.elseNode, raw, path)
}

// check adds the content issues of the string text, the value at path, for
// the content keywords of n. Issues from first on belong to the same string.
// Two schemas can give the same issue, which check adds once.
func (w *contentWalk) check(n *schemaNode, text, path string, first int) {
	var added map[velo.Issue]bool
	if len(w.issues) > first {
		added = map[velo.Issue]bool{}
		for _, issue := range w.issues[first:] {
			added[velo.Issue{Path: issue.ContentPath, Rule: issue.Rule}] = true
		}
	}
	add := func(issue velo.Issue) {
		if !added[issue] {
			w.add(path, issue)
		}
	}
	content, rule := n.decodeContent(text)
	if rule != "" {
		add(velo.Issue{Rule: rule})
		return
	}
	if n.content == nil {
		return
	}
	for _, issue := range (&Schema{root: n.content}).ValidateAll(content) {
		add(issue)
	}
}

// unevaluated returns, for each schema of set with unevaluatedProperties or
// unevaluatedItems that carries content keywords, the members or items that
// the schema evaluates. Other entries are nil.
func (w *contentWalk) unevaluated(set []*schemaNode, raw []byte, kind jsontext.Kind, path string) []*evaluation {
	evaluated := make([]*evaluation, len(set))
	for i, n := range set {
		rest := n.unevalObj
		if kind == '[' {
			rest = n.unevalArr
		}
		if !w.carries[rest] {
			continue
		}
		e := &evaluation{names: map[string]bool{}, indexes: map[int]bool{}}
		w.begin()
		_ = n.evaluate(&w.r, raw, kind, e, true)
		if !w.unsure(path) && !e.all {
			evaluated[i] = e
		}
	}
	return evaluated
}

// members visits each member of the object raw, the value at path, with the
// schemas of set that apply to it.
func (w *contentWalk) members(set []*schemaNode, raw []byte, path string) {
	evaluated := w.unevaluated(set, raw, '{', path)
	_ = eachChild(raw, func(name string, _ int, value []byte) error {
		if w.stopped() {
			return errStopped
		}
		at := pointerChild(path, name)
		var next []*schemaNode
		w.begin()
		for i, n := range set {
			next = w.memberSchemas(next, n, name, evaluated[i])
		}
		if !w.unsure(at) {
			w.visit(next, value, at)
		}
		return nil
	})
}

// memberSchemas appends to next the schemas of n that apply to the member
// name. E is the entry of n that unevaluated returns.
func (w *contentWalk) memberSchemas(next []*schemaNode, n *schemaNode, name string, e *evaluation) []*schemaNode {
	declared := n.properties[name].node
	matched := declared != nil
	if matched {
		next = append(next, declared)
	}
	// additionalProperties needs each pattern match. Other patterns matter
	// only when their schema carries content keywords.
	needed := !matched && w.carries[n.additional]
	for j := range n.patterns {
		p := &n.patterns[j]
		if (needed || w.carries[p.node]) && w.r.match(&p.re, name) {
			matched = true
			next = append(next, p.node)
		}
	}
	if !matched && n.additional != nil {
		next = append(next, n.additional)
	}
	if e != nil && !e.names[name] {
		next = append(next, n.unevalObj)
	}
	return next
}

// items visits each item of the array raw, the value at path, with the schemas
// of set that apply to it.
func (w *contentWalk) items(set []*schemaNode, raw []byte, path string) {
	evaluated := w.unevaluated(set, raw, '[', path)
	_ = eachChild(raw, func(_ string, index int, value []byte) error {
		if w.stopped() {
			return errStopped
		}
		at := pointerChild(path, strconv.Itoa(index))
		var next []*schemaNode
		for i, n := range set {
			if index < len(n.prefix) {
				next = append(next, n.prefix[index])
			} else {
				next = append(next, n.items)
			}
			if w.carries[n.contains] && w.applies(n.contains, value, at) {
				next = append(next, n.contains)
			}
			if e := evaluated[i]; e != nil && index >= e.items && !e.indexes[index] {
				next = append(next, n.unevalArr)
			}
		}
		w.visit(next, value, at)
		return nil
	})
}

// compileContent reads contentEncoding, contentMediaType, or contentSchema.
// Without CompileOptions.AssertContent, they are annotations.
func (c *schemaCompiler) compileContent(s *nodeState, k schemaKeyword) error {
	n := s.n
	if k.name == "contentSchema" {
		child, err := c.compileNode(k.value, k.path, s.depth+1)
		if err != nil {
			return err
		}
		// Without a checked contentMediaType, contentSchema is an annotation,
		// as the specification says. contentMediaType sorts first, so
		// jsonContent is already set. Only drafts with an apart content
		// result have contentSchema.
		if n.jsonContent {
			n.content = child
		}
		return nil
	}
	text, err := k.text()
	if err != nil || !c.assertContent {
		return err
	}
	// MIME names are case-insensitive.
	switch {
	case k.name == "contentEncoding" && strings.EqualFold(text, "base64"):
		n.base64 = true
	case k.name == "contentMediaType" && strings.EqualFold(text, "application/json"):
		n.jsonContent = true
	case c.ignore: // An annotation, as an unknown format name.
	case k.name == "contentEncoding":
		return k.invalid(fmt.Sprintf("unknown encoding %q", text))
	default:
		return k.invalid(fmt.Sprintf("unknown media type %q", text))
	}
	// From 2019-09, the content result is apart from the instance result, so
	// the keywords add no assertion.
	if n.base64 || n.jsonContent {
		if n.apart = c.draft.version >= 2019; !n.apart {
			s.assertions++
		}
	}
	return nil
}
