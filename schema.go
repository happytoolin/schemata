package velo

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Schema is an immutable compiled JSON Schema subset. It is safe for concurrent
// calls. Compile must create it; a nil or zero Schema fails with rule "schema".
type Schema struct{ root *schemaNode }

const (
	objectType uint8 = 1 << iota
	arrayType
	stringType
	numberType
	integerType
	booleanType
	nullType
)

type schemaNode struct {
	ref        *schemaNode
	types      uint8
	reject     bool
	enum       []schemaScalar
	bounds     []schemaBound
	properties map[string]schemaProperty
	required   []string
	closed     bool
	items      *schemaNode
}

type schemaProperty struct {
	node     *schemaNode
	required int // -1 when optional; nil node means not declared in properties.
}

type schemaScalar struct {
	kind jsontext.Kind
	text string
	num  decimal
}

type schemaBound struct {
	rule      string
	kind      uint8
	value     decimal
	lower     bool
	exclusive bool
}

// Compile prepares a strict, limited subset of JSON Schema 2020-12. Unsupported
// keywords and invalid keyword values return an error. See README.md for the
// complete subset. The result retains no schemaJSON bytes owned by the caller.
func Compile(schemaJSON []byte) (*Schema, error) {
	c := schemaCompiler{nodes: map[string]*schemaNode{}, refs: map[string]string{}}
	n, err := c.compileNode(schemaJSON, "", 0)
	if err != nil {
		return nil, err
	}
	if err := c.resolve(); err != nil {
		return nil, err
	}
	return &Schema{root: n}, nil
}

type schemaCompiler struct {
	nodes map[string]*schemaNode
	refs  map[string]string
}

func (c *schemaCompiler) resolve() error {
	paths := slices.Sorted(maps.Keys(c.refs))
	for _, path := range paths {
		ref := c.refs[path]
		fragment, err := url.PathUnescape(strings.TrimPrefix(ref, "#"))
		if err != nil || !strings.HasPrefix(ref, "#") || fragment != "" && !strings.HasPrefix(fragment, "/") || !jsontext.Pointer(fragment).IsValid() {
			return fmt.Errorf("schema %s/$ref: expected a local JSON Pointer fragment", path)
		}
		target := c.nodes[fragment]
		if target == nil {
			return fmt.Errorf("schema %s/$ref: target %q is not a supported schema location", path, ref)
		}
		c.nodes[path].ref = target
	}
	// A cycle through only $ref edges never consumes an instance value. Cycles
	// through properties/items are valid recursive data schemas.
	done := map[*schemaNode]int{}
	for _, path := range paths {
		var chain []*schemaNode
		seen := map[*schemaNode]bool{}
		n := c.nodes[path]
		for n != nil && done[n] == 0 {
			if seen[n] {
				return fmt.Errorf("schema %s/$ref: reference cycle without a child instance", path)
			}
			seen[n] = true
			chain = append(chain, n)
			if len(chain) > 257 {
				return fmt.Errorf("schema %s/$ref: reference chain exceeds 256", path)
			}
			n = n.ref
		}
		depth := done[n]
		for i := len(chain) - 1; i >= 0; i-- {
			depth++
			if depth > 257 {
				return fmt.Errorf("schema %s/$ref: reference chain exceeds 256", path)
			}
			done[chain[i]] = depth
		}
	}
	return nil
}

