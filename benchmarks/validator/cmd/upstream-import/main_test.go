package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestTagTranslation(t *testing.T) {
	for _, test := range []struct {
		tag, want string
		cross     bool
	}{
		{"hexadecimal", "hexadecimal", false},
		{"oneof='red green' blue", "oneof=red green|blue", false},
		// go-playground removes every quote, also an unmatched one.
		{"noneof='red green' blue'", "noneof=red green|blue", false},
		{"oneofci='unterminated", "oneofci=unterminated", false},
		{"datetime=2006-01-02", "datetime=2006-01-02", false},
		{"eqfield", "eqfield=Other", true},
		{"omitempty,gtcsfield", "omitempty,gtcsfield=Other", true},
		{"required", "required", true},
		{"fieldexcludes", "fieldexcludes=Other", true},
		{"excludesall=0x7C", "excludesall=0x7C", false},
		{"contains=0x2C", "contains=0x2C", false},
		{"oneof=a0x7Cb c", "oneof=a0x7Cb|c", false},
		{"rgb|rgba,len=3|eq=5", "rgb|rgba,len=3|eq=5", false},
	} {
		got, err := translate(test.tag, test.cross)
		if err != nil || got != test.want {
			t.Fatalf("%s: %s, %v", test.tag, got, err)
		}
	}
	for _, tag := range []string{"datetime", "oneof='a|b' c", "oneof=''", "rgb|oneof=a b"} {
		if _, err := translate(tag, false); err == nil {
			t.Fatalf("untransferable tag %s", tag)
		}
	}
	if _, err := translate("eqfield=Inner", true); err == nil {
		t.Fatal("dynamic sibling path transferred")
	}
}

func TestPinnedImportReproduces(t *testing.T) {
	source := "../../testdata/upstream"
	if err := run(source, "../../upstream", true); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	manifest = []byte(strings.Replace(string(manifest), `"module_sum": "h1:`, `"module_sum": "h1:changed`, 1))
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("changed upstream pin accepted: %v", err)
	}
}

func TestCapturedModels(t *testing.T) {
	cases := []capturedCall{
		{Function: "Fixture", Line: 10, Sequence: 1, Method: "Var", Tag: "alpha", Expected: true, Value: capturedNode{Kind: "string", Literal: `"abc"`}},
		{Function: "Fixture", Line: 11, Sequence: 1, Method: "Field", Path: "/Age", Tag: "required", Value: capturedNode{Kind: "ptr", Nil: true, Element: &capturedNode{Kind: "int", Literal: "0"}}},
		{Function: "Fixture", Line: 12, Sequence: 1, Method: "Struct", Value: capturedNode{Kind: "struct", Fields: []capturedField{{Name: "Age", Tag: "min=1", Value: capturedNode{Kind: "int", Literal: "0"}}}}},
		{Function: "Fixture", Line: 13, Sequence: 1, Method: "Var", Tag: "max=300", Expected: true, Value: capturedNode{Kind: "uint8", Literal: "255"}},
	}
	i := &importer{models: map[string]string{}}
	for _, c := range cases {
		i.addCaptured(c)
	}
	for _, r := range i.data.Records {
		if !r.Imported || r.Line == 0 {
			t.Fatalf("case not transferred: %#v", r)
		}
	}
	if i.data.Records[1].Value != "(*int)(nil)" || !i.data.Records[2].Struct {
		t.Fatal(i.data.Records)
	}
}

