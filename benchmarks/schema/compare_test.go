package compare

import (
	"bytes"
	"cmp"
	"context"
	legacy "encoding/json" // Tekuri, kaptinlin, and GoJSONSchema use Number as their exact-number input type.
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	google "github.com/google/jsonschema-go/jsonschema"
	"github.com/happytoolin/schemata"
	kaptinlin "github.com/kaptinlin/jsonschema"
	qri "github.com/qri-io/jsonschema"
	tekuri "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	xeipuuv "github.com/xeipuuv/gojsonschema"
)

type workload struct {
	Name string `json:"name"`
	// AcceptOnly marks a workload with oneOf or anyOf schemas. The libraries
	// report the failures of their subschemas in different ways, so only the
	// acceptance of each body is compared and timed.
	AcceptOnly bool             `json:"acceptOnly"`
	Schema     jsontext.Value   `json:"schema"`
	Valid      []jsontext.Value `json:"valid"`
	Invalid    []jsontext.Value `json:"invalid"`
}

func corpus(tb testing.TB) []workload {
	tb.Helper()
	var all []workload
	for _, file := range []string{"../../testdata/schema-requests.json", "../../testdata/consumer-requests.json"} {
		data, err := os.ReadFile(file)
		if err != nil {
			tb.Fatal(err)
		}
		var rows []workload
		if err := json.Unmarshal(data, &rows); err != nil {
			tb.Fatal(err)
		}
		all = append(all, rows...)
	}
	return all
}

var exactNumbers = json.WithUnmarshalers(json.UnmarshalFromFunc(func(d *jsontext.Decoder, v *any) error {
	if d.PeekKind() != '0' {
		return errors.ErrUnsupported
	}
	raw, err := d.ReadValue()
	if err == nil {
		*v = legacy.Number(string(raw))
	}
	return err
}))

func decode(body []byte) (any, error) {
	var value any
	err := json.Unmarshal(body, &value, exactNumbers)
	return value, err
}

// Engines that collect complete issue lists. The other engines are timed
// for acceptance only: google/jsonschema-go stops at the first error, and
// qri-io/jsonschema reports a message without the keyword.
var (
	issueEngines  = []string{"Schemata", "Tekuri", "Kaptinlin", "GoJSONSchema"}
	acceptEngines = []string{"Schemata", "Tekuri", "Kaptinlin", "Google", "GoJSONSchema", "Qri"}
)

type engines struct {
	schemata  *schemata.Schema
	tekuri    *tekuri.Schema
	kaptinlin *kaptinlin.Schema
	google    *google.Resolved
	xeipuuv   *xeipuuv.Schema
	qri       *qri.Schema
}

func compile(tb testing.TB, raw []byte) engines {
	tb.Helper()
	v, err := schemata.Compile(raw)
	if err != nil {
		tb.Fatal(err)
	}
	value, err := decode(raw)
	if err != nil {
		tb.Fatal(err)
	}
	c := tekuri.NewCompiler()
	c.DefaultDraft(tekuri.Draft2020)
	if err := c.AddResource("https://bench.example/schema", value); err != nil {
		tb.Fatal(err)
	}
	t, err := c.Compile("https://bench.example/schema")
	if err != nil {
		tb.Fatal(err)
	}
	// These fixtures use only assertions shared with draft 7. $defs is an
	// addressable container; none of the shared fixtures has $ref siblings.
	loader := xeipuuv.NewSchemaLoader()
	loader.AutoDetect = false
	loader.Draft = xeipuuv.Draft7
	x, err := loader.Compile(xeipuuv.NewRawLoader(value))
	if err != nil {
		tb.Fatal(err)
	}
	k, err := kaptinlin.NewCompiler().Compile(raw)
	if err != nil {
		tb.Fatal(err)
	}
	var g google.Schema
	if err := json.Unmarshal(raw, &g); err != nil {
		tb.Fatal(err)
	}
	resolved, err := g.Resolve(nil)
	if err != nil {
		tb.Fatal(err)
	}
	q := new(qri.Schema)
	if err := json.Unmarshal(raw, q); err != nil {
		tb.Fatal(err)
	}
	return engines{schemata: v, tekuri: t, kaptinlin: k, google: resolved, xeipuuv: x, qri: q}
}

