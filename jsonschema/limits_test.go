package jsonschema

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

// TestEvaluationLimit checks that a walk stops with evaluationLimit when its
// work passes the budget of the body, and that every result mode agrees at
// the limit. Without the budget, the first case runs for hours, and the
// second reads its body once for each of its 5000 levels.
func TestEvaluationLimit(t *testing.T) {
	// Each level applies the next level twice, so level 40 would be applied
	// 2^40 times.
	var fanout strings.Builder
	fanout.WriteString(`{"$id":"https://example.com/fanout","$ref":"#/$defs/a0","$defs":{`)
	for i := range 40 {
		fmt.Fprintf(&fanout, `"a%d":{"allOf":[{"$ref":"#/$defs/a%d"},{"$ref":"#/$defs/a%d"}]},`, i, i+1, i+1)
	}
	fanout.WriteString(`"a40":{"type":"integer"}}}`)
	// Each anyOf reads its value again, so a deep body is read once for each
	// level.
	tree := `{"anyOf":[{"type":"array","items":{"$ref":"#"}},{"type":"null"}]}`
	nested := func(depth int) string { return strings.Repeat("[", depth) + "null" + strings.Repeat("]", depth) }
	for _, c := range []struct {
		name, schema, body string
		want               []velo.Issue
	}{
		{"exponential schema", fanout.String(), `1`, []velo.Issue{{Rule: "evaluationLimit"}}},
		{"deep composition", tree, nested(5000), []velo.Issue{{Rule: "evaluationLimit"}}},
		{"moderate composition", tree, nested(200), nil},
		// The issues before the limit stay.
		{"issue before the limit", `{"properties":{"a":{"type":"string"},"b":{"$ref":"#/$defs/x"}},"$defs":{"x":` + fanout.String() + `}}`, `{"a":1,"b":1}`, []velo.Issue{{Path: "/a", Rule: "type"}, {Path: "/b", Rule: "evaluationLimit"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := mustCompile(t, c.schema)
			got := assertJSONModes(t, s, []byte(c.body), c.want == nil)
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v; want %v", got, c.want)
			}
		})
	}
	// Each match fails after about 2^20 / 2 steps, under the step limit of one
	// match. The steps of all matches spend the budget, so the walk stops after
	// a few items, not after 400.
	t.Run("many slow matches", func(t *testing.T) {
		s := mustCompile(t, `{"items":{"pattern":"^(a|aa)+\\1c$"}}`)
		item := `"` + strings.Repeat("a", 20) + `"`
		body := "[" + strings.Repeat(item+",", 399) + item + "]"
		got := assertJSONModes(t, s, []byte(body), false)
		if len(got) == 0 || len(got) > 20 || got[len(got)-1].Rule != "evaluationLimit" {
			t.Errorf("got %v; want a few pattern issues, then evaluationLimit", got)
		}
	})
	// Each object spends the length of the presence list, so a long
	// dependentRequired list and many small objects stop at the budget.
	t.Run("long presence list", func(t *testing.T) {
		names := make([]string, 20000)
		for i := range names {
			names[i] = fmt.Sprintf(`"k%d":[]`, i)
		}
		s := mustCompile(t, `{"items":{"dependentRequired":{`+strings.Join(names, ",")+`}}}`)
		body := "[" + strings.Repeat("{},", 39999) + "{}]"
		got := assertJSONModes(t, s, []byte(body), false)
		if len(got) != 1 || got[0].Rule != "evaluationLimit" {
			t.Errorf("got %v; want one evaluationLimit issue", got)
		}
	})
}

// TestContentEvaluationLimit checks that the content check spends the work
// budget when it reads a member or item again. Without the budget, a body
// nested 9000 levels deep takes seconds.
func TestContentEvaluationLimit(t *testing.T) {
	s, err := assertContent.Compile([]byte(`{"properties":{"n":{"$ref":"#"}},"contentEncoding":"base64"}`))
	if err != nil {
		t.Fatal(err)
	}
	nested := func(depth int, leaf string) []byte {
		return []byte(strings.Repeat(`{"n":`, depth) + leaf + strings.Repeat("}", depth))
	}
	if got := s.ValidateContent(nested(100, `"!"`)); len(got) != 1 || got[0].Rule != "contentEncoding" {
		t.Errorf("depth 100: got %v; want one contentEncoding issue", got)
	}
	got := s.ValidateContent(nested(9000, `"!"`))
	if len(got) != 1 || got[0].Rule != "evaluationLimit" {
		t.Errorf("depth 9000: got %v; want one evaluationLimit issue", got)
	}
}

// TestPathLimit checks that a long member name above many schemas stops the
// compile, because each schema path holds the name. Without the limit, this
// 176 KB schema makes about 2 GB of paths.
func TestPathLimit(t *testing.T) {
	schema := func(n int) []byte {
		return []byte(`{"properties":{"` + strings.Repeat("a", 8*n) + `":{"allOf":[` + strings.Repeat("{},", n-1) + `{}]}}}`)
	}
	if _, err := Compile(schema(500)); err != nil {
		t.Errorf("n=500: %v", err)
	}
	if _, err := Compile(schema(16000)); err == nil || !strings.Contains(err.Error(), "schema paths need more than") {
		t.Errorf("n=16000: got %v; want the path limit error", err)
	}
}
