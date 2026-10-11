package compare

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"maps"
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
}

var legacyValidate = func() *playground.Validate {
	v := playground.New()
	v.RegisterTagNameFunc(func(f reflect.StructField) string { name, _, _ := strings.Cut(f.Tag.Get("json"), ","); return name })
	return v
}()

var upstreamDifferences = map[string]contractDifference{
	"TestEmail:9636:run-1":                                               {true, "Velo follows net/mail acceptance, which permits this domain spelling."},
	"TestEmail:9660:run-1":                                               {true, "Velo accepts local email domains through net/mail."},
	"TestEmail:9675:run-1":                                               {false, "Velo requires the parsed address to equal the input; net/mail rewrites this quoted local part."},
	"TestHexadecimal:9724:run-1":                                         {false, "Velo hex accepts digits without a 0x or 0X prefix."},
	"TestHexadecimal:9728:run-1":                                         {false, "Velo hex accepts digits without a 0x or 0X prefix."},
	"TestHttpUrl:9008:run-13":                                            {false, "Velo forbids URL credentials."},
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

func upstreamError(c upstream.Case) error {
	peer := validate
	if !c.RequiredStruct {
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
		typ := reflect.TypeOf(c.Value)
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
		rule := failure.Tag()
		if rule == "hexadecimal" {
			rule = "hex"
		}
		if rule == "uuid4_rfc4122" {
			rule = "uuid4"
		}
		if rule == "datetime" && c.VeloTag == "date" {
			rule = "date"
		}
		dst = append(dst, velo.Issue{Path: path, Rule: rule})
	}
	return dst
}

func verifyModes(t *testing.T, model upstream.Model) []velo.Issue {
	t.Helper()
	all := model.ValidateAll()
	accepted := len(all) == 0
	if model.Check() != accepted || (model.Validate() == nil) != accepted {
		t.Fatal("Velo result modes disagree")
	}
	if !accepted && model.Validate() != all[0] {
		t.Fatal("Velo first-error order", model.Validate(), all)
	}
	if got := model.AppendIssues(nil, 0); !slices.Equal(got, all) {
		t.Fatal("Velo all-issue modes disagree", got, all)
	}
	prefix := velo.Issue{Path: "/retained", Rule: "retained"}
	for _, limit := range []int{-1, 0, 1, 2} {
		dst := make([]velo.Issue, 1, 16)
		dst[0] = prefix
		got := model.AppendIssues(dst, limit)
		want := all
		if limit < 0 {
			want = nil
		} else if limit > 0 {
			want = want[:min(limit, len(want))]
		}
		if got[0] != prefix || !slices.Equal(got[1:], want) {
			t.Fatal("issue limit or retained destination", limit, got, want)
		}
	}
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
			if got := upstreamError(c) == nil; got != c.Expected {
				t.Fatalf("upstream expectation changed: got %t, want %t", got, c.Expected)
			}
			issues := verifyModes(t, c.Model)
			accepted := len(issues) == 0
			peer := upstreamIssues(nil, c)
			r := caseResult{Context: c.Context, Maps: c.Maps, Times: c.Times, ClockRebased: c.ClockRebased, PeerMapOrder: c.Maps, Source: c.Source, SourcePath: c.SourcePath, SourceTag: c.SourceTag, ID: c.ID, Rule: c.Rule, Tag: c.Tag, VeloTag: c.VeloTag, Kind: c.Kind, Function: c.Function, Line: c.Line, Expected: c.Expected, VeloAccepted: accepted, IssuesEqual: slices.Equal(issues, peer), VeloIssues: issues, PeerIssues: peer}
			if difference, ok := upstreamDifferences[c.ID]; ok {
				r.Difference = &difference
				if accepted == c.Expected || accepted != difference.Accepted {
					t.Errorf("known difference changed: Velo=%t, peer=%t", accepted, c.Expected)
				}
			} else if accepted != c.Expected {
				t.Errorf("unclassified contract difference: input=%#v Velo=%t, peer=%t", c.Value, accepted, c.Expected)
			}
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
			results = append(results, r)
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
		data, err := json.Marshal(results, jsontext.WithIndent("  "))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("checked %d imported cases with %d explicit contract differences", len(results), len(upstreamDifferences))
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
	for _, r := range inventory.Records {
		if r.Imported != seen[r.ID] {
			t.Errorf("inventory does not match generated cases: %s", r.ID)
		}
		if !r.Imported && r.Reason == "" {
			t.Errorf("excluded case has no reason: %s", r.ID)
		}
	}
	if inventory.Version != "v10.30.5" {
		t.Fatal("update the explicit upstream version with the source pin")
	}
}

type coreCase struct {
	name         string
	model        upstream.Model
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
	}
}