func child(path, name string) string {
	return path + "/" + strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}
func pointer(parts []string) string {
	path := ""
	for _, part := range parts {
		path = child(path, part)
	}
	return path
}
func sortIssues(dst []schemata.Issue) []schemata.Issue {
	slices.SortFunc(dst, func(a, b schemata.Issue) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), strings.Compare(a.Rule, b.Rule))
	})
	return dst
}

func tekuriIssues(dst []schemata.Issue, err error) []schemata.Issue {
	if err == nil {
		return dst
	}
	e, ok := errors.AsType[*tekuri.ValidationError](err)
	if !ok {
		panic(err)
	}
	if len(e.Causes) > 0 {
		for _, cause := range e.Causes {
			dst = tekuriIssues(dst, cause)
		}
		return dst
	}
	path := pointer(e.InstanceLocation)
	switch k := e.ErrorKind.(type) {
	case *kind.Required:
		for _, name := range k.Missing {
			dst = append(dst, schemata.Issue{Path: child(path, name), Rule: "required"})
		}
	case *kind.AdditionalProperties:
		for _, name := range k.Properties {
			dst = append(dst, schemata.Issue{Path: child(path, name), Rule: "additionalProperties"})
		}
	case *kind.FalseSchema:
		dst = append(dst, schemata.Issue{Path: path, Rule: "false"})
	default:
		keys := e.ErrorKind.KeywordPath()
		if len(keys) != 1 {
			panic("unhandled schema diagnostic")
		}
		dst = append(dst, schemata.Issue{Path: path, Rule: keys[0]})
	}
	return dst
}

// kaptinlinIssues walks the nested results. Each instance location is
// relative to the parent result. The required and additionalProperties
// errors give quoted names, which is enough for the plain fixture names.
// kaptinlin also validates null for a missing required property, so the
// result for that property repeats the required issue and is skipped.
func kaptinlinIssues(dst []schemata.Issue, r *kaptinlin.EvaluationResult, path string) []schemata.Issue {
	path += r.InstanceLocation
	start := len(dst)
	for keyword, e := range r.Errors {
		switch keyword {
		case "properties", "items", "$ref":
			// These summarize the nested results.
		case "required", "additionalProperties":
			names, ok := e.Params["property"].(string)
			if !ok {
				names = e.Params["properties"].(string)
			}
			for name := range strings.SplitSeq(names, ", ") {
				dst = append(dst, schemata.Issue{Path: child(path, strings.Trim(name, "'")), Rule: keyword})
			}
		case "schema":
			// The additionalProperties error above reports each name.
			if !strings.HasPrefix(r.EvaluationPath, "/additionalProperties/") {
				dst = append(dst, schemata.Issue{Path: path, Rule: "false"})
			}
		default:
			dst = append(dst, schemata.Issue{Path: path, Rule: keyword})
		}
	}
	for _, d := range r.Details {
		missing := schemata.Issue{Path: path + d.InstanceLocation, Rule: "required"}
		if !slices.Contains(dst[start:], missing) {
			dst = kaptinlinIssues(dst, d, path)
		}
	}
	return dst
}

var keywords = map[string]string{
	"invalid_type": "type", "enum": "enum", "false": "false", "required": "required", "additional_property_not_allowed": "additionalProperties",
	"number_gte": "minimum", "number_lte": "maximum", "number_gt": "exclusiveMinimum", "number_lt": "exclusiveMaximum",
	"string_gte": "minLength", "string_lte": "maxLength", "array_min_items": "minItems", "array_max_items": "maxItems",
	"array_min_properties": "minProperties", "array_max_properties": "maxProperties",
}

