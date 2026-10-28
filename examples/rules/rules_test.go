package rules

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"os"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/velotest"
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
				if (issues == nil) != (i == 0) {
					t.Fatal("acceptance", issues)
				}
				velotest.Modes(t, value, issues)
			})
		}
	}
}

func TestComparisonKinds(t *testing.T) {
	good := func() Comparisons {
		return Comparisons{Text: "é🙂", Values: []int{0, 2}, Count: 7, Exact: 9007199254740993, Fraction: 1.5, Enabled: true, Other: "different"}
	}
	value := good()
	velotest.Modes(t, &value, nil)
	velotest.Modes(t, &Comparisons{Text: "\xff\xff", Values: value.Values, Count: 7, Exact: value.Exact, Fraction: 1.5, Enabled: true, Other: "different"}, nil)
	for _, tc := range []struct {
		name, path, rule string
		change           func(*Comparisons)
	}{
		// As in go-playground, each byte of invalid UTF-8 counts as one rune.
		{"invalid UTF-8", "/text", "len", func(v *Comparisons) { v.Text = "\xff\xff\xff" }},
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
			if len(issues) == 0 || issues[0] != want {
				t.Fatal("comparison", issues)
			}
			velotest.Modes(t, &v, issues)
		})
	}
	value.Count = 8 // Both eq and ne fail; ValidateAll must retain both failures.
	velotest.Modes(t, &value, []velo.Issue{{Path: "/count", Rule: "eq"}, {Path: "/count", Rule: "ne"}})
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
		velotest.Modes(t, &v, v.ValidateAll())
	})
}