func TestCapturedNamedAndUnexported(t *testing.T) {
	i := &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Function: "Fixture", Line: 1, Sequence: 1, Method: "Var", Tag: "json", Expected: true,
		Value: capturedNode{Kind: "slice", Type: "jsontext.Value", Named: true, Element: &capturedNode{Kind: "uint8", Literal: "0"},
			Elements: []capturedNode{{Kind: "uint8", Literal: "49"}}}})
	i.addCaptured(capturedCall{Function: "Fixture", Line: 2, Sequence: 1, Method: "Struct", Expected: false,
		Value: capturedNode{Kind: "struct", Fields: []capturedField{{Name: "hidden", Tag: "required", Unexported: true, Value: capturedNode{Kind: "string", Literal: `""`}}}}})
	// With WithPrivateFieldValidation, the field keeps its rules.
	i.addCaptured(capturedCall{Function: "Fixture", Line: 3, Sequence: 1, Method: "Struct", Expected: false, Private: true,
		Value: capturedNode{Kind: "struct", Fields: []capturedField{{Name: "secret", Tag: "required", Unexported: true, Value: capturedNode{Kind: "string", Literal: `""`}}}}})
	definitions := strings.Join(i.definitions, "")
	if r := i.data.Records[0]; !r.Imported || !strings.HasPrefix(r.Value, r.Kind+"([]uint8{") || !strings.Contains(definitions, "type "+r.Kind+" []uint8") {
		t.Fatalf("named type: %#v\n%s", r, definitions)
	}
	if r := i.data.Records[1]; !r.Imported || !strings.Contains(definitions, "hidden string `validate:\"required\" velo:\"-\"`") {
		t.Fatalf("unexported field: %#v\n%s", r, definitions)
	}
	if r := i.data.Records[2]; !r.Imported || !r.Private || !strings.Contains(definitions, "secret string `validate:\"required\" velo:\"required\"`") {
		t.Fatalf("private field: %#v\n%s", r, definitions)
	}
}

func TestCapturedExclusions(t *testing.T) {
	for _, c := range []capturedCall{
		{Method: "Var", Tag: "required", Value: capturedNode{Kind: "complex128", Type: "complex128", Literal: "1"}},
		{Method: "Var", Tag: "omitempty,future_rule", Value: capturedNode{Kind: "string", Literal: `""`}},
		{Method: "Var", Tag: "datetime|rgb", Value: capturedNode{Kind: "string", Literal: `"ff"`}},
		{Method: "StructPartial", Value: capturedNode{Kind: "struct"}},
		{Method: "Struct", Value: capturedNode{Kind: "struct", Fields: []capturedField{{Name: "Value", Tag: "future_rule", Value: capturedNode{Kind: "int", Literal: "1"}}}}},
	} {
		i := &importer{models: map[string]string{}}
		i.addCaptured(c)
		r := i.data.Records[0]
		if r.Imported || r.Reason == "" || len(i.definitions) > 0 {
			t.Fatalf("assertion was skipped: %#v", r)
		}
	}
}

func TestCaptureChecksum(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../testdata")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "captures.json"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(filepath.Join(dir, "upstream"), t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "capture checksum mismatch") {
		t.Fatalf("changed capture accepted: %v", err)
	}
}

func TestCapturedConditionalContext(t *testing.T) {
	context := capturedNode{Kind: "struct", Fields: []capturedField{
		{Name: "Mode", Tag: "-", KeepType: true, Value: capturedNode{Kind: "string", Literal: `"active user"`}},
		{Name: "Value", JSON: "value", Tag: "required_if=Mode 'active user'", Value: capturedNode{Kind: "string", Literal: `""`}},
	}}
	i := &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Field", Tag: "required_if=Mode 'active user'", Context: &context})
	r := i.data.Records[0]
	if !r.Imported || !r.Context || r.Struct || r.Source != "field" || r.VeloTag != r.Tag {
		t.Fatalf("conditional projection metadata: %#v", r)
	}
	if source := strings.Join(i.definitions, "\n"); !strings.Contains(source, `Mode string`) || !strings.Contains(source, `velo:"-"`) {
		t.Fatalf("lost typed sibling: %s", source)
	}
	context.Fields[1].Tag = "required_if=Missing active"
	i = &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Rule", Tag: context.Fields[1].Tag, Context: &context})
	if r := i.data.Records[0]; r.Imported || !r.Rejected || !strings.Contains(r.VeloError, "unknown conditional field") {
		t.Fatalf("missing context accepted: %#v", r)
	}
}