func xeipuuvIssues(dst []schemata.Issue, result *xeipuuv.Result) []schemata.Issue {
	for _, e := range result.Errors() {
		// Fixture field names never contain slash, tilde, or dot. gojsonschema's
		// public context API exposes a delimited string, not path segments.
		path := strings.TrimPrefix(e.Context().String("/"), "(root)")
		rule, ok := keywords[e.Type()]
		if !ok {
			panic("unhandled diagnostic: " + e.Type())
		}
		if rule == "required" || rule == "additionalProperties" {
			path = child(path, e.Details()["property"].(string))
		}
		dst = append(dst, schemata.Issue{Path: path, Rule: rule})
	}
	return dst
}

// result is the full result of one engine before the conversion to Schemata
// issues. A peer that cannot decode the body keeps the decode error.
type result struct {
	schemata  []schemata.Issue
	decode    error
	tekuri    error
	kaptinlin *kaptinlin.EvaluationResult
	xeipuuv   *xeipuuv.Result
}

// validate collects all issues of body with engine. Schemata checks the bytes.
// The other engines validate a strict decoded value.
func (e engines) validate(engine string, body []byte) result {
	if engine == "Schemata" {
		return result{schemata: e.schemata.ValidateAll(body)}
	}
	value, err := decode(body)
	if err != nil {
		return result{decode: err}
	}
	switch engine {
	case "Tekuri":
		return result{tekuri: e.tekuri.Validate(value)}
	case "Kaptinlin":
		return result{kaptinlin: e.kaptinlin.Validate(value)}
	}
	r, err := e.xeipuuv.Validate(xeipuuv.NewRawLoader(value))
	if err != nil {
		panic(err)
	}
	return result{xeipuuv: r}
}

// issues converts the result of engine for body to a sorted list of Schemata
// issues.
func (e engines) issues(engine string, body []byte) []schemata.Issue {
	r := e.validate(engine, body)
	if r.decode != nil {
		path := ""
		d := jsontext.NewDecoder(bytes.NewReader(body))
		for {
			_, err := d.ReadToken()
			if err == nil {
				continue
			}
			if syntax, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
				path = string(syntax.JSONPointer)
			}
			break
		}
		return []schemata.Issue{{Path: path, Rule: "json"}}
	}
	switch engine {
	case "Schemata":
		return sortIssues(r.schemata)
	case "Tekuri":
		return sortIssues(tekuriIssues(nil, r.tekuri))
	case "Kaptinlin":
		return sortIssues(kaptinlinIssues(nil, r.kaptinlin, ""))
	}
	return sortIssues(xeipuuvIssues(nil, r.xeipuuv))
}

// accepts reports only whether an engine accepts body. Schemata checks the
// bytes. The other engines validate a strict decoded value. google and qri
// get float64 numbers: google gives json.Number the string type, and qri
// does not read it.
func (e engines) accepts(engine string, body []byte) bool {
	switch engine {
	case "Schemata":
		return e.schemata.IsValid(body)
	case "Google", "Qri":
		var value any
		if json.Unmarshal(body, &value) != nil {
			return false
		}
		if engine == "Google" {
			return e.google.Validate(value) == nil
		}
		return e.qri.Validate(context.Background(), value).IsValid()
	}
	value, err := decode(body)
	if err != nil {
		return false
	}
	switch engine {
	case "Tekuri":
		return e.tekuri.Validate(value) == nil
	case "Kaptinlin":
		return e.kaptinlin.Validate(value).IsValid()
	}
	result, err := e.xeipuuv.Validate(xeipuuv.NewRawLoader(value))
	if err != nil {
		panic(err)
	}
	return result.Valid()
}

