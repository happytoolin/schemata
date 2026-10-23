package main

import (
	"crypto/sha256"
	"encoding/hex"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/happytoolin/velo/internal/gen"
)

type capturedNode struct {
	Kind     string          `json:"kind"`
	Type     string          `json:"type"`
	Literal  string          `json:"literal"`
	Nil      bool            `json:"nil"`
	Element  *capturedNode   `json:"element"`
	Elements []capturedNode  `json:"elements"`
	Fields   []capturedField `json:"fields"`
	Key      *capturedNode   `json:"key"`
	Entries  []capturedEntry `json:"entries"`
	Reason   string          `json:"reason"`
}
type capturedEntry struct {
	Key   capturedNode `json:"key"`
	Value capturedNode `json:"value"`
}
type capturedField struct {
	Name     string       `json:"name"`
	JSON     string       `json:"json"`
	Tag      string       `json:"tag"`
	Value    capturedNode `json:"value"`
	Embedded bool         `json:"embedded"`
	KeepType bool         `json:"keep_type"`
}
type capturedCall struct {
	TimeOrigin     string
	Function       string        `json:"function"`
	Line           int           `json:"line"`
	Sequence       int           `json:"sequence"`
	Path           string        `json:"path"`
	OriginTag      string        `json:"origin_tag"`
	Method         string        `json:"method"`
	Tag            string        `json:"tag"`
	Expected       bool          `json:"expected"`
	Reason         string        `json:"reason"`
	RequiredStruct bool          `json:"required_struct"`
	Value          capturedNode  `json:"value"`
	Other          *capturedNode `json:"other"`
	Context        *capturedNode `json:"context"`
}

func (i *importer) captured(source string) error {
	path := filepath.Join(source, "..", "captures.json")
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var pin struct {
		CaptureSHA256 string            `json:"capture_sha256"`
		SourceSHA256  string            `json:"source_manifest_sha256"`
		Recorder      map[string]string `json:"recorder_sha256"`
	}
	pinBody, err := os.ReadFile(path + ".manifest.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(pinBody, &pin); err != nil {
		return err
	}
	checkHash := func(body []byte, want string) bool {
		sum := sha256.Sum256(body)
		return hex.EncodeToString(sum[:]) == want
	}
	if !checkHash(body, pin.CaptureSHA256) {
		return fmt.Errorf("capture checksum mismatch")
	}
	manifest, err := os.ReadFile(filepath.Join(source, "manifest.json"))
	if err != nil {
		return err
	}
	if !checkHash(manifest, pin.SourceSHA256) {
		return fmt.Errorf("capture source pin changed; run upstream-capture")
	}
	for name, want := range pin.Recorder {
		data, err := os.ReadFile(filepath.Join(source, "..", "..", "cmd", "upstream-capture", name))
		if err != nil {
			return err
		}
		if !checkHash(data, want) {
			return fmt.Errorf("capture recorder changed; run upstream-capture")
		}
	}
	var captures struct {
		Version    string         `json:"version"`
		Passed     bool           `json:"passed"`
		TimeOrigin string         `json:"time_origin"`
		Calls      []capturedCall `json:"calls"`
	}
	if err := json.Unmarshal(body, &captures); err != nil {
		return err
	}
	if !captures.Passed || captures.Version != i.data.Version {
		return fmt.Errorf("capture must come from a passing pinned upstream suite")
	}
	for _, c := range captures.Calls {
		c.TimeOrigin = captures.TimeOrigin
		i.addCaptured(c)
	}
	return nil
}

