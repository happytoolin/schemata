package compare

import (
	"database/sql/driver"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	playground "github.com/go-playground/validator/v10"
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
	"github.com/happytoolin/velo/examples/rules"
	"github.com/happytoolin/velo/internal/gen"
	"github.com/happytoolin/velo/internal/velotest"
)

type contractDifference struct {
	Accepted bool   `json:"velo_accepted"`
	Reason   string `json:"reason"`
}

type issueDifference struct {
	Velo   []velo.Issue
	Peer   []velo.Issue
	Reason string
}

var upstreamIssueDifferences = map[string]issueDifference{
	"TestMapDiveValidation:3525:run-1": {
		[]velo.Issue{{Path: "/value", Rule: "len"}, {Path: "/value/3", Rule: "required"}},
		[]velo.Issue{{Path: "/value", Rule: "len"}},
		"Velo continues into the map after its length failure; go-playground stops the field.",
	},
	"TestArrayDiveValidation:3658:run-1": {
		[]velo.Issue{{Path: "/value", Rule: "len"}, {Path: "/value/1", Rule: "required"}},
		[]velo.Issue{{Path: "/value", Rule: "len"}},
		"Velo continues into the slice after its length failure; go-playground stops the field.",
	},
	"TestOmitNilAndRequired:15764:run-2": {
		[]velo.Issue{{Path: "/value", Rule: "required"}, {Path: "/value", Rule: "min"}},
		[]velo.Issue{{Path: "/value", Rule: "required"}},
		"Velo reports every failed rule after omitnil; go-playground stops at required.",
	},
	"TestOmitNilAndRequired:15772:run-8": {
		[]velo.Issue{{Path: "/value", Rule: "required"}, {Path: "/value", Rule: "min"}},
		[]velo.Issue{{Path: "/value", Rule: "required"}},
		"Velo reports every failed rule after omitnil; go-playground stops at required.",
	},
	"TestOmitNilAndRequired:15764:run-1": {
		[]velo.Issue{{Path: "/Str", Rule: "required"}, {Path: "/Str", Rule: "min"}},
		[]velo.Issue{{Path: "/Str", Rule: "required"}},
		"Velo reports every failed rule after omitnil; go-playground stops at required.",
	},
	"TestRegisterStructValidationMapRules:716:run-1": {
		[]velo.Issue{{Path: "/Age", Rule: "required"}, {Path: "/Age", Rule: "gt"}},
		[]velo.Issue{{Path: "/Age", Rule: "required"}},
		"Velo reports every failed rule on a field; go-playground stops at required.",
	},
	"TestRegisterStructValidationMapRules:716:run-3": {
		[]velo.Issue{{Path: "/value", Rule: "required"}, {Path: "/value", Rule: "gt"}},
		[]velo.Issue{{Path: "/value", Rule: "required"}},
		"Velo reports every failed rule on a field; go-playground stops at required.",
	},
	"TestOmitNilAndRequired:15772:run-1": {
		[]velo.Issue{{Path: "/Inner/Str", Rule: "required"}, {Path: "/Inner/Str", Rule: "min"}},
		[]velo.Issue{{Path: "/Inner/Str", Rule: "required"}},
		"Velo reports every failed rule after omitnil; go-playground stops at required.",
	},
}

var (
	legacyValidate        = newPlayground()
	legacyPrivateValidate = newPlayground(playground.WithPrivateFieldValidation())
)