func TestCapturedStructDefault(t *testing.T) {
	value := capturedNode{Kind: "struct", Type: "Inner", Fields: []capturedField{
		{Name: "Text", JSON: "text", Tag: "isdefault", Value: capturedNode{Kind: "string", Literal: `""`}},
	}}
	// go-playground Var skips these rules, so the cases compare Velo with
	// go-playground Struct on the model.
	for _, n := range []capturedNode{value, {Kind: "ptr", Element: &value}} {
		i := &importer{models: map[string]string{}}
		i.addCaptured(capturedCall{Method: "Field", Tag: "isdefault", Value: n})
		if r := i.data.Records[0]; !r.Imported || r.Contract != "var_struct" || !strings.Contains(i.definitions[len(i.definitions)-1], `validate:"isdefault"`) {
			t.Fatalf("struct isdefault projection has no contract: %#v", r)
		}
	}
	// Var runs the rules of a nil pointer, so the projection stays.
	i := &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Field", Tag: "isdefault", Value: capturedNode{Kind: "ptr", Nil: true, Element: &value}})
	if r := i.data.Records[0]; !r.Imported {
		t.Fatalf("nil pointer projection rejected: %#v", r)
	}
	i = &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Field", Tag: "required", Value: capturedNode{Kind: "ptr", Element: &value}})
	if r := i.data.Records[0]; !r.Imported {
		t.Fatalf("required struct projection rejected: %#v", r)
	}
	// Var does not check required on a zero value struct, but Velo does.
	i = &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Field", Tag: "required", RequiredStruct: true, Value: value})
	if r := i.data.Records[0]; !r.Imported || r.Contract != "var_struct" {
		t.Fatalf("required value struct projection has no contract: %#v", r)
	}
	// Without WithRequiredStructEnabled, Struct skips required on a value struct.
	outer := capturedNode{Kind: "struct", Fields: []capturedField{{Name: "Inner", Tag: "required", Value: value}}}
	i = &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Struct", Value: outer})
	if r := i.data.Records[0]; !r.Imported || r.Contract != "legacy_required" {
		t.Fatalf("legacy required struct has no contract: %#v", r)
	}
}

func TestCapturedRejections(t *testing.T) {
	text := capturedNode{Kind: "string", Literal: `"abc"`}
	number := capturedNode{Kind: "int", Literal: "1"}
	for _, test := range []struct {
		call   capturedCall
		reason string
	}{
		{capturedCall{Method: "Var", Tag: "len=a", Reason: "upstream call expects a panic", Value: text}, "panics"},
		{capturedCall{Method: "Var", Tag: "alpha", Value: number}, "reflect.Value.String"},
		{capturedCall{Method: "Var", Tag: "oneof=red green", Value: number}, "decimal text"},
		{capturedCall{Method: "VarWithValue", Tag: "gtfield", Value: number, Other: &text}, "another kind"},
	} {
		i := &importer{models: map[string]string{}}
		i.addCaptured(test.call)
		r := i.data.Records[0]
		if r.Imported || !r.Rejected || !strings.Contains(r.Reason, test.reason) || r.VeloError == "" {
			t.Fatalf("%s: not a rejection: %#v", test.call.Tag, r)
		}
		// The check builds its own model, so it adds no shared definition.
		if len(i.definitions) > 0 || len(i.models) > 0 || !strings.Contains(r.definitions, "type "+r.model+" ") {
			t.Fatalf("%s: rejection changed shared models: %#v", test.call.Tag, r)
		}
	}
	// A rejection that is not a Velo contract stays excluded.
	i := &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Var", Tag: "future_rule", Value: text})
	if r := i.data.Records[0]; r.Imported || r.Rejected {
		t.Fatalf("missing feature counted as a contract: %#v", r)
	}
	// Velo must not accept an input that panics in go-playground.
	i = &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Var", Tag: "alpha", Reason: "upstream call expects a panic", Value: text})
	if r := i.data.Records[0]; r.Imported || r.Rejected || !strings.Contains(r.Reason, "Velo accepts") {
		t.Fatalf("accepted panic input was not reported: %#v", r)
	}
}