func (i *importer) addCaptured(c capturedCall) {
	r := record{ID: fmt.Sprintf("%s:%d:run-%d", c.Function, c.Line, c.Sequence), Function: c.Function, Line: c.Line,
		Tag: c.Tag, Expected: c.Expected, Reason: c.Reason, Source: "var", SourcePath: c.Path, SourceTag: c.OriginTag, RequiredStruct: c.RequiredStruct, cross: c.Other != nil}
	if c.Method == "Field" || c.Method == "Rule" {
		r.Source = strings.ToLower(c.Method)
	}
	if strings.HasPrefix(c.Method, "Struct") {
		r.Source = "struct"
		r.Struct = true
		r.Rule = "struct"
	}
	if !r.Struct {
		r.Rule, _, _ = strings.Cut(c.Tag, "=")
		r.Rule, _, _ = strings.Cut(r.Rule, ",")
		r.Rule, _, _ = strings.Cut(r.Rule, "|")
	}
	if r.Reason == "" && r.Struct && c.Method != "Struct" && c.Method != "StructCtx" {
		r.Reason = "partial, excluded, and filtered struct APIs need a separate Velo model"
	}
	types := maps.Clone(i.types)
	if types == nil {
		types = map[string]string{}
	}
	b := &captureBuilder{types: types}
	if c.Context != nil {
		r.Context = true
		if tag, err := translate(r.Tag, false); err != nil {
			r.Reason = err.Error()
		} else {
			r.VeloTag = tag
		}
	}
	if r.Reason == "" {
		n := c.Value
		if r.Context {
			n = *c.Context
		}
		if clockTimeNode(n, c.Tag) {
			origin, err := time.Parse(time.RFC3339Nano, c.TimeOrigin)
			if err != nil {
				r.Reason = "current-time capture needs a valid time origin"
			} else {
				b.timeOrigin = fmt.Sprintf("time.Unix(%d,%d).UTC()", origin.Unix(), origin.Nanosecond())
			}
		}
		root := n
		for root.Kind == "ptr" && root.Element != nil {
			root = *root.Element
		}
		if r.Struct && root.Kind == "struct" && len(root.Fields) == 0 {
			r.Reason = "empty struct has no transferable assertions"
		}
		// Var skips the rules of a struct value and checks only its fields.
		// isdefault can fail on a non-nil struct pointer. On a value struct,
		// required can also fail, and the other rules can skip the fields.
		target, skipped := n, []string{"isdefault", "required", "omitempty", "omitzero", "structonly", "nostructlevel"}
		for (target.Kind == "ptr" || target.Kind == "pointer") && !target.Nil && target.Element != nil {
			target, skipped = *target.Element, []string{"isdefault"}
		}
		if !r.Struct && !r.Context && target.Kind == "struct" && slices.ContainsFunc(strings.Split(c.Tag, ","), func(rule string) bool {
			return slices.Contains(skipped, rule)
		}) {
			r.Reason = "peer Var skips the rules of a struct value; the Struct case checks them"
		}
		// A conditional projection activates only the tag of its target value.
		if !c.RequiredStruct && legacyRequired(c.Value, c.Tag) {
			r.Reason = "Velo checks required on a value struct, as go-playground does with WithRequiredStructEnabled"
		}
		v, err := b.render(n)
		if err != nil {
			r.Reason = err.Error()
		} else {
			r.Kind, r.Value = v.kind, v.expr
		}
	}
	if r.Reason == "" && r.cross {
		other, err := b.render(*c.Other)
		if err != nil || other.kind != r.Kind {
			r.Reason = "sibling comparison needs equal supported scalar types"
		} else {
			r.other = other
		}
	}
	if r.Reason == "" {
		if r.Struct || r.Context {
			name := strings.TrimPrefix(r.Kind, "*")
			r.model = name
			r.modelExpr = r.Value
			if !strings.HasPrefix(r.Kind, "*") {
				r.modelExpr = "new(" + r.Value + ")"
			}
			key := "struct:" + name
			var err error
			if i.models[key] == "" {
				err = i.checkModel(name, b, "")
			}
			if err != nil {
				r.Reason = "Velo generation rejects this struct: " + err.Error()
			} else {
				i.models[key] = name
			}
		} else {
			tag, err := translate(r.Tag, r.cross)
			if err != nil {
				r.Reason = err.Error()
			} else {
				r.VeloTag = tag
				i.installScalar(&r, b)
			}
		}
	}
	if r.Reason == "" {
		i.types = b.types
		i.definitions = append(i.definitions, b.definitions...)
		i.needsTime = i.needsTime || b.needsTime
		r.Maps = b.maps
		r.Times = b.times
		r.ClockRebased = b.timeOrigin != ""
		r.Imported = true
	}
	i.data.Records = append(i.data.Records, r)
}

// legacyRequired reports whether n has required on a value struct. Without
// WithRequiredStructEnabled, go-playground skips that rule when it is first.
// The rules after dive apply to the elements or map values, except the rules
// between keys and endkeys, which apply to the map keys.
func legacyRequired(n capturedNode, tag string) bool {
	rules, elements := strings.Split(tag, ","), []string(nil)
	if i := slices.Index(rules, "dive"); i >= 0 {
		rules, elements = rules[:i], rules[i+1:]
	}
	if n.Kind == "struct" && slices.Contains(rules, "required") {
		return true
	}
	if len(elements) > 0 && elements[0] == "keys" {
		if i := slices.Index(elements, "endkeys"); i >= 0 {
			elements = elements[i+1:]
		}
	}
	elementTag := strings.Join(elements, ",")
	if (n.Kind == "ptr" || n.Kind == "pointer") && n.Element != nil && legacyRequired(*n.Element, "") {
		return true
	}
	return slices.ContainsFunc(n.Fields, func(f capturedField) bool { return legacyRequired(f.Value, f.Tag) }) ||
		slices.ContainsFunc(n.Elements, func(e capturedNode) bool { return legacyRequired(e, elementTag) }) ||
		slices.ContainsFunc(n.Entries, func(e capturedEntry) bool { return legacyRequired(e.Value, elementTag) })
}

func (i *importer) installScalar(r *record, b *captureBuilder) {
	key := r.Kind + "\x00" + r.VeloTag
	name, exists := i.models[key]
	if !exists {
		name = fmt.Sprintf("Rule%03d", len(i.models))
		definition := fmt.Sprintf("type %s struct { Value %s `json:\"value\" velo:%q`", name, r.Kind, r.VeloTag)
		if r.cross {
			definition += fmt.Sprintf("; Other %s `json:\"other\"`", r.Kind)
		}
		definition += " }\n"
		err := i.checkModel(name, b, definition)
		if err != nil {
			r.Reason = "Velo generation rejects this type or tag: " + err.Error()
			return
		}
		i.models[key] = name
		b.definitions = append(b.definitions, definition)
	}
	r.model = name
}

func (i *importer) checkModel(name string, b *captureBuilder, definition string) error {
	header := "package upstream\n"
	if i.needsTime || b.needsTime {
		header += "import \"time\"\n"
	}
	source := header + strings.Join(i.definitions, "\n") + strings.Join(b.definitions, "\n") + definition
	_, err := gen.GeneratePackage(map[string][]byte{"models.go": []byte(source)}, []string{name}, "github.com/happytoolin/velo", nil)
	return err
}
