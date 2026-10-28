package main

import (
	"crypto/sha256"
	"encoding/hex"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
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
	Named    bool            `json:"named"`
	// Ref marks the type of a struct that an enclosing value already records.
	Ref bool `json:"ref"`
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
	// Unexported marks an unexported field. go-playground checks it only
	// with WithPrivateFieldValidation.
	Unexported bool `json:"unexported"`
}
type capturedCall struct {
	TimeOrigin     string
	Function       string            `json:"function"`
	Line           int               `json:"line"`
	Sequence       int               `json:"sequence"`
	Path           string            `json:"path"`
	OriginTag      string            `json:"origin_tag"`
	Method         string            `json:"method"`
	Tag            string            `json:"tag"`
	Expected       bool              `json:"expected"`
	Reason         string            `json:"reason"`
	RequiredStruct bool              `json:"required_struct"`
	Private        bool              `json:"private"`
	Aliases        map[string]string `json:"aliases"`
	// Valuers are the types of the value that the test registers with
	// ValidateValuerType.
	Valuers []string      `json:"valuers"`
	Value   capturedNode  `json:"value"`
	Other   *capturedNode `json:"other"`
	Context *capturedNode `json:"context"`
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
		return errors.New("capture checksum mismatch")
	}
	manifest, err := os.ReadFile(filepath.Join(source, "manifest.json"))
	if err != nil {
		return err
	}
	if !checkHash(manifest, pin.SourceSHA256) {
		return errors.New("capture source pin changed; run upstream-capture")
	}
	for name, want := range pin.Recorder {
		data, err := os.ReadFile(filepath.Join(source, "..", "..", "cmd", "upstream-capture", name))
		if err != nil {
			return err
		}
		if !checkHash(data, want) {
			return errors.New("capture recorder changed; run upstream-capture")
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
		return errors.New("capture must come from a passing pinned upstream suite")
	}
	if err := stableSequences(captures.Calls); err != nil {
		return err
	}
	for _, c := range captures.Calls {
		c.TimeOrigin = captures.TimeOrigin
		i.addCaptured(c)
	}
	return nil
}

func (i *importer) addCaptured(c capturedCall) {
	// An expected panic is a programming error in go-playground, so Velo must
	// reject the same input when it generates the model.
	panicked := c.Reason == "upstream call expects a panic" || c.Reason == "field assertion needs original struct context or expects a panic"
	r, b, err := i.build(c, "Captured", panicked)
	switch {
	case err != nil && panicked:
		i.reject(&r, c, true, "go-playground panics on this input")
	case err != nil:
		if reason := contractReason(err); reason != "" {
			i.reject(&r, c, false, reason)
		}
	case panicked && r.Reason == "":
		r.Reason = "Velo accepts an input that panics in go-playground"
	case r.Reason == "":
		i.merge(b)
		r.Maps = b.maps
		r.Times = b.times
		r.ClockRebased = b.timeOrigin != ""
		r.Imported = true
	}
	if panicked && !r.Imported && !r.Rejected {
		r.Reason = c.Reason + ": " + r.Reason
	}
	if !r.Imported && !r.Rejected {
		r.NotApplicable = notApplicable(r.Reason)
	}
	i.data.Records = append(i.data.Records, r)
}

// merge adds the types, models, and definitions of an imported capture to
// the shared output.
func (i *importer) merge(b *captureBuilder) {
	if len(b.valuers) > 0 {
		if i.valuers == nil {
			i.valuers = map[string]bool{}
		}
		maps.Copy(i.valuers, b.valuers)
	}
	i.types = b.types
	maps.Copy(i.models, b.models)
	i.definitions = append(i.definitions, b.definitions...)
	i.needsTime = i.needsTime || b.needsTime
	if len(b.imports) > 0 {
		if i.imports == nil {
			i.imports = map[string]bool{}
		}
		maps.Copy(i.imports, b.imports)
	}
}

// reject records r as a check that Velo rejects the model at generation. It
// builds the model again with new type names, so the check does not depend
// on the names of later cases.
func (i *importer) reject(r *record, c capturedCall, panicked bool, reason string) {
	prefix := fmt.Sprintf("Rejected%d_", len(i.data.Records))
	again, b, err := i.build(c, prefix, panicked)
	if err == nil {
		r.Reason = "Velo generation rejects this input only with the shared type names"
		return
	}
	r.Rejected, r.Reason, r.VeloError = true, reason, err.Error()
	r.model, r.definitions, r.needsTime = again.model, valuerDirectives(b.valuers)+strings.Join(b.definitions, ""), b.needsTime
}

// stringOnlyRule matches the Velo error for a rule that accepts only
// strings. Its group is the rule name.
var stringOnlyRule = regexp.MustCompile(`(\w+) requires a string and no argument`)