func TestCapturedLegacyRequired(t *testing.T) {
	inner := capturedNode{Kind: "struct", Type: "Inner", Fields: []capturedField{{Name: "Text", JSON: "text", Value: capturedNode{Kind: "string", Literal: `""`}}}}
	for _, test := range []struct {
		tag     string
		value   capturedNode
		blocked bool
	}{
		{"required", inner, true},
		{"dive,required", capturedNode{Kind: "slice", Type: "[]Inner", Elements: []capturedNode{inner}}, true},
		{"dive,keys,required,endkeys", capturedNode{Kind: "map", Entries: []capturedEntry{{Key: capturedNode{Kind: "string", Literal: `"k"`}, Value: inner}}}, false},
		{"required", capturedNode{Kind: "ptr", Element: &inner}, false},
	} {
		outer := capturedNode{Kind: "struct", Type: "Outer", Fields: []capturedField{{Name: "Value", JSON: "value", Tag: test.tag, Value: test.value}}}
		if got := legacyRequired(outer, "", nil); got != test.blocked {
			t.Errorf("%s: legacyRequired=%v", test.tag, got)
		}
	}
}

func TestCapturedMapStorage(t *testing.T) {
	key := capturedNode{Kind: "string", Literal: `""`}
	element := capturedNode{Kind: "interface", Type: "interface {}", Nil: true}
	node := capturedNode{Kind: "map", Key: &key, Element: &element, Entries: []capturedEntry{
		{Key: capturedNode{Kind: "string", Literal: `"text"`}, Value: capturedNode{Kind: "string", Literal: `"value"`}},
		{Key: capturedNode{Kind: "string", Literal: `"number"`}, Value: capturedNode{Kind: "int", Literal: "1"}},
	}}
	i := &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Var", Tag: "required,min=1", Value: node})
	if r := i.data.Records[0]; !r.Imported || !r.Maps || r.Kind != "map[string]any" {
		t.Fatalf("opaque map storage lost types: %#v", r)
	}
	for tag, imported := range map[string]bool{"dive,required": true, "unique": true, "dive,min=1": false, "dive,omitzero": false} {
		i = &importer{models: map[string]string{}}
		i.addCaptured(capturedCall{Method: "Var", Tag: tag, Value: node})
		if r := i.data.Records[0]; r.Imported != imported || !imported && r.Reason == "" {
			t.Fatalf("dynamic assertion %s: %#v", tag, r)
		}
	}
	for _, value := range []capturedNode{
		{Kind: "interface", Type: "error", Nil: true, Reason: "nil interface"},
		{Kind: "interface", Type: "interface {}"},
	} {
		if _, err := (&captureBuilder{types: map[string]string{}}).render(value); err == nil {
			t.Fatalf("unsupported interface value accepted: %#v", value)
		}
	}
	element = capturedNode{Kind: "int", Literal: "0"}
	if _, err := (&captureBuilder{types: map[string]string{}}).render(node); err == nil {
		t.Fatal("typed map accepted a value of a different type")
	}
	element = capturedNode{Kind: "struct", Type: "Empty"}
	node.Entries = []capturedEntry{{Key: capturedNode{Kind: "string", Literal: `"key"`}, Value: element}}
	i = &importer{models: map[string]string{}}
	i.addCaptured(capturedCall{Method: "Var", Tag: "dive,keys,required,endkeys", Value: node})
	if r := i.data.Records[0]; !r.Imported {
		t.Fatalf("empty struct map value rejected: %#v", r)
	}
}

