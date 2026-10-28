package compare

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

// BenchmarkDecodeOrder changes only the member order of the valid Text body.
// It measures the name-dispatch path after the declaration-order path declines.
func BenchmarkDecodeOrder(b *testing.B) {
	raw := reorderedText(b)
	for _, engine := range []string{"VeloStandard", "VeloGenerated", "GoPlayground"} {
		b.Run(engine, func(b *testing.B) {
			dst := make([]velo.Issue, 0, 32)
			b.ReportAllocs()
			for b.Loop() {
				value := new(rules.Text)
				if engine == "VeloGenerated" {
					if err := value.DecodeJSON(raw); err != nil {
						b.Fatal(err)
					}
				} else if err := json.Unmarshal(raw, value, json.RejectUnknownMembers(true)); err != nil {
					b.Fatal(err)
				}
				if engine == "GoPlayground" {
					dst = playgroundIssues(dst[:0], value)
				} else {
					dst = value.ValidateAll()
				}
			}
			sinkIssues = dst
		})
	}
}

// reorderedText returns the valid Text body with its members in another
// order. It checks that both decoders read the same value from it, and that
// Velo and go-playground report the same issues.
func reorderedText(b *testing.B) []byte {
	b.Helper()
	var body jsontext.Value
	for _, w := range corpus(b) {
		if w.Name == "Text" {
			body = w.Valid
			break
		}
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(body, &fields); err != nil {
		b.Fatal(err)
	}
	names := []string{"code", "upper", "lower", "boolean", "decimal", "digits", "printable", "ascii", "unicode_num", "unicode", "alphanum", "alpha"}
	raw := []byte{'{'}
	for i, name := range names {
		if i > 0 {
			raw = append(raw, ',')
		}
		raw = append(raw, '"')
		raw = append(raw, name...)
		raw = append(raw, '"', ':')
		raw = append(raw, fields[name]...)
	}
	raw = append(raw, '}')
	baseline := new(rules.Text)
	if err := json.Unmarshal(raw, baseline, json.RejectUnknownMembers(true)); err != nil {
		b.Fatal(err)
	}
	generated := new(rules.Text)
	if err := generated.DecodeJSON(raw); err != nil || *generated != *baseline {
		b.Fatal("reordered decode mismatch", err)
	}
	if !slices.Equal(generated.ValidateAll(), playgroundIssues(nil, generated)) {
		b.Fatal("reordered issues mismatch")
	}
	return raw
}