// contractReason returns why Velo rejects an input that go-playground checks
// at runtime, if the rejection is part of the Velo contract.
func contractReason(err error) string {
	text := err.Error()
	if match := stringOnlyRule.FindStringSubmatch(text); len(match) == 2 &&
		!slices.Contains([]string{"boolean", "number", "numeric"}, match[1]) {
		return "go-playground checks the reflect.Value.String text of a value that is not a string; Velo accepts the rule only on strings"
	}
	for _, class := range []struct{ pattern, reason string }{
		{"is not a decimal", "go-playground compares the decimal text of an integer, so the alternative never matches; Velo rejects the alternative"},
		{"needs a compatible sibling field", "go-playground gives a fixed result for a missing field or a field of another kind; Velo needs a field of the same type"},
		{"needs a path to a field of the same kind", "go-playground gives a fixed result for a missing field or a field of another kind; Velo needs a field of the same type"},
		{"unknown conditional field", "go-playground treats a missing field as absent or failed; Velo rejects a reference to a missing field"},
		{"conditional boolean value must be true or false", "go-playground compares the bool text, so another value never matches; Velo rejects the value"},
		{"requires a string and a country with a postcode pattern", "go-playground fails every value for a country without a postcode pattern; Velo rejects the country"},
		{"json:- requires velo:-", `JSON never sets a json:"-" field, but go-playground checks it; Velo requires velo:"-" on it`},
		{"unsupported field type chan", "Velo models hold JSON data, so Velo rejects channel fields"},
		{"unsupported field type func", "Velo models hold JSON data, so Velo rejects function fields"},
		{"unsupported field type complex", "JSON has no complex numbers, so Velo rejects complex fields"},
		{"any supports only presence rules", "go-playground reads the dynamic type of an any value with reflection; Velo supports only presence rules on any"},
		{"a rule cannot refer to unexported field", "go-playground cannot read every unexported field; Velo rejects a rule that refers to one"},
		{"mimetype requires a string and image/*", "go-playground fails every file when the argument has no subtype; Velo accepts only image types that mimetype detects"},
		{"validateFn needs", "go-playground fails every value when the method is missing or does not return bool or error; Velo rejects the method"},
		{"elements require dive", "go-playground checks no element without dive; Velo requires dive when an element holds a struct with rules"},
		{"unsupported map key type", "JSON object keys are text; Velo rejects map keys that are not scalars"},
		{"unique needs struct elements that Go can compare", "go-playground panics when it hashes a struct element that Go cannot compare; Velo rejects the element type"},
		{"needs a field of the element struct", "go-playground panics on a missing field once an element exists; Velo rejects the field name"},
		{"needs a sibling field of the same unnamed type", "go-playground compares values of different types as distinct and panics for different kinds; Velo needs a sibling of the same unnamed type"},
	} {
		if strings.Contains(text, class.pattern) {
			return class.reason
		}
	}
	if regexp.MustCompile(`invalid rule "[^"]*=(\||")`).MatchString(text) {
		return "go-playground uses an empty argument as empty text; Velo rejects an empty argument"
	}
	return ""
}

// build converts a capture to a record and the definitions of its model.
// The error is not nil only when Velo generation rejects the model. prefix
// names new struct types. A panic case keeps its capture reason out of the
// build, so the model is still built.
func (i *importer) build(c capturedCall, prefix string, panicked bool) (record, *captureBuilder, error) {
	r := newRecord(c, panicked)
	types := maps.Clone(i.types)
	if types == nil {
		types = map[string]string{}
	}
	methods := i.captureMethods(&r, c)
	var port funcPort
	r.Reason, port = portedReason(c.Function, r.Reason)
	r.Funcs = port.name != ""
	b := &captureBuilder{types: types, models: map[string]string{}, methods: methods, prefix: prefix, private: c.Private,
		valuerTypes: c.Valuers, valuers: map[string]bool{}, port: port}
	if len(c.Aliases) > 0 && r.Reason == "" {
		r.Reason = aliasReason
	}
	if c.Context != nil {
		r.Context = true
		if tag, err := translate(r.Tag, false); err != nil {
			r.Reason = err.Error()
		} else {
			r.VeloTag = tag
		}
	}
	if r.Reason == "" {
		renderValue(&r, b, c, port)
	}
	if r.Reason == "" && r.cross {
		// A sibling of another type stays, so Velo can reject the rule.
		other, err := b.render(*c.Other)
		if err != nil {
			r.Reason = "sibling comparison needs a supported sibling type"
		} else {
			r.other = other
		}
	}
	if r.Reason != "" {
		return r, b, nil
	}
	if r.Struct || r.Context {
		err := i.installStruct(&r, b)
		return r, b, err
	}
	tag, err := translate(r.Tag, r.cross)
	if err != nil {
		// A tag that Velo cannot express is a result of the case, not a
		// failure of the import.
		r.Reason = err.Error()
		return r, b, nil //nolint:nilerr // The reason holds the error.
	}
	r.VeloTag = tag
	err = i.installScalar(&r, b)
	return r, b, err
}