func TestSharedCapturedTypes(t *testing.T) {
	child := func(tag, literal string) capturedNode {
		return capturedNode{Kind: "struct", Fields: []capturedField{{Name: "Value", Tag: tag, Value: capturedNode{Kind: "int", Literal: literal}}}}
	}
	call := func(node capturedNode) capturedCall {
		return capturedCall{Method: "Struct", Value: capturedNode{Kind: "struct", Fields: []capturedField{{Name: "Child", Value: node}}}}
	}
	i := &importer{models: map[string]string{}}
	i.addCaptured(call(child("min=1", "1")))
	i.addCaptured(call(child("min=1", "2")))
	if len(i.definitions) != 2 || !i.data.Records[0].Imported || !i.data.Records[1].Imported {
		t.Fatalf("nested model was not shared: %v", i.data.Records)
	}
	if i.data.Records[0].model != i.data.Records[1].model || i.data.Records[0].modelExpr == i.data.Records[1].modelExpr {
		t.Fatal("sharing must preserve each input value")
	}
	i.addCaptured(call(child("min=2", "2")))
	if len(i.definitions) != 4 || i.data.Records[2].model == i.data.Records[0].model {
		t.Fatal("models with different assertions must remain distinct")
	}
	i.addCaptured(call(child("future_rule", "0")))
	if i.data.Records[3].Imported || len(i.definitions) != 4 || len(i.types) != 4 {
		t.Fatal("a rejected model changed the shared type cache")
	}
	i.addCaptured(call(child("min=1", "3")))
	if !i.data.Records[4].Imported || len(i.definitions) != 4 {
		t.Fatal("a rejected model affected a later valid input")
	}
}

// TestCapturedAliases checks that a capture with a go-playground alias is
// not applicable, because Velo has no aliases.
func TestCapturedAliases(t *testing.T) {
	i := &importer{models: map[string]string{}, data: inventory{Rules: []string{"hostname", "hostname_rfc1123", "numeric"}}}
	value := capturedNode{Kind: "string", Type: "string", Literal: `"1"`}
	for line, aliases := range []map[string]string{{"customnum": "numeric"}, {"hostname": "hostname_rfc1123"}} {
		i.addCaptured(capturedCall{Function: "Fixture", Line: line + 1, Sequence: 1, Method: "Var", Tag: "customnum", Expected: true,
			Aliases: aliases, Value: value})
	}
	for _, r := range i.data.Records {
		if r.Imported || r.Reason != aliasReason || !strings.Contains(r.NotApplicable, "Velo has no aliases") || len(r.Aliases) != 1 {
			t.Fatalf("alias: %#v", r)
		}
	}
}

func TestCapturedStructLevel(t *testing.T) {
	i := &importer{models: map[string]string{}}
	value := capturedNode{Kind: "struct", Type: "validator.TestStruct", Fields: []capturedField{
		{Name: "String", JSON: "StringVal", Tag: "required", Value: capturedNode{Kind: "string", Type: "string", Literal: `"good value"`}},
	}}
	for _, line := range []int{672, 679, 1} {
		i.addCaptured(capturedCall{Function: "TestStructLevelValidations", Line: line, Sequence: 1, Method: "Struct", Reason: structCallbackReason, Value: value})
	}
	// Each struct-level function gets its own local type.
	first, second := i.data.Records[0], i.data.Records[1]
	if !first.Imported || !second.Imported || !first.StructLevel || first.model == second.model {
		t.Fatalf("ported calls: %#v %#v", first, second)
	}
	source := strings.Join(i.definitions, "\n")
	if strings.Count(source, "AppendStructIssues") != 2 || !i.imports[veloImport] {
		t.Fatalf("ported methods: %s", source)
	}
	if r := i.data.Records[2]; r.Imported || r.Reason != structCallbackReason {
		t.Fatalf("call without a port: %#v", r)
	}
}