func TestEquivalentRequests(t *testing.T) {
	for _, w := range corpus(t) {
		t.Run(w.Name, func(t *testing.T) {
			e := compile(t, w.Schema)
			for i, body := range append(slices.Clone(w.Valid), w.Invalid...) {
				checkRequest(t, e, i, body, i < len(w.Valid), !w.AcceptOnly)
			}
		})
	}
}

// checkRequest checks that each engine accepts request i only when it is
// valid, and with issues, that each engine gives the Schemata issues.
func checkRequest(t *testing.T, e engines, i int, body []byte, valid, issues bool) {
	t.Helper()
	want := e.issues("Schemata", body)
	if (len(want) == 0) != valid {
		t.Fatal("fixture acceptance", i, want)
	}
	if issues {
		for _, engine := range issueEngines[1:] {
			if got := e.issues(engine, body); !slices.Equal(got, want) {
				t.Fatalf("%s/%d: got %v; want %v", engine, i, got, want)
			}
		}
	}
	for _, engine := range acceptEngines {
		if e.accepts(engine, body) != valid {
			t.Fatalf("%s/%d: acceptance", engine, i)
		}
	}
}

func TestExactNumbersAndStrictBoundary(t *testing.T) {
	e := compile(t, []byte(`{"type":"object","properties":{"n":{"type":"integer","minimum":9007199254740993}},"required":["n"],"additionalProperties":false}`))
	for _, body := range []string{`{"n":9007199254740993}`, `{"n":9007199254740992}`, `{"n":9007199254740993.0}`, `{"n":0.1}`, `{"n":1,"n":2}`, `{"n":1,"x":"\ud800"}`, `{"n":1} null`, "{\"n\":\"\xff\"}", `{"n":1,"x":[1,]}`, `{}`} {
		want := e.issues("Schemata", []byte(body))
		for _, engine := range []string{"Tekuri", "GoJSONSchema"} {
			if got := e.issues(engine, []byte(body)); !slices.Equal(got, want) {
				t.Fatalf("%s %s: got %v; want %v", engine, body, got, want)
			}
		}
		// kaptinlin also reports minimum for 0.1, so compare its acceptance.
		if e.accepts("Kaptinlin", []byte(body)) != (len(want) == 0) {
			t.Fatalf("Kaptinlin %s: acceptance", body)
		}
	}
}

// Fuzz acceptance on arbitrary JSON. Full diagnostic comparison is tested on
// the shared corpus: validators differ in enum/type error suppression.
func FuzzEquivalentRequests(f *testing.F) {
	w := corpus(f)[0]
	e := compile(f, w.Schema)
	for _, body := range append(slices.Clone(w.Valid), w.Invalid...) {
		f.Add([]byte(body))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > 4096 {
			t.Skip()
		}
		value, err := decode(body)
		// External libraries materialize large powers for numeric comparisons.
		// Keep arbitrary exponent attacks outside this differential fuzz run.
		if !boundedNumbers(value) {
			t.Skip()
		}
		want := e.schemata.IsValid(body)
		if err != nil {
			if want {
				t.Fatal("strict decode mismatch")
			}
			return
		}
		if got := e.tekuri.Validate(value) == nil; got != want {
			t.Fatal("Tekuri acceptance", string(body))
		}
		result, err := e.xeipuuv.Validate(xeipuuv.NewRawLoader(value))
		if err != nil || result.Valid() != want {
			t.Fatal("GoJSONSchema acceptance", string(body), err)
		}
	})
}

func boundedNumbers(value any) bool {
	switch value := value.(type) {
	case legacy.Number:
		text := string(value)
		if len(text) > 128 {
			return false
		}
		if i := strings.IndexAny(text, "eE"); i >= 0 {
			exponent, err := strconv.Atoi(text[i+1:])
			return err == nil && exponent >= -100 && exponent <= 100
		}
	case []any:
		for _, v := range value {
			if !boundedNumbers(v) {
				return false
			}
		}
	case map[string]any:
		for _, v := range value {
			if !boundedNumbers(v) {
				return false
			}
		}
	}
	return true
}