var upstreamDifferences = map[string]contractDifference{
	"TestInterfaceErrValidation:3441:run-1":                              {true, "Velo does not visit a struct inside an any value; go-playground checks its tags."},
	"TestInterfaceErrValidation:3441:run-2":                              {true, "Velo does not visit a struct inside an any value; go-playground checks its tags."},
	"TestMapDiveValidation:3563:run-1":                                   {true, "Velo does not visit a struct inside an any value; go-playground checks its tags."},
	"TestMapDiveValidation:3563:run-2":                                   {true, "Velo does not visit a struct inside an any value; go-playground checks its tags."},
	"TestEmail:9636:run-1":                                               {true, "Velo follows net/mail acceptance, which permits this domain spelling."},
	"TestEmail:9660:run-1":                                               {true, "Velo accepts local email domains through net/mail."},
	"TestEmail:9675:run-1":                                               {false, "Velo requires the parsed address to equal the input; net/mail rewrites this quoted local part."},
	"TestHttpUrl:9008:run-13":                                            {false, "Velo forbids URL credentials."},
	"TestValidateFn:16009:run-1":                                         {true, "Velo skips validateFn for a nil pointer, as it skips nested checks; go-playground rejects nil without an omission directive."},
	"TestValidateFn:16009:run-2":                                         {true, "Velo skips validateFn for a nil pointer, as it skips nested checks; go-playground rejects nil without an omission directive."},
	"TestOmitNilAndRequired:15763:run-7":                                 {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitNilAndRequired:15764:run-7":                                 {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitNilAndRequired:15771:run-7":                                 {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitNilAndRequired:15771:run-13":                                {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitNilAndRequired:15772:run-7":                                 {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitNilAndRequired:15772:run-13":                                {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitZero:15806:run-5":                                           {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitZero:15807:run-5":                                           {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitZero:15814:run-5":                                           {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestOmitZero:15815:run-5":                                           {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestPointerAndOmitEmpty:10414:run-3":                                {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestPointerAndOmitEmpty:10414:run-4":                                {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestRequiredPtr:10842:run-1":                                        {false, "Velo requires a nonempty slice; go-playground requires a non-nil slice."},
	"TestRequiredPtr:10842:run-2":                                        {false, "Velo requires a nonempty slice; go-playground requires a non-nil slice."},
	"TestRequiredWithout:13167:run-7":                                    {true, "Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive."},
	"TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation:3238:run-1": {false, "Velo requires a nonempty slice; go-playground requires a non-nil slice."},
}

// caseValidate returns a new validator with the options of c.
func caseValidate(c upstream.Case) *playground.Validate {
	var options []playground.Option
	if c.RequiredStruct {
		options = append(options, playground.WithRequiredStructEnabled())
	}
	if c.Private {
		options = append(options, playground.WithPrivateFieldValidation())
	}
	return newPlayground(options...)
}

// reportStructRules is a go-playground struct-level function that reports
// the issues of the StructIssues method of the value. A test with it
// compares where Velo and go-playground run struct-level rules.
func reportStructRules(sl playground.StructLevel) {
	current := reflect.New(sl.Current().Type())
	current.Elem().Set(sl.Current())
	model := current.Interface().(interface {
		StructIssues() []velo.Issue
	})
	for _, issue := range model.StructIssues() {
		sl.ReportError(nil, strings.TrimPrefix(issue.Path, "/"), "", issue.Rule, "")
	}
}

// valuerValue is the ValidateValuerType function of the upstream tests.
// go-playground checks the result of the Value method, or nil after an
// error.
func valuerValue(field reflect.Value) any {
	if valuer, ok := reflect.TypeAssert[driver.Valuer](field); ok {
		value, err := valuer.Value()
		if err != nil {
			return nil
		}
		return value
	}
	return nil
}

// valuerTypes returns a zero value of each driver.Valuer type that t reaches.
func valuerTypes(t reflect.Type) []any {
	var zeros []any
	seen := map[reflect.Type]bool{}
	var visit func(reflect.Type)
	visit = func(t reflect.Type) {
		if seen[t] {
			return
		}
		seen[t] = true
		if t.Implements(reflect.TypeFor[driver.Valuer]()) && t.Kind() != reflect.Pointer {
			zeros = append(zeros, reflect.Zero(t).Interface())
			return
		}
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array:
			visit(t.Elem())
		case reflect.Map:
			visit(t.Key())
			visit(t.Elem())
		case reflect.Struct:
			for field := range t.Fields() {
				visit(field.Type)
			}
		}
	}
	visit(t)
	return zeros
}

func upstreamError(c upstream.Case) error {
	peer := validate
	switch {
	case c.StructLevel:
		peer = caseValidate(c)
		peer.RegisterStructValidation(reportStructRules, reflect.New(reflect.TypeOf(c.Model).Elem()).Elem().Interface())
	case c.Valuer:
		peer = caseValidate(c)
		peer.RegisterCustomTypeFunc(valuerValue, valuerTypes(reflect.TypeOf(c.Value))...)
	case c.Funcs:
		peer = caseValidate(c)
		for name, fn := range upstream.Funcs {
			f := reflect.ValueOf(fn)
			param := f.Type().In(0)
			// go-playground passes a nil pointer only with the last
			// argument, and the pointed-to value of another pointer.
			err := peer.RegisterValidation(name, func(fl playground.FieldLevel) bool {
				v := fl.Field()
				if v.Type() != param {
					if param.Kind() != reflect.Pointer || v.Type() != param.Elem() {
						return false
					}
					p := reflect.New(v.Type())
					p.Elem().Set(v)
					v = p
				}
				return f.Call([]reflect.Value{v})[0].Bool()
			}, param.Kind() == reflect.Pointer)
			if err != nil {
				panic(err)
			}
		}
	case c.Private && c.RequiredStruct:
		peer = privateValidate
	case c.Private:
		peer = legacyPrivateValidate
	case !c.RequiredStruct:
		peer = legacyValidate
	}
	if c.Struct || c.Context {
		return peer.Struct(c.Value)
	}
	if c.Cross {
		return peer.VarWithValue(c.Value, c.Other, c.Tag)
	}
	return peer.Var(c.Value, c.Tag)
}

func upstreamIssues(dst []velo.Issue, c upstream.Case) []velo.Issue {
	err := upstreamError(c)
	if err == nil {
		return dst
	}
	failures, ok := errors.AsType[playground.ValidationErrors](err)
	if !ok {
		panic(err)
	}
	if c.Maps {
		return appendMapIssues(dst, c, failures)
	}
	for _, failure := range failures {
		namespace := failure.Namespace()
		// A nil any value has no type, so Kind reports Invalid.
		typ := reflect.TypeFor[any]()
		if c.Value != nil {
			typ = reflect.TypeOf(c.Value)
		}
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if !c.Struct && typ.Kind() == reflect.Struct {
			namespace = strings.TrimPrefix(namespace, typ.Name()+".")
		}
		path := "/value" + pointerParts.Replace(namespace)
		if namespace != "" && typ.Kind() == reflect.Struct {
			path = "/value/" + pointerParts.Replace(namespace)
		}
		if c.Struct || c.Context {
			_, namespace, _ := strings.Cut(failure.Namespace(), ".")
			path = "/" + pointerParts.Replace(namespace)
		}
		dst = append(dst, velo.Issue{Path: path, Rule: failure.Tag()})
	}
	return dst
}

// contractIssues returns the issues of go-playground in the configuration
// that the Velo contract of c follows. go-playground Var skips the rules of
// a struct value, so a var_struct case uses Struct on the model, which keeps
// the original tag.
func contractIssues(c upstream.Case) []velo.Issue {
	if c.Contract == "var_struct" {
		return playgroundIssues(nil, c.Model)
	}
	c.RequiredStruct = true
	return upstreamIssues(nil, c)
}

func verifyModes(t *testing.T, model velo.Validator) []velo.Issue {
	t.Helper()
	all := model.ValidateAll()
	velotest.Modes(t, model, all)
	return all
}

type caseResult struct {
	Context         bool                `json:"context,omitempty"`
	Maps            bool                `json:"maps,omitzero"`
	Times           bool                `json:"times,omitzero"`
	ClockRebased    bool                `json:"clock_rebased,omitzero"`
	PeerMapOrder    bool                `json:"peer_map_order_normalized,omitzero"`
	Source          string              `json:"source"`
	SourcePath      string              `json:"source_path,omitempty"`
	SourceTag       string              `json:"source_tag,omitempty"`
	ID              string              `json:"id"`
	Rule            string              `json:"rule"`
	Tag             string              `json:"tag"`
	VeloTag         string              `json:"velo_tag"`
	Kind            string              `json:"kind"`
	Function        string              `json:"function"`
	Line            int                 `json:"line"`
	Expected        bool                `json:"expected"`
	VeloAccepted    bool                `json:"velo_accepted"`
	IssuesEqual     bool                `json:"issues_equal"`
	VeloIssues      []velo.Issue        `json:"velo_issues"`
	PeerIssues      []velo.Issue        `json:"peer_issues"`
	Difference      *contractDifference `json:"difference,omitempty"`
	IssueDifference string              `json:"issue_difference,omitempty"`
	Contract        string              `json:"contract,omitempty"`
}

func TestUpstreamCases(t *testing.T) {
	var results []caseResult
	seen := map[string]bool{}
	for _, c := range upstream.Cases {
		t.Run(c.ID, func(t *testing.T) {
			if seen[c.ID] {
				t.Fatal("duplicate case ID")
			}
			seen[c.ID] = true
			results = append(results, checkUpstreamCase(t, c))
		})
	}
	for id := range upstreamDifferences {
		if !seen[id] {
			t.Errorf("stale known difference: %s", id)
		}
	}
	for id := range upstreamIssueDifferences {
		if !seen[id] {
			t.Errorf("stale known issue difference: %s", id)
		}
	}
	if path := os.Getenv("VELO_UPSTREAM_REPORT"); path != "" {
		writeCaseReport(t, path, results)
	}
	t.Logf("checked %d imported cases with %d explicit contract differences", len(results), len(upstreamDifferences))
}

// checkUpstreamCase compares Velo with go-playground on one imported case,
// and returns the result of the case for the report.
func checkUpstreamCase(t *testing.T, c upstream.Case) caseResult {
	t.Helper()
	if got := upstreamError(c) == nil; got != c.Expected {
		t.Fatalf("upstream expectation changed: got %t, want %t", got, c.Expected)
	}
	issues := verifyModes(t, c.Model)
	accepted := len(issues) == 0
	peer := upstreamIssues(nil, c)
	r := caseResult{Context: c.Context, Maps: c.Maps, Times: c.Times, ClockRebased: c.ClockRebased, PeerMapOrder: c.Maps, Source: c.Source, SourcePath: c.SourcePath, SourceTag: c.SourceTag, ID: c.ID, Rule: c.Rule, Tag: c.Tag, VeloTag: c.VeloTag, Kind: c.Kind, Function: c.Function, Line: c.Line, Expected: c.Expected, VeloAccepted: accepted, IssuesEqual: slices.Equal(issues, peer), VeloIssues: issues, PeerIssues: peer, Contract: c.Contract}
	if c.Contract != "" {
		// The original outcome can differ only through the contract
		// class, so Velo must equal the peer in the matching configuration.
		r.PeerIssues = contractIssues(c)
		r.IssuesEqual = slices.Equal(issues, r.PeerIssues)
		if !r.IssuesEqual {
			t.Errorf("%s contract differs: Velo=%v peer=%v", c.Contract, issues, r.PeerIssues)
		}
		return r
	}
	r.Difference = checkKnownDifference(t, c, accepted)
	if accepted == c.Expected && len(peer) > 0 && len(issues) > 0 && issues[0] != peer[0] {
		t.Errorf("first issue differs: Velo=%v peer=%v", issues, peer)
	}
	if difference, ok := upstreamIssueDifferences[c.ID]; ok {
		r.IssueDifference = difference.Reason
		if !slices.Equal(issues, difference.Velo) || !slices.Equal(peer, difference.Peer) {
			t.Errorf("known issue difference changed: Velo=%v peer=%v", issues, peer)
		}
	} else if accepted == c.Expected && !r.IssuesEqual {
		t.Errorf("unclassified issue difference: Velo=%v peer=%v", issues, peer)
	}
	return r
}

// checkKnownDifference checks that Velo accepts c as its known acceptance
// difference says, or as go-playground does when c has none. It returns the
// known difference.
func checkKnownDifference(t *testing.T, c upstream.Case, accepted bool) *contractDifference {
	t.Helper()
	difference, ok := upstreamDifferences[c.ID]
	if !ok {
		if accepted != c.Expected {
			t.Errorf("unclassified contract difference: input=%#v Velo=%t, peer=%t", c.Value, accepted, c.Expected)
		}
		return nil
	}
	if accepted == c.Expected || accepted != difference.Accepted {
		t.Errorf("known difference changed: Velo=%t, peer=%t", accepted, c.Expected)
	}
	return &difference
}

// writeCaseReport writes the case results as indented JSON to path.
func writeCaseReport(t *testing.T, path string, results []caseResult) {
	t.Helper()
	data, err := json.Marshal(results, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUpstreamInventory(t *testing.T) {
	data, err := os.ReadFile("upstream/inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	var inventory upstream.Inventory
	if err := json.Unmarshal(data, &inventory); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range upstream.Cases {
		seen[c.ID] = true
	}
	rejected := map[string]bool{}
	for _, r := range upstream.Rejections {
		rejected[r.ID] = true
	}
	for _, r := range inventory.Records {
		if r.Imported != seen[r.ID] || r.Rejected != rejected[r.ID] || r.Imported && r.Rejected {
			t.Errorf("inventory does not match generated cases: %s", r.ID)
		}
		if !r.Imported && r.Reason == "" {
			t.Errorf("excluded case has no reason: %s", r.ID)
		}
		if r.NotApplicable != "" && (r.Imported || r.Rejected) {
			t.Errorf("a case that is not applicable runs: %s", r.ID)
		}
	}
	if inventory.Version != "v10.30.5" {
		t.Fatal("update the explicit upstream version with the source pin")
	}
}

// TestUpstreamRejections checks that Velo still rejects each rejected input
// when it generates the model, with the same error.
func TestUpstreamRejections(t *testing.T) {
	models, err := os.ReadFile("upstream/models.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range upstream.Rejections {
		t.Run(r.ID, func(t *testing.T) {
			if r.Time && !strings.Contains(string(models), "import \"time\"") {
				t.Fatal("the imported models do not import time")
			}
			source := map[string][]byte{"models.go": append(slices.Clip(models), r.Definitions...)}
			_, err := gen.Generate(gen.Config{Sources: source, Types: []string{r.Model}, Runtime: "github.com/happytoolin/velo"})
			if err == nil || err.Error() != r.Error {
				t.Fatalf("generation result changed: got %v, want %s", err, r.Error)
			}
		})
	}
	t.Logf("checked %d generation rejections", len(upstream.Rejections))
}

type coreCase struct {
	name         string
	model        velo.Validator
	accepted     bool
	difference   string
	issuesDiffer bool
}

func coreCases() []coreCase {
	return []coreCase{
		{"empty", &upstream.Empty{}, true, "", false},
		{"required_values/valid", &upstream.RequiredValues{Text: "a", Number: 1, Enabled: true}, true, "", false},
		{"required_values/invalid", &upstream.RequiredValues{}, false, "", false},
		{"required_pointers/zero", &upstream.RequiredPointers{Text: new(""), Number: new(0), Enabled: new(false)}, true, "", false},
		{"required_pointers/nil", &upstream.RequiredPointers{}, false, "", false},
		{"integer_bounds/valid", &upstream.IntegerBounds{Value: 1}, true, "", false},
		{"integer_bounds/low", &upstream.IntegerBounds{}, false, "", false},
		{"integer_bounds/high", &upstream.IntegerBounds{Value: 11}, false, "", false},
		{"string_bounds/valid", &upstream.StringBounds{Value: "é"}, true, "", false},
		{"string_bounds/empty", &upstream.StringBounds{}, false, "", false},
		{"string_bounds/long", &upstream.StringBounds{Value: strings.Repeat("a", 11)}, false, "", false},
		{"slice_bounds/valid", &upstream.SliceBounds{Value: []int{1}}, true, "", false},
		{"slice_bounds/empty", &upstream.SliceBounds{}, false, "", false},
		{"slice_bounds/long", &upstream.SliceBounds{Value: make([]int, 11)}, false, "", false},
		{"length/valid", &upstream.ExactLength{Value: "éab"}, true, "", false},
		{"length/invalid", &upstream.ExactLength{Value: "ab"}, false, "", false},
		{"length/invalid_utf8", &upstream.ExactLength{Value: "\xffab"}, false, "Velo rejects invalid UTF-8 length; go-playground counts replacement runes.", false},
		{"required_slice/nil", &upstream.RequiredSlice{}, false, "", false},
		{"required_slice/empty", &upstream.RequiredSlice{Value: []int{}}, false, "Velo requires a nonempty slice; go-playground requires a non-nil slice.", false},
		{"required_slice/valid", &upstream.RequiredSlice{Value: []int{1}}, true, "", false},
		{"siblings/valid", &upstream.SiblingBounds{Other: 1, Value: 2}, true, "", false},
		{"siblings/invalid", &upstream.SiblingBounds{Other: 2, Value: 2}, false, "", false},
		{"nested/valid", &upstream.Nested{Child: &upstream.RequiredPointers{Text: new(""), Number: new(0), Enabled: new(false)}}, true, "", false},
		{"nested/nil", &upstream.Nested{}, false, "", false},
		{"nested/invalid", &upstream.Nested{Child: &upstream.RequiredPointers{}}, false, "", false},
		{"dive/valid", &upstream.Dive{Value: []string{"val1", "val2", "val3"}}, true, "", false},
		{"dive/invalid", &upstream.Dive{Value: []string{"val1", "", "val3"}}, false, "", false},
		{"multiple_rules/valid", &upstream.EveryRule{Value: "abc"}, true, "", false},
		{"multiple_rules/invalid", &upstream.EveryRule{Value: "1"}, false, "", true},
		{"recursive/valid", &upstream.TreeNode{Name: "root", Next: &upstream.TreeNode{Name: "next"},
			Children: []upstream.TreeNode{{Name: "a", Children: []upstream.TreeNode{{Name: "b"}}}},
			Owner:    &upstream.TreeOwner{ID: 1, Root: &upstream.TreeNode{Name: "own"}}}, true, "", false},
		{"recursive/invalid", &upstream.TreeNode{Name: "root", Next: &upstream.TreeNode{Next: &upstream.TreeNode{Name: "toolong"}},
			Children: []upstream.TreeNode{{Name: "a"}, {Children: []upstream.TreeNode{{Name: "bbbbbb"}}}},
			Owner:    &upstream.TreeOwner{Root: &upstream.TreeNode{}}}, false, "", false},
		{"pointer_collections/valid", &upstream.PointerCollections{Tags: &[]string{"a"}, Scores: &map[string]int{"a": 1}, Grid: &[2]int{1, 2}}, true, "", false},
		{"pointer_collections/nil", &upstream.PointerCollections{}, false, "", false},
		{"pointer_collections/invalid", &upstream.PointerCollections{Tags: &[]string{}, Scores: &map[string]int{"a": 0}, Grid: &[2]int{1, 10}}, false, "", false},
		{"pointer_collections/elements", &upstream.PointerCollections{Tags: &[]string{"abcd", "b"}, Scores: &map[string]int{}}, false, "", false},
		{"any/valid", &upstream.AnyValues{Payload: 0, Tags: []any{"a", 1, int64(1)}, Labels: map[string]any{"a": "x", "b": false}, Pair: [2]any{nil, ""}}, true, "", false},
		{"any/nil", &upstream.AnyValues{}, false, "", false},
		{"any/invalid", &upstream.AnyValues{Mode: "retry", Unset: 0, Note: "x", Tags: []any{"a", nil}, Labels: map[string]any{"a": nil}}, false, "", false},
		{"any/duplicates", &upstream.AnyValues{Payload: "x", Tags: []any{1, 1}, Labels: map[string]any{"a": "x", "b": "x"}, Pair: [2]any{1}}, false, "", false},
	}
}

func TestUpstreamCore(t *testing.T) {
	for _, c := range coreCases() {
		t.Run(c.name, func(t *testing.T) {
			checkCoreCase(t, c)
		})
	}
}

// checkCoreCase compares Velo with go-playground on one core case, and
// checks its known difference.
func checkCoreCase(t *testing.T, c coreCase) {
	t.Helper()
	issues := verifyModes(t, c.model)
	if (len(issues) == 0) != c.accepted {
		t.Fatal("Velo core contract", issues)
	}
	peer := playgroundIssues(nil, c.model)
	if c.difference != "" {
		if (len(peer) == 0) == c.accepted {
			t.Fatal("known core difference changed", c.difference)
		}
		return
	}
	if (len(peer) == 0) != c.accepted {
		t.Fatal("core acceptance differs", issues, peer)
	}
	if c.issuesDiffer {
		if len(issues) != 2 || len(peer) != 1 || issues[0] != peer[0] {
			t.Fatal("per-field diagnostic contract changed", issues, peer)
		}
		return
	}
	if !slices.Equal(issues, peer) {
		t.Fatal("core issues differ", issues, peer)
	}
}

func FuzzUpstreamModes(f *testing.F) {
	var candidates []upstream.Case
	for _, c := range upstream.Cases {
		if c.NewString != nil {
			candidates = append(candidates, c)
			f.Add(len(candidates)-1, c.Value.(string))
		}
	}
	f.Fuzz(func(t *testing.T, index int, input string) {
		if len(input) > 4096 {
			t.Skip()
		}
		c := candidates[int(uint(index)%uint(len(candidates)))]
		c.Model = c.NewString(input)
		c.Value = input
		issues := verifyModes(t, c.Model)
		if fuzzCompared(c.Tag) {
			if got, want := len(issues) == 0, upstreamError(c) == nil; got != want {
				t.Fatalf("%s(%q): Velo=%t peer=%t", c.Tag, input, got, want)
			}
		}
	})
}

// fuzzRules are the rules that FuzzUpstreamModes compares with go-playground
// for any input. Other rules have documented differences.
var fuzzRules = []string{"omitempty", "omitnil", "omitzero", "required", "alpha", "alphanum", "alphaunicode", "alphanumunicode", "ascii", "printascii", "number", "numeric", "boolean", "lowercase", "uppercase", "contains", "containsany", "excludes", "excludesall", "startswith", "endswith", "startsnotwith", "endsnotwith", "oneof"}

// fuzzCompared reports whether every rule of a go-playground tag is in
// fuzzRules.
func fuzzCompared(tag string) bool {
	for part := range strings.FieldsFuncSeq(tag, func(r rune) bool { return r == ',' || r == '|' }) {
		name, _, _ := strings.Cut(part, "=")
		if !slices.Contains(fuzzRules, name) {
			return false
		}
	}
	return true
}

func TestFuzzCompared(t *testing.T) {
	for tag, want := range map[string]bool{
		"alpha": true, "omitempty,alpha": true, "oneof='red green' blue": true,
		"alpha|numeric|email": false, "email": false,
	} {
		if fuzzCompared(tag) != want {
			t.Errorf("%s: want %t", tag, want)
		}
	}
}

var upstreamBool bool

func FuzzUpstreamConditionals(f *testing.F) {
	for _, mode := range []string{"", "active user", "other", "red green", "nil"} {
		for _, mask := range []uint16{0, 1, 0x1555, 0x2aaa, 0xffff} {
			f.Add(mode, mask, false)
			f.Add(mode, mask, true)
		}
	}
	f.Fuzz(func(t *testing.T, mode string, mask uint16, enabled bool) {
		if len(mode) > 4096 {
			t.Skip()
		}
		model := conditionalRules(mode, mask, enabled)
		if got, peer := verifyModes(t, model), playgroundIssues(nil, model); !slices.Equal(got, peer) {
			t.Fatalf("conditional issues differ: mode=%q mask=%x enabled=%t Velo=%v peer=%v", mode, mask, enabled, got, peer)
		}
		for _, candidate := range conditionalPaths(mode, mask, enabled) {
			got, peer := verifyModes(t, candidate), playgroundIssues(nil, candidate)
			if (len(got) == 0) != (len(peer) == 0) || len(got) > 0 && got[0] != peer[0] {
				t.Fatalf("conditional path acceptance or first issue differs: %T Velo=%v peer=%v", candidate, got, peer)
			}
		}
	})
}

// conditionalRules returns a model with each conditional field whose bit is
// set in mask.
func conditionalRules(mode string, mask uint16, enabled bool) *rules.ConditionalRules {
	model := &rules.ConditionalRules{Mode: mode, Enabled: enabled}
	for i, field := range []**string{
		&model.RequiredIf, &model.RequiredUnless, &model.RequiredWith, &model.RequiredWithAll,
		&model.RequiredWithout, &model.RequiredWithoutAll, &model.ExcludedIf, &model.ExcludedUnless,
		&model.ExcludedWith, &model.ExcludedWithAll, &model.ExcludedWithout, &model.ExcludedWithoutAll, &model.SkipUnless,
	} {
		if mask&(1<<i) != 0 {
			*field = new(mode)
		}
	}
	return model
}

// conditionalPaths returns the models whose conditional rules refer to a
// nested or nil field. The low bits of mask set the fields.
func conditionalPaths(mode string, mask uint16, enabled bool) []velo.Validator {
	path := &rules.ConditionalPath{}
	nilText := &rules.ConditionalNilText{}
	nilFlag := &rules.ConditionalNilFlag{}
	if mask&8 != 0 {
		nilFlag.Flag = new(enabled)
	}
	if mask&1 != 0 {
		path.Parent = &rules.ConditionalParent{}
		if mask&2 != 0 {
			path.Parent.Text = new(mode)
			nilText.Text = new(mode)
		}
		if mask&4 != 0 {
			path.Parent.Pointer = new(0)
		}
	}
	if enabled {
		path.Value, nilText.Value, nilFlag.Value = mode, mode, mode
	}
	return []velo.Validator{path, nilText, nilFlag}
}

func FuzzUpstreamDurations(f *testing.F) {
	for _, value := range []int64{-1 << 63, -1, 0, 500_000_000, 1_500_000_000, 1<<63 - 1} {
		f.Add(value, int64(0), true)
		f.Add(value, int64(1), false)
	}
	f.Fuzz(func(t *testing.T, value, other int64, present bool) {
		sequence := &rules.DurationSequence{Values: []time.Duration{0, time.Duration(value)}}
		if present {
			sequence.Start = new(time.Duration(other))
			sequence.End = new(time.Duration(value))
		}
		for _, model := range []velo.Validator{
			&rules.DurationWindow{Value: time.Duration(value)},
			&rules.DurationExact{Value: time.Duration(value)}, sequence,
		} {
			got, peer := verifyModes(t, model), playgroundIssues(nil, model)
			if (len(got) == 0) != (len(peer) == 0) || len(got) > 0 && got[0] != peer[0] {
				t.Fatalf("duration acceptance or first issue differs: %T Velo=%v peer=%v", model, got, peer)
			}
		}
	})
}