func TestCapturedFuncs(t *testing.T) {
	i := &importer{models: map[string]string{}}
	basket := capturedNode{Kind: "struct", Type: "validator.veggyBasket", Fields: []capturedField{
		{Name: "Root", Value: capturedNode{Kind: "string", Type: "string", Literal: `"potato"`}},
	}}
	pointer := capturedNode{Kind: "ptr", Type: "*validator.veggyBasket", Element: &basket}
	for line, field := range []capturedNode{basket, pointer} {
		value := capturedNode{Kind: "struct", Type: "validator.topLevel" + strconv.Itoa(line), Fields: []capturedField{{Name: "VeggyBasket", Tag: "veggy", Value: field}}}
		i.addCaptured(capturedCall{Function: "TestNestedStructValidation", Line: line + 1, Sequence: 1, Method: "Struct", Expected: true, Reason: registrationReason, Value: value})
	}
	nilValue := capturedNode{Kind: "struct", Type: "validator.TestStruct", Fields: []capturedField{
		{Name: "Test", Tag: "nil", Value: capturedNode{Kind: "ptr", Type: "*string", Nil: true, Element: &capturedNode{Kind: "string", Type: "string", Literal: `""`}}},
	}}
	i.addCaptured(capturedCall{Function: "TestAbilityToValidateNils", Line: 3, Sequence: 1, Method: "Struct", Expected: true, Reason: registrationReason, Value: nilValue})
	for _, r := range i.data.Records {
		if !r.Imported || !r.Funcs {
			t.Fatalf("ported call: %#v", r)
		}
	}
	// Both captures share one function, and the tags call it.
	source := strings.Join(i.definitions, "\n")
	for _, want := range []string{"`json:\"VeggyBasket\" validate:\"veggy\" velo:\"func=veggy\"`", "`json:\"Test\" validate:\"isNil\" velo:\"func=isNil\"`", "func isNil(v *string) bool"} {
		if !strings.Contains(source, want) {
			t.Errorf("missing %s in %s", want, source)
		}
	}
	if strings.Count(source, "func veggy(v Captured") != 1 {
		t.Fatalf("ported function: %s", source)
	}
	if got := funcsSource(i.types); !strings.Contains(got, `map[string]any{"isNil": isNil, "veggy": veggy}`) {
		t.Fatalf("Funcs: %s", got)
	}

	// Other registrations are not applicable, or stay without a port.
	i = &importer{models: map[string]string{}}
	value := capturedNode{Kind: "string", Type: "string", Literal: `"1"`}
	for _, c := range []capturedCall{
		{Function: "TestGetTag", Reason: registrationReason},
		{Function: "TestSQLValueValidation", Reason: structCallbackReason},
		{Function: "Fixture", Reason: registrationReason},
	} {
		c.Line, c.Sequence, c.Method, c.Tag, c.Value = 1, 1, "Var", "required", value
		i.addCaptured(c)
	}
	if r := i.data.Records[0]; r.Imported || r.Reason != metadataReason || !strings.Contains(r.NotApplicable, "only the value") {
		t.Fatalf("metadata: %#v", r)
	}
	if r := i.data.Records[1]; r.Imported || r.Reason != customTypeReason || !strings.Contains(r.NotApplicable, "RegisterCustomTypeFunc") {
		t.Fatalf("custom type: %#v", r)
	}
	if r := i.data.Records[2]; r.Imported || r.Reason != registrationReason || r.NotApplicable != "" {
		t.Fatalf("registration: %#v", r)
	}
}

func TestCapturedValuer(t *testing.T) {
	i := &importer{models: map[string]string{}, methods: map[string]upstreamMethods{
		"validator.valuer": {source: "func (v VeloMethodReceiver) Value() (driver.Value, error) { return v.Name, nil }\n", imports: []string{"database/sql/driver"}},
	}}
	value := capturedNode{Kind: "struct", Type: "validator.valuer", Fields: []capturedField{
		{Name: "Name", Value: capturedNode{Kind: "string", Type: "string", Literal: `""`}},
	}}
	// A valuer is checked by its Value result, so required on it is neither
	// a var_struct nor a legacy_required case.
	i.addCaptured(capturedCall{Function: "TestSQLValueValidation", Line: 1, Sequence: 1, Method: "Var", Tag: "required", Valuers: []string{"validator.valuer"}, Value: value})
	i.addCaptured(capturedCall{Function: "TestSQLValueValidation", Line: 2, Sequence: 1, Method: "Var", Tag: "required", Valuers: []string{"validator.other"}, Value: value})
	// Without ValidateValuerType, the same upstream type gets another local type.
	i.addCaptured(capturedCall{Function: "Fixture", Line: 3, Sequence: 1, Method: "Var", Tag: "required", RequiredStruct: true, Value: value})
	valuer, plain := i.data.Records[0], i.data.Records[2]
	if !valuer.Imported || !valuer.Valuer || valuer.Contract != "" {
		t.Fatalf("valuer call: %#v", valuer)
	}
	if directives := valuerDirectives(i.valuers); directives != "//velo:valuer "+valuer.Kind+"\n" || !i.imports["database/sql/driver"] {
		t.Fatalf("valuer directives: %q %v", directives, i.imports)
	}
	if r := i.data.Records[1]; r.Imported || !strings.Contains(r.Reason, "no Value method") {
		t.Fatalf("valuer without a method: %#v", r)
	}
	if plain.Kind == valuer.Kind || plain.Valuer || plain.Contract != "var_struct" {
		t.Fatalf("plain call: %#v", plain)
	}
}