func TestUpstreamCore(t *testing.T) {
	for _, c := range coreCases() {
		t.Run(c.name, func(t *testing.T) {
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
		})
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
		if slices.Contains([]string{"alpha", "alphanum", "alphaunicode", "alphanumunicode", "ascii", "printascii", "number", "numeric", "boolean", "lowercase", "uppercase", "contains", "containsany", "excludes", "excludesall", "startswith", "endswith", "startsnotwith", "endsnotwith", "oneof"}, c.Rule) {
			if got, want := len(issues) == 0, upstreamError(c) == nil; got != want {
				t.Fatalf("%s(%q): Velo=%t peer=%t", c.Tag, input, got, want)
			}
		}
	})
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
		if got, peer := verifyModes(t, model), playgroundIssues(nil, model); !slices.Equal(got, peer) {
			t.Fatalf("conditional issues differ: mode=%q mask=%x enabled=%t Velo=%v peer=%v", mode, mask, enabled, got, peer)
		}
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
		for _, candidate := range []upstream.Model{path, nilText, nilFlag} {
			got, peer := verifyModes(t, candidate), playgroundIssues(nil, candidate)
			if (len(got) == 0) != (len(peer) == 0) || len(got) > 0 && got[0] != peer[0] {
				t.Fatalf("conditional path acceptance or first issue differs: %T Velo=%v peer=%v", candidate, got, peer)
			}
		}
	})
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
		for _, model := range []upstream.Model{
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

func upstreamEngineOrder() []string {
	if os.Getenv("VELO_UPSTREAM_PEER_FIRST") == "1" {
		return []string{"GoPlayground", "Velo"}
	}
	return []string{"Velo", "GoPlayground"}
}

func BenchmarkUpstreamRules(b *testing.B) { benchmarkCaptured(b, "rules") }

func BenchmarkUpstreamStructs(b *testing.B) { benchmarkCaptured(b, "structs") }

func BenchmarkUpstreamDurations(b *testing.B) { benchmarkCaptured(b, "durations") }

func BenchmarkUpstreamConditionals(b *testing.B) { benchmarkCaptured(b, "conditionals") }

func BenchmarkUpstreamMaps(b *testing.B) { benchmarkCaptured(b, "maps") }

func BenchmarkUpstreamTimes(b *testing.B) { benchmarkCaptured(b, "times") }

func capturedBenchmarkGroup(c upstream.Case) string {
	if c.Struct {
		return "structs"
	}
	if c.Maps {
		return "maps"
	}
	if c.Times {
		return "times"
	}
	if c.Context {
		return "conditionals"
	}
	if strings.Contains(c.Kind, "time.Duration") {
		return "durations"
	}
	return "rules"
}

func benchmarkCaptured(b *testing.B, group string) {
	groups := map[string][]upstream.Case{}
	for _, c := range upstream.Cases {
		if capturedBenchmarkGroup(c) != group {
			continue
		}
		if _, different := upstreamDifferences[c.ID]; different {
			continue
		}
		if c.Model.Check() != c.Expected {
			b.Fatal("unclassified acceptance difference", c.ID)
		}
		if !slices.Equal(c.Model.AppendIssues(nil, 0), upstreamIssues(nil, c)) {
			continue
		}
		state := "invalid"
		if c.Expected {
			state = "valid"
		}
		name := c.Rule
		if group == "structs" {
			name = c.Function
		}
		groups[name+"/"+state] = append(groups[name+"/"+state], c)
	}
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		cases := groups[name]
		for _, mode := range []string{"Check", "AllIssues"} {
			for _, engine := range upstreamEngineOrder() {
				b.Run(name+"/"+mode+"/"+engine, func(b *testing.B) {
					dst := make([]velo.Issue, 0, 16)
					index := 0
					b.ReportAllocs()
					for b.Loop() {
						c := cases[index%len(cases)]
						if mode == "Check" {
							if engine == "Velo" {
								upstreamBool = c.Model.Check()
							} else {
								upstreamBool = upstreamError(c) == nil
							}
						} else {
							if engine == "Velo" {
								dst = c.Model.AppendIssues(dst[:0], 0)
							} else {
								dst = upstreamIssues(dst[:0], c)
							}
						}
						index++
					}
					sinkIssues = dst
				})
			}
		}
	}
}

func BenchmarkUpstreamCore(b *testing.B) {
	for _, c := range coreCases() {
		if c.difference != "" || c.issuesDiffer {
			continue
		}
		if !slices.Equal(c.model.AppendIssues(nil, 0), playgroundIssues(nil, c.model)) {
			b.Fatal("core diagnostics differ", c.name)
		}
		for _, engine := range upstreamEngineOrder() {
			b.Run(c.name+"/"+engine, func(b *testing.B) {
				dst := make([]velo.Issue, 0, 16)
				b.ReportAllocs()
				for b.Loop() {
					if engine == "Velo" {
						dst = c.model.AppendIssues(dst[:0], 0)
					} else {
						dst = playgroundIssues(dst[:0], c.model)
					}
				}
				sinkIssues = dst
			})
		}
	}
}