func (c *schemaCompiler) compileNode(raw []byte, path string, depth int) (*schemaNode, error) {
	bad := func(message string) (*schemaNode, error) {
		return nil, fmt.Errorf("schema %s: %s", path, message)
	}
	if depth > 256 {
		return bad("schema nesting exceeds 256")
	}
	raw = bytes.TrimSpace(raw)
	if !jsontext.Value(raw).IsValid() {
		return bad("invalid JSON")
	}
	n := new(schemaNode)
	c.nodes[path] = n
	if bytes.Equal(raw, []byte("true")) || bytes.Equal(raw, []byte("false")) {
		n.reject = raw[0] == 'f'
		return n, nil
	}
	if raw[0] != '{' {
		return bad("expected an object or boolean schema")
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	// Sorted keys make compile failures stable. Runtime order is documented below.
	keys := slices.Sorted(maps.Keys(fields))
	for _, key := range keys {
		value := fields[key]
		keywordPath := pointerChild(path, key)
		invalid := func(message string) (*schemaNode, error) {
			return nil, fmt.Errorf("schema %s: %s", keywordPath, message)
		}
		switch key {
		case "$ref":
			var ref string
			if value.Kind() != '"' || json.Unmarshal(value, &ref) != nil {
				return invalid("expected a string")
			}
			c.refs[path] = ref
		case "$defs":
			if value.Kind() != '{' {
				return invalid("expected an object of schemas")
			}
			var defs map[string]jsontext.Value
			if err := json.Unmarshal(value, &defs); err != nil {
				return nil, err
			}
			for _, name := range slices.Sorted(maps.Keys(defs)) {
				if _, err := c.compileNode(defs[name], pointerChild(keywordPath, name), depth+1); err != nil {
					return nil, err
				}
			}
		case "$schema", "$comment", "title", "description":
			if value.Kind() != '"' {
				return invalid("expected a string")
			}
			var text string
			if err := json.Unmarshal(value, &text); err != nil {
				return nil, err
			}
			if key == "$schema" && text != "https://json-schema.org/draft/2020-12/schema" {
				return invalid("only the 2020-12 subset is supported")
			}
		case "default": // Annotation only; never inserts or validates a value.
		case "examples":
			if value.Kind() != '[' {
				return invalid("expected an array")
			}
		case "deprecated", "readOnly", "writeOnly", "additionalProperties":
			if value.Kind() != 't' && value.Kind() != 'f' {
				return invalid("only boolean values are supported")
			}
			if key == "additionalProperties" {
				n.closed = value.Kind() == 'f'
			}
		case "type":
			var names []string
			if value.Kind() == '"' {
				var name string
				if err := json.Unmarshal(value, &name); err != nil {
					return nil, err
				}
				names = []string{name}
			} else if value.Kind() == '[' {
				if err := json.Unmarshal(value, &names); err != nil {
					return invalid("expected type names")
				}
			}
			if len(names) == 0 {
				return invalid("expected a type name or nonempty array")
			}
			for _, name := range names {
				bit := map[string]uint8{"object": objectType, "array": arrayType, "string": stringType, "number": numberType, "integer": integerType, "boolean": booleanType, "null": nullType}[name]
				if bit == 0 || n.types&bit != 0 {
					return invalid("unknown or duplicate type")
				}
				n.types |= bit
			}
		case "properties":
			if value.Kind() != '{' {
				return invalid("expected an object")
			}
			var props map[string]jsontext.Value
			if err := json.Unmarshal(value, &props); err != nil {
				return nil, err
			}
			n.properties = make(map[string]schemaProperty, len(props))
			propNames := slices.Sorted(maps.Keys(props))
			for _, name := range propNames {
				child, err := c.compileNode(props[name], pointerChild(keywordPath, name), depth+1)
				if err != nil {
					return nil, err
				}
				n.properties[name] = schemaProperty{node: child, required: -1}
			}
		case "required":
			var names []jsontext.Value
			if value.Kind() != '[' || json.Unmarshal(value, &names) != nil {
				return invalid("expected unique property names")
			}
			for _, rawName := range names {
				var name string
				if rawName.Kind() != '"' || json.Unmarshal(rawName, &name) != nil {
					return invalid("expected property names")
				}
				n.required = append(n.required, name)
			}
			if !Unique(n.required) {
				return invalid("expected unique property names")
			}
		case "items":
			child, err := c.compileNode(value, keywordPath, depth+1)
			if err != nil {
				return nil, err
			}
			n.items = child
		case "enum":
			if value.Kind() != '[' {
				return invalid("expected an array of scalars")
			}
			n.enum = []schemaScalar{}
			d := jsontext.NewDecoder(bytes.NewReader(value))
			if _, err := d.ReadToken(); err != nil {
				return nil, err
			}
			for d.PeekKind() != ']' {
				t, err := d.ReadToken()
				if err != nil {
					return nil, err
				}
				if t.Kind() == '{' || t.Kind() == '[' {
					return invalid("enum supports only scalar values")
				}
				s := schemaScalar{kind: t.Kind(), text: t.String()}
				if s.kind == '0' {
					s.num = parseDecimal(s.text)
				}
				n.enum = append(n.enum, s)
			}
		case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "minItems", "maxItems", "minProperties", "maxProperties":
			if value.Kind() != '0' {
				return invalid("expected a number")
			}
			b := schemaBound{rule: key, value: parseDecimal(string(value)), kind: numberType, lower: strings.Contains(key, "inimum") || strings.HasPrefix(key, "min"), exclusive: strings.HasPrefix(key, "exclusive")}
			switch {
			case strings.HasSuffix(key, "Length"):
				b.kind = stringType
			case strings.HasSuffix(key, "Items"):
				b.kind = arrayType
			case strings.HasSuffix(key, "Properties"):
				b.kind = objectType
			}
			if b.kind != numberType && (b.value.neg || !b.value.integer()) {
				return invalid("expected a nonnegative integer")
			}
			n.bounds = append(n.bounds, b)
		default:
			return invalid("unsupported keyword")
		}
	}
	if len(n.required) > 0 && n.properties == nil {
		n.properties = make(map[string]schemaProperty, len(n.required))
	}
	for i, name := range n.required {
		p := n.properties[name]
		p.required = i
		n.properties[name] = p
	}
	return n, nil
}

// CheckJSON reports whether body is strict JSON and satisfies the schema.
func (s *Schema) CheckJSON(body []byte) bool {
	r := jsonResult{limit: 1, check: true}
	s.evaluate(body, &r)
	return !r.failed
}

// ValidateJSON returns the first Issue, or nil. Syntax errors take precedence
// over schema issues, including syntax errors after the first failed assertion.
func (s *Schema) ValidateJSON(body []byte) error {
	issues := s.AppendIssues(nil, body, 1)
	if len(issues) > 0 {
		return issues[0]
	}
	return nil
}

// ValidateAllJSON returns every issue for body in validation order.
func (s *Schema) ValidateAllJSON(body []byte) []Issue {
	return s.AppendIssues(nil, body, 0)
}

// AppendIssues appends at most limit new issues, preserving dst. Zero means
// unlimited; a negative limit returns dst without reading body. Paths are JSON
// Pointers. Rules are schema keywords, "false", "json", or "schema".
func (s *Schema) AppendIssues(dst []Issue, body []byte, limit int) []Issue {
	if limit < 0 {
		return dst
	}
	r := jsonResult{issues: dst, start: len(dst), limit: limit}
	s.evaluate(body, &r)
	return r.issues
}

func (s *Schema) evaluate(body []byte, r *jsonResult) {
	if s == nil || s.root == nil {
		r.add("", "schema")
		return
	}
	d := jsontext.NewDecoder(bytes.NewReader(body))
	r.decoder = d
	err := s.root.walk(d, r)
	if err == nil {
		_, err = d.ReadToken()
		if errors.Is(err, io.EOF) {
			return
		}
	}
	// A malformed document produces one syntax issue, never partial schema
	// diagnostics. Existing caller entries remain intact.
	r.issues = r.issues[:r.start]
	r.decoder = nil
	r.add(jsonErrorPath(body), "json")
}

// Token reads and bulk value reads can place the same malformed delimiter at
// different pointers. Use token traversal for stable syntax paths, regardless
// of the schema, result mode, or the point where schema diagnostics stopped.
func jsonErrorPath(body []byte) string {
	d := jsontext.NewDecoder(bytes.NewReader(body))
	for {
		_, err := d.ReadToken()
		if err == nil {
			continue
		}
		if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
			return string(e.JSONPointer)
		}
		return ""
	}
}

func pointerChild(path, name string) string {
	return path + "/" + strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}
