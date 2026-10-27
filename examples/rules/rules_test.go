package rules

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/happytoolin/velo"
)

func ExampleContent_Validate() {
	value := Content{
		Contains: "built with velo", ContainsAny: "space",
		Excludes: "public content", ExcludesAll: "plain text",
		Starts: "api-user", Ends: "data.json",
		StartsNot: "customer-123", EndsNot: "document.txt",
	}
	fmt.Println(value.Validate())
	value.Starts = "web-user"
	fmt.Println(value.Validate())
	// Output:
	// <nil>
	// /starts: startswith
}

func TestRuleCorpus(t *testing.T) {
	data, err := os.ReadFile("../../testdata/validator-requests.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpus []struct {
		Name    string           `json:"name"`
		Valid   jsontext.Value   `json:"valid"`
		Invalid []jsontext.Value `json:"invalid"`
	}
	if err := json.Unmarshal(data, &corpus); err != nil {
		t.Fatal(err)
	}
	for _, w := range corpus {
		for i, raw := range append([]jsontext.Value{w.Valid}, w.Invalid...) {
			t.Run(fmt.Sprintf("%s/%d", w.Name, i), func(t *testing.T) {
				var value velo.Validator
				switch w.Name {
				case "Text":
					value = new(Text)
				case "Bounds":
					value = new(Bounds)
				case "Batch":
					value = new(Batch)
				default:
					t.Fatal(w.Name)
				}
				if err := json.Unmarshal(raw, value, json.RejectUnknownMembers(true)); err != nil {
					t.Fatal(err)
				}
				issues := value.ValidateAll()
				valid := i == 0
				if value.IsValid() != valid || (value.Validate() == nil) != valid || (issues == nil) != valid {
					t.Fatal("acceptance", issues)
				}
				if !valid {
					first, ok := errors.AsType[velo.Issue](value.Validate())
					if !ok || first != issues[0] {
						t.Fatal("first issue", first, issues)
					}
				}
			})
		}
	}
}

func TestComparisonKinds(t *testing.T) {
	good := func() Comparisons {
		return Comparisons{Text: "é🙂", Values: []int{0, 2}, Count: 7, Exact: 9007199254740993, Fraction: 1.5, Enabled: true, Other: "different"}
	}
	value := good()
	if !value.IsValid() || value.Validate() != nil || value.ValidateAll() != nil {
		t.Fatal("valid comparisons")
	}
	for _, tc := range []struct {
		name, path, rule string
		change           func(*Comparisons)
	}{
		{"UTF-8", "/text", "len", func(v *Comparisons) { v.Text = "\xff\xff" }},
		{"slice length", "/values", "len", func(v *Comparisons) { v.Values = nil }},
		{"slice element", "/values/1", "gte", func(v *Comparisons) { v.Values[1] = -1 }},
		{"int", "/count", "eq", func(v *Comparisons) { v.Count = 8 }},
		{"exact int64", "/exact", "eq", func(v *Comparisons) { v.Exact = 9007199254740992 }},
		{"float", "/fraction", "len", func(v *Comparisons) { v.Fraction = 1.5000000000000002 }},
		{"bool", "/enabled", "ne", func(v *Comparisons) { v.Enabled = false }},
		{"sibling string", "/other", "nefield", func(v *Comparisons) { v.Other = v.Text }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := good()
			tc.change(&v)
			want := velo.Issue{Path: tc.path, Rule: tc.rule}
			issues := v.ValidateAll()
			if v.IsValid() || v.Validate() != want || len(issues) == 0 || issues[0] != want {
				t.Fatal("comparison", v.Validate(), issues)
			}
		})
	}
	value.Count = 8 // Both eq and ne fail; ValidateAll must retain both failures.
	if got := value.ValidateAll(); !reflect.DeepEqual(got, []velo.Issue{{Path: "/count", Rule: "eq"}, {Path: "/count", Rule: "ne"}}) {
		t.Fatal("all field failures", got)
	}
}

var textCheckResult bool

func BenchmarkTextCheck(b *testing.B) {
	valid := Text{
		Alpha: "Kamran", Alphanum: "User123", Unicode: "Émilie", UnicodeNum: "東京１２",
		ASCII: "plain text", Printable: "Hello, world!", Digits: "00123456789",
		Decimal: "-12345.67", Boolean: "True", Lower: "lower-case-123",
		Upper: "UPPER-CASE-123", Code: "ABCD1234",
	}
	invalidNumeric := valid
	invalidNumeric.Decimal = "-12345.67x"
	invalidAlpha := valid
	invalidAlpha.Alpha = "Kamran1"
	invalidLower := valid
	invalidLower.Lower = "Lower-case-123"
	invalidUpper := valid
	invalidUpper.Upper = "UPPER-CASE-123x"
	for _, tc := range []struct {
		name  string
		value Text
		want  bool
	}{
		{"valid", valid, true},
		{"invalid-alpha", invalidAlpha, false},
		{"invalid-numeric", invalidNumeric, false},
		{"invalid-lower", invalidLower, false},
		{"invalid-upper", invalidUpper, false},
	} {
		if got := tc.value.IsValid(); got != tc.want {
			b.Fatalf("%s: IsValid()=%t, want %t", tc.name, got, tc.want)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				textCheckResult = tc.value.IsValid()
			}
		})
	}
}

func FuzzComparisonModes(f *testing.F) {
	f.Add("é🙂", int64(9007199254740993), 1.5, true)
	f.Add("\xff", int64(-1), 0.0, false)
	f.Fuzz(func(t *testing.T, text string, exact int64, fraction float64, enabled bool) {
		v := Comparisons{Text: text, Values: []int{0, 2}, Count: 7, Exact: exact, Fraction: fraction, Enabled: enabled, Other: "different"}
		issues := v.ValidateAll()
		if v.IsValid() != (len(issues) == 0) || (v.Validate() == nil) != (len(issues) == 0) {
			t.Fatal("acceptance", issues)
		}
		if len(issues) > 0 && v.Validate() != issues[0] {
			t.Fatal("first error", issues)
		}
	})
}