func TestCapturedNotApplicable(t *testing.T) {
	i := &importer{models: map[string]string{}}
	value := capturedNode{Kind: "struct", Type: "validator.Partial", Fields: []capturedField{
		{Name: "Name", Tag: "required", Value: capturedNode{Kind: "string", Type: "string", Literal: `"a"`}},
	}}
	i.addCaptured(capturedCall{Function: "Fixture", Line: 1, Sequence: 1, Method: "StructPartial", Value: value})
	i.addCaptured(capturedCall{Function: "Fixture", Line: 2, Sequence: 1, Method: "Var", Tag: "required", Value: capturedNode{Kind: "invalid", Reason: "untyped nil"}})
	i.addCaptured(capturedCall{Function: "Fixture", Line: 3, Sequence: 1, Method: "Struct", Reason: "upstream call returns InvalidValidationError", Value: value})
	i.addCaptured(capturedCall{Function: "Fixture", Line: 4, Sequence: 1, Method: "Var", Tag: "datetime", Reason: "upstream call expects a panic", Value: capturedNode{Kind: "int", Type: "int", Literal: "2"}})
	// A missing feature is not marked.
	i.addCaptured(capturedCall{Function: "Fixture", Line: 5, Sequence: 1, Method: "Var", Tag: "required", Reason: "custom validator registration", Value: value})
	for n, r := range i.data.Records {
		if r.Imported || r.Rejected || (r.NotApplicable == "") != (n == 4) {
			t.Errorf("record %d: %#v", n, r)
		}
	}
	// Velo rejects complex fields when it generates the model.
	i.addCaptured(capturedCall{Function: "Fixture", Line: 6, Sequence: 1, Method: "Var", Tag: "required", Value: capturedNode{Kind: "complex64", Type: "complex64", Literal: "(1+2i)"}})
	if r := i.data.Records[5]; !r.Rejected || !strings.Contains(r.Reason, "complex") {
		t.Errorf("complex value: %#v", r)
	}
}

func TestStableSequences(t *testing.T) {
	call := func(sequence int, tag, value string) capturedCall {
		return capturedCall{Function: "TestPostCodeByIso3166Alpha2", Line: 14872, Sequence: sequence, Tag: tag, Value: capturedNode{Literal: value}}
	}
	// Two captures in another map order give each input the same number.
	first := []capturedCall{call(1, "postcode_iso3166_alpha2=VN", `"ABC"`), call(2, "postcode_iso3166_alpha2=GB", `"EC1A 1BB"`), {Function: "Other", Sequence: 1}}
	second := []capturedCall{call(1, "postcode_iso3166_alpha2=GB", `"EC1A 1BB"`), call(2, "postcode_iso3166_alpha2=VN", `"ABC"`), {Function: "Other", Sequence: 1}}
	for _, calls := range [][]capturedCall{first, second} {
		if err := stableSequences(calls); err != nil {
			t.Fatal(err)
		}
	}
	if first[0].Sequence != 2 || second[1].Sequence != 2 || first[1].Sequence != 1 || second[0].Sequence != 1 || first[2].Sequence != 1 {
		t.Fatalf("sequences: %v %v", first, second)
	}
	if err := stableSequences(nil); err == nil {
		t.Fatal("a missing map-ordered call passes")
	}
}
