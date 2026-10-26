package velo

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"strconv"
)

// ContentIssue is one failure of a string-encoded document: the content of a
// string that contentEncoding and contentMediaType describe.
type ContentIssue struct {
	// Path is a JSON Pointer to the string in the body.
	Path string `json:"path"`
	// Issue is the failure. Rule contentEncoding means that the string does
	// not decode, and rule contentMediaType means that the content is not
	// JSON. Other issues come from contentSchema, and their paths point into
	// the content. Rule patternLimit means that a pattern match reached its
	// step limit, so Velo cannot tell which content keywords apply.
	Issue Issue `json:"issue"`
}

// AppendContentIssues checks the string-encoded documents in body, and
// appends at most limit new content issues, preserving dst. Zero means
// unlimited; a negative limit returns dst without reading body. Issues come in
// document order of the strings.
//
// It needs CompileOptions.AssertContent, and checks the content keywords of
// 2019-09 and later. Draft 7 content keywords are assertions instead.
//
// The content keywords are annotations, so Velo checks a string only when the
// schema with the keywords and each schema that applies it pass. A failed
// anyOf branch or a not schema adds nothing, and a body that fails the schema
// has no content issues. Velo does not check the string-encoded documents in
// a content. See docs/json-schema.md.
func (s *Schema) AppendContentIssues(dst []ContentIssue, body []byte, limit int) []ContentIssue {
	if limit < 0 || s == nil || s.content == nil || !s.CheckJSON(body) {
		return dst
	}
	w := contentWalk{carries: s.content, r: jsonResult{check: true}, issues: dst, start: len(dst), limit: limit}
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

// contentWalk collects the content issues of one body. CheckJSON read all of
// the body, so the body is valid JSON, and its reads and probes return no
// error.
type contentWalk struct {
	carries map[*schemaNode]bool // Schema.content.
	r       jsonResult           // Probes and pattern matches.
	issues  []ContentIssue
	start   int
	limit   int
	limited map[string]bool // Paths with a patternLimit issue.
}

func (w *contentWalk) full() bool {
	return w.limit > 0 && len(w.issues)-w.start >= w.limit
}

func (w *contentWalk) add(path string, issue Issue) {
	if !w.full() {
		w.issues = append(w.issues, ContentIssue{path, issue})
	}
}

// begin starts the probes and matches that decide which schemas apply.
func (w *contentWalk) begin() {
	if w.r.runs != nil {
		w.r.runs.met = false
	}
}

// unsure reports whether a probe or match since begin reached the step or
// memory limit. The result then does not tell which schemas apply, so unsure
// adds patternLimit at path, once for each path.
func (w *contentWalk) unsure(path string) bool {
	if w.r.runs == nil || !w.r.runs.met {
		return false
	}
	if !w.limited[path] {
		if w.limited == nil {
			w.limited = map[string]bool{}
		}
		w.limited[path] = true
		w.add(path, Issue{Rule: "patternLimit"})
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
// set. Raw satisfies each schema in set.
func (w *contentWalk) visit(set []*schemaNode, raw []byte, path string) {
	if set = w.expand(set, raw, path); len(set) == 0 || w.full() {
		return
	}
	switch jsontext.Value(raw).Kind() {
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
	var add func(n *schemaNode)
	add = func(n *schemaNode) {
		if !w.carries[n] || seen[n] {
			return
		}
		seen[n] = true
		out = append(out, n)
		// n passes, so each schema that always applies passes too.
		add(n.ref)
		for _, sub := range n.allOf {
			add(sub)
		}
		if n.ifNode != nil && (w.carries[n.ifNode] || w.carries[n.thenNode] || w.carries[n.elseNode]) {
			w.begin()
			passed, _ := w.r.probe(n.ifNode, raw)
			switch {
			case w.unsure(path):
			case passed:
				add(n.ifNode)
				add(n.thenNode)
			default:
				add(n.elseNode)
			}
		}
		for _, dep := range n.dependents {
			if w.carries[dep.node] {
				if present, _ := hasMember(raw, dep.name); present {
					add(dep.node)
				}
			}
		}
		for _, branches := range [][]*schemaNode{n.anyOf, n.oneOf, n.typeSchemas} {
			for _, sub := range branches {
				if w.carries[sub] && w.applies(sub, raw, path) {
					add(sub)
				}
			}
		}
	}
	for _, n := range set {
		add(n)
	}
	return out
}

// check adds the content issues of the string text, the value at path, for
// the content keywords of n. Issues from first on belong to the same string.
// Two schemas can give the same issue, which check adds once.
func (w *contentWalk) check(n *schemaNode, text, path string, first int) {
	var added map[Issue]bool
	if len(w.issues) > first {
		added = map[Issue]bool{}
		for _, issue := range w.issues[first:] {
			added[issue.Issue] = true
		}
	}
	add := func(issue Issue) {
		if !added[issue] {
			w.add(path, issue)
		}
	}
	content, rule := n.decodeContent(text)
	if rule != "" {
		add(Issue{Rule: rule})
		return
	}
	if n.content == nil || w.full() {
		return
	}
	// Each repeated issue can take the place of a new one.
	limit := 0
	if w.limit > 0 {
		limit = w.limit - (first - w.start)
	}
	for _, issue := range (&Schema{root: n.content}).AppendIssues(nil, content, limit) {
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
		if w.full() {
			return nil
		}
		at := pointerChild(path, name)
		var next []*schemaNode
		w.begin()
		for i, n := range set {
			declared := n.properties[name].node
			matched := declared != nil
			if matched {
				next = append(next, declared)
			}
			// additionalProperties needs each pattern match. Other
			// patterns matter only when their schema carries content
			// keywords.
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
			if e := evaluated[i]; e != nil && !e.names[name] {
				next = append(next, n.unevalObj)
			}
		}
		if !w.unsure(at) {
			w.visit(next, value, at)
		}
		return nil
	})
}

// items visits each item of the array raw, the value at path, with the schemas
// of set that apply to it.
func (w *contentWalk) items(set []*schemaNode, raw []byte, path string) {
	evaluated := w.unevaluated(set, raw, '[', path)
	_ = eachChild(raw, func(_ string, index int, value []byte) error {
		if w.full() {
			return nil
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