var (
	sink         result
	sinkAccepted bool
)

// requests returns 16 request bodies. A mixed state has one invalid body
// in four.
func requests(w workload, state string) [][]byte {
	raw := make([][]byte, 16)
	for i := range raw {
		raw[i] = w.Valid[i%len(w.Valid)]
		if state == "invalid" {
			raw[i] = w.Invalid[i%len(w.Invalid)]
		}
		if state == "mixed" && i%4 == 0 {
			raw[i] = w.Invalid[(i/4)%len(w.Invalid)]
		}
	}
	return raw
}

func BenchmarkSchemaLibraries(b *testing.B) {
	for _, w := range corpus(b) {
		if w.AcceptOnly {
			continue
		}
		e := compile(b, w.Schema)
		for _, state := range []string{"valid", "invalid", "mixed"} {
			raw := requests(w, state)
			checkIssues(b, e, raw)
			for _, engine := range issueEngines {
				b.Run(w.Name+"/"+state+"/"+engine+"/DecodeAllIssues", func(b *testing.B) {
					i := 0
					b.ReportAllocs()
					for b.Loop() {
						sink = e.validate(engine, raw[i&15])
						i++
					}
				})
			}
		}
	}
}

// checkIssues checks that each engine gives the Schemata issues for each body.
// The conversion to Schemata issues and the sort are not timed.
func checkIssues(b *testing.B, e engines, raw [][]byte) {
	b.Helper()
	for _, body := range raw {
		want := e.issues("Schemata", body)
		for _, engine := range issueEngines[1:] {
			if got := e.issues(engine, body); !slices.Equal(got, want) {
				b.Fatal("diagnostic mismatch", got, want)
			}
		}
	}
}

func BenchmarkSchemaAcceptance(b *testing.B) {
	for _, w := range corpus(b) {
		e := compile(b, w.Schema)
		for _, state := range []string{"valid", "invalid", "mixed"} {
			raw := requests(w, state)
			for _, engine := range acceptEngines {
				for _, body := range raw {
					if e.accepts(engine, body) != e.schemata.IsValid(body) {
						b.Fatal("acceptance mismatch", engine, string(body))
					}
				}
				b.Run(w.Name+"/"+state+"/"+engine+"/Accept", func(b *testing.B) {
					i := 0
					b.ReportAllocs()
					for b.Loop() {
						sinkAccepted = e.accepts(engine, raw[i&15])
						i++
					}
				})
			}
		}
	}
}

func TestReferenceSemanticsWithTekuri(t *testing.T) {
	for _, tc := range []struct {
		schema string
		bodies []string
	}{
		{`{"$defs":{"n":{"minimum":2}},"$ref":"#/$defs/n","maximum":3}`, []string{`1`, `2`, `3`, `4`}},
		{`{"$defs":{"a":{"properties":{"a":true},"additionalProperties":false}},"$ref":"#/$defs/a","properties":{"b":true}}`, []string{`{}`, `{"a":1}`, `{"b":1}`, `{"a":1,"b":1}`}},
		{`{"type":"object","properties":{"n":{"type":"integer"},"child":{"$ref":"#","maxProperties":2}},"required":["n"]}`, []string{`{"n":1}`, `{"n":1,"child":{"n":2}}`, `{"n":1,"child":{"n":"bad"}}`, `{"child":{}}`}},
		{`{"$defs":{"a/b~ c":{"type":"string","minLength":2}},"$ref":"#/$defs/a~1b~0%20c"}`, []string{`"ok"`, `"x"`, `1`}},
	} {
		e := compile(t, []byte(tc.schema))
		for _, body := range tc.bodies {
			want := e.issues("Schemata", []byte(body))
			if got := e.issues("Tekuri", []byte(body)); !slices.Equal(got, want) {
				t.Fatalf("schema %s body %s: got %v want %v", tc.schema, body, got, want)
			}
		}
	}
}