// newRecord returns the record of a capture before its model is built. A
// panic case keeps its capture reason out of the record.
func newRecord(c capturedCall, panicked bool) record {
	r := record{ID: fmt.Sprintf("%s:%d:run-%d", c.Function, c.Line, c.Sequence), Function: c.Function, Line: c.Line,
		Tag: c.Tag, Expected: c.Expected, Reason: c.Reason, Source: "var", SourcePath: c.Path, SourceTag: c.OriginTag, RequiredStruct: c.RequiredStruct, Private: c.Private, Aliases: c.Aliases, Valuer: len(c.Valuers) > 0, cross: c.Other != nil}
	if panicked {
		r.Reason = ""
	}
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
	return r
}

// captureMethods returns the upstream methods for the model of a capture.
// A struct-level port clears the callback reason of r and adds the Velo
// form of the struct-level function. Each valuer type adds its valuer
// variant, or sets the reason of r when it has no Value method.
func (i *importer) captureMethods(r *record, c capturedCall) map[string]upstreamMethods {
	methods := i.methods
	if port, ok := structLevelPorts[fmt.Sprintf("%s:%d", c.Function, c.Line)]; ok && r.Reason == structCallbackReason {
		r.Reason = ""
		if port.function != "" {
			methods, r.StructLevel = withStructLevel(methods, pointerRoot(c.Value).Type, port), true
		}
	}
	for _, typ := range c.Valuers {
		if r.Reason == "" {
			methods, r.Reason = withValuer(methods, typ)
		}
	}
	return methods
}

// pointerRoot returns the value that n points to through every ptr level.
func pointerRoot(n capturedNode) capturedNode {
	for n.Kind == "ptr" && n.Element != nil {
		n = *n.Element
	}
	return n
}

// renderValue renders the checked value of a capture into r: the value of a
// Var call, or the struct of a context call. It also sets the contract of
// the comparison, and sets the reason of r when the value has no Velo form.
func renderValue(r *record, b *captureBuilder, c capturedCall, port funcPort) {
	n := c.Value
	if r.Context {
		n = *c.Context
	}
	if clockTimeNode(n, c.Tag) {
		origin, err := clockOrigin(c.TimeOrigin)
		if err != nil {
			r.Reason = "current-time capture needs a valid time origin"
		} else {
			b.timeOrigin = origin
		}
	}
	root := pointerRoot(n)
	if r.Struct && root.Kind == "struct" && len(root.Fields) == 0 {
		r.Reason = "empty struct has no transferable assertions"
	}
	r.Contract = captureContract(r, c, n)
	v, err := b.render(n)
	if err == nil && r.Funcs {
		err = b.addFunc(port)
	}
	if err != nil {
		r.Reason = err.Error()
		return
	}
	r.Kind, r.Value = v.kind, v.expr
}

// clockOrigin returns a Go expression for the RFC 3339 time origin of a
// capture.
func clockOrigin(text string) (string, error) {
	origin, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("time.Unix(%d,%d).UTC()", origin.Unix(), origin.Nanosecond()), nil
}

// captureContract returns the contract of the comparison for the checked
// value n of a capture, or "" when Velo compares with the captured call.
func captureContract(r *record, c capturedCall, n capturedNode) string {
	// Var skips the rules of a struct value and checks only its fields.
	// On a non-nil struct pointer, isdefault and validateFn can fail and
	// structonly and nostructlevel can skip the fields. On a value struct, required can
	// also fail, and omitempty and omitzero can skip the fields.
	// The case compares Velo with go-playground Struct on the model.
	target, skipped := n, []string{"isdefault", "required", "omitempty", "omitzero", "structonly", "nostructlevel", "validateFn"}
	for (target.Kind == "ptr" || target.Kind == "pointer") && !target.Nil && target.Element != nil {
		target, skipped = *target.Element, []string{"isdefault", "structonly", "nostructlevel", "validateFn"}
	}
	// A valuer is checked by the result of its Value method, as a scalar.
	if !r.Struct && !r.Context && target.Kind == "struct" && !slices.Contains(c.Valuers, target.Type) && slices.ContainsFunc(strings.Split(c.Tag, ","), func(rule string) bool {
		name, _, _ := strings.Cut(rule, "=")
		return slices.Contains(skipped, name)
	}) {
		return "var_struct"
	}
	// Without WithRequiredStructEnabled, go-playground skips required on
	// a value struct. The case compares Velo with the option enabled.
	if !c.RequiredStruct && legacyRequired(c.Value, c.Tag, c.Valuers) {
		return "legacy_required"
	}
	return ""
}

