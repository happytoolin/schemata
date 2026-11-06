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
}
