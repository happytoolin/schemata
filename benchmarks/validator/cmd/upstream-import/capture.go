package main

import (
	"crypto/sha256"
	"encoding/hex"
	json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	}
	if r.Reason == "" && r.Struct && c.Method != "Struct" && c.Method != "StructCtx" {
		r.Reason = "partial, excluded, and filtered struct APIs need a separate Velo model"
	}
	b := &captureBuilder{base: len(i.models), types: map[string]string{}}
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
			key := strings.Join(b.definitions, "\n")
			_, err := gen.GenerateFiles(map[string][]byte{"models.go": []byte("package upstream\n" + b.header() + key)}, []string{name}, "github.com/happytoolin/velo")
			if err != nil {
				r.Reason = "Velo generation rejects this struct: " + err.Error()
			} else {
				i.models[key] = name
				i.definitions = append(i.definitions, b.definitions...)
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
		i.needsTime = i.needsTime || b.needsTime
		r.Maps = b.maps
		r.Times = b.times
		r.ClockRebased = b.timeOrigin != ""
		r.Imported = true
	}
	i.data.Records = append(i.data.Records, r)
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
		source := "package upstream\n" + b.header() + strings.Join(b.definitions, "\n") + definition
		_, err := gen.GenerateFiles(map[string][]byte{"models.go": []byte(source)}, []string{name}, "github.com/happytoolin/velo")
		if err != nil {
			r.Reason = "Velo generation rejects this type or tag: " + err.Error()
			return
		}
		i.models[key] = name
		i.definitions = append(i.definitions, b.definitions...)
		i.definitions = append(i.definitions, definition)
	}
	r.model = name
}

type captureBuilder struct {
	base        int
	types       map[string]string
	definitions []string
	needsTime   bool
	maps        bool
	times       bool
	timeOrigin  string
}

func (b *captureBuilder) render(n capturedNode) (value, error) {
	if n.Reason != "" {
		return value{}, fmt.Errorf("%s: %s", n.Type, n.Reason)
	}
	if n.Type == "time.Duration" {
		b.needsTime = true
		return value{"time.Duration", "time.Duration(" + n.Literal + ")"}, nil
	}
	if n.Kind == "time" && n.Type == "time.Time" {
		b.needsTime, b.times = true, true
		expr := n.Literal
		if b.timeOrigin != "" {
			expr = "replayTime(" + expr + "," + b.timeOrigin + ")"
		}
		return value{"time.Time", expr}, nil
	}
	switch n.Kind {
	case "string", "int", "int64", "float64", "bool":
		return value{n.Kind, n.Kind + "(" + n.Literal + ")"}, nil
	case "ptr", "pointer", "slice":
		if n.Element == nil {
			return value{}, fmt.Errorf("missing element type")
		}
		e, err := b.render(*n.Element)
		if err != nil {
			return value{}, err
		}
		kind := "*" + e.kind
		if n.Kind == "slice" {
			kind = "[]" + e.kind
		}
		if n.Nil {
			return value{kind, "(" + kind + ")(nil)"}, nil
		}
		if n.Kind != "slice" {
			return value{kind, "new(" + e.expr + ")"}, nil
		}
		var values []string
		for _, child := range n.Elements {
			v, err := b.render(child)
			if err != nil {
				return value{}, err
			}
			if v.kind != e.kind {
				return value{}, fmt.Errorf("heterogeneous slice")
			}
			values = append(values, v.expr)
		}
		return value{kind, kind + "{" + strings.Join(values, ",") + "}"}, nil
	case "struct":
		var fields, values []string
		for _, f := range n.Fields {
			if f.Embedded {
				return value{}, fmt.Errorf("embedded fields are not supported")
			}
			if f.Tag == "-" && !f.KeepType {
				fields = append(fields, f.Name+" any `velo:\"-\" validate:\"-\"`")
				continue
			}
			v, err := b.render(f.Value)
			if err != nil {
				return value{}, err
			}
			tag := ""
			if f.Tag != "" {
				tag, err = translate(f.Tag, false)
				if err != nil {
					return value{}, err
				}
			}
			jsonName, _, _ := strings.Cut(f.JSON, ",")
			if jsonName == "" {
				jsonName = f.Name
			}
			fields = append(fields, fmt.Sprintf("%s %s `json:%q validate:%q velo:%q`", f.Name, v.kind, jsonName, f.Tag, tag))
			values = append(values, f.Name+":"+v.expr)
		}
		key := strings.Join(fields, ";")
		name, exists := b.types[key]
		if !exists {
			name = "Captured" + strconv.Itoa(b.base) + "Nested" + strconv.Itoa(len(b.types))
			b.types[key] = name
			b.definitions = append(b.definitions, "type "+name+" struct {"+key+"}\n")
		}
		return value{name, name + "{" + strings.Join(values, ",") + "}"}, nil
	case "map":
		b.maps = true
		if n.Key == nil || n.Element == nil {
			return value{}, fmt.Errorf("missing map key or value type")
		}
		key, err := b.render(*n.Key)
		if err != nil {
			return value{}, err
		}
		element, err := b.render(*n.Element)
		if n.Element.Kind == "interface" && n.Element.Type == "interface {}" {
			element, err = value{"any", "nil"}, nil
		}
		if err != nil {
			return value{}, err
		}
		kind := "map[" + key.kind + "]" + element.kind
		if n.Nil {
			return value{kind, "(" + kind + ")(nil)"}, nil
		}
		var entries []string
		for _, entry := range n.Entries {
			k, err := b.render(entry.Key)
			if err != nil {
				return value{}, err
			}
			v, err := b.render(entry.Value)
			if err != nil {
				return value{}, err
			}
			if k.kind != key.kind || element.kind != "any" && v.kind != element.kind {
				return value{}, fmt.Errorf("map entries must preserve their declared key and value types")
			}
			entries = append(entries, k.expr+":"+v.expr)
		}
		return value{kind, kind + "{" + strings.Join(entries, ",") + "}"}, nil
	default:
		return value{}, fmt.Errorf("Velo does not support captured type %s", n.Type)
	}
}

func (b *captureBuilder) header() string {
	if b.needsTime {
		return "import \"time\"\n"
	}
	return ""
}