// installStruct makes the captured struct the model of r. A new model must
// pass Velo generation.
func (i *importer) installStruct(r *record, b *captureBuilder) error {
	name := strings.TrimPrefix(r.Kind, "*")
	r.model = name
	r.modelExpr = r.Value
	if !strings.HasPrefix(r.Kind, "*") {
		r.modelExpr = "new(" + r.Value + ")"
	}
	key := "struct:" + name
	if i.models[key] != "" {
		return nil
	}
	if err := i.checkModel(name, b, ""); err != nil {
		r.Reason = "Velo generation rejects this struct: " + err.Error()
		return err
	}
	b.models[key] = name
	return nil
}

// legacyRequired reports whether n has required on a value struct. Without
// WithRequiredStructEnabled, go-playground skips that rule when it is first.
// The rules after dive apply to the elements or map values, except the rules
// between keys and endkeys, which apply to the map keys. A struct of a
// valuer type is not a struct to go-playground, which checks the result of
// its Value method.
func legacyRequired(n capturedNode, tag string, valuers []string) bool {
	rules, elements := strings.Split(tag, ","), []string(nil)
	if i := slices.Index(rules, "dive"); i >= 0 {
		rules, elements = rules[:i], rules[i+1:]
	}
	if n.Kind == "struct" && !slices.Contains(valuers, n.Type) && slices.Contains(rules, "required") {
		return true
	}
	if len(elements) > 0 && elements[0] == "keys" {
		if i := slices.Index(elements, "endkeys"); i >= 0 {
			elements = elements[i+1:]
		}
	}
	elementTag := strings.Join(elements, ",")
	if (n.Kind == "ptr" || n.Kind == "pointer") && n.Element != nil && legacyRequired(*n.Element, "", valuers) {
		return true
	}
	return slices.ContainsFunc(n.Fields, func(f capturedField) bool { return legacyRequired(f.Value, f.Tag, valuers) }) ||
		slices.ContainsFunc(n.Elements, func(e capturedNode) bool { return legacyRequired(e, elementTag, valuers) }) ||
		slices.ContainsFunc(n.Entries, func(e capturedEntry) bool { return legacyRequired(e.Value, elementTag, valuers) })
}

func (i *importer) installScalar(r *record, b *captureBuilder) error {
	key := r.Kind + "\x00" + r.VeloTag
	if r.cross {
		key += "\x00" + r.other.kind
	}
	// The peer checks a var_struct case with Struct, so its model keeps the
	// original tag.
	validate := ""
	if r.Contract == "var_struct" {
		key += "\x00" + r.Tag
		validate = fmt.Sprintf(" validate:%q", r.Tag)
	}
	name := i.models[key]
	if name == "" {
		name = b.models[key]
	}
	if name == "" {
		name = fmt.Sprintf("Rule%03d", len(i.models))
		if b.prefix != "Captured" {
			name = b.prefix + "Rule"
		}
		definition := fmt.Sprintf("type %s struct { Value %s `json:\"value\" velo:%q%s`", name, r.Kind, r.VeloTag, validate)
		if r.cross {
			definition += fmt.Sprintf("; Other %s `json:\"other\"`", r.other.kind)
		}
		definition += " }\n"
		b.definitions = append(b.definitions, definition)
		if err := i.checkModel(name, b, ""); err != nil {
			r.Reason = "Velo generation rejects this type or tag: " + err.Error()
			r.model = name
			return err
		}
		b.models[key] = name
	}
	r.model = name
	return nil
}

func (i *importer) checkModel(name string, b *captureBuilder, definition string) error {
	var header strings.Builder
	header.WriteString("package upstream\n")
	if i.needsTime || b.needsTime {
		header.WriteString("import \"time\"\n")
	}
	// velogen reads the imports to check the signature of a struct-level
	// method.
	imports := maps.Clone(i.imports)
	if imports == nil {
		imports = map[string]bool{}
	}
	maps.Copy(imports, b.imports)
	for _, path := range slices.Sorted(maps.Keys(imports)) {
		fmt.Fprintf(&header, "import %q\n", path)
	}
	valuers := maps.Clone(i.valuers)
	if valuers == nil {
		valuers = map[string]bool{}
	}
	maps.Copy(valuers, b.valuers)
	source := header.String() + valuerDirectives(valuers) + strings.Join(i.definitions, "\n") + strings.Join(b.definitions, "\n") + definition
	_, err := gen.Generate(gen.Config{Sources: map[string][]byte{"models.go": []byte(source)}, Types: []string{name}, Runtime: "github.com/happytoolin/velo"})
	return err
}
