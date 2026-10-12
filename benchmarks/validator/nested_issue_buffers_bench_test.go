package compare

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

func nestedIssueModel(key string) *upstream.Captured331 {
	return &upstream.Captured331{Levels: map[string]upstream.Captured330{
		key: {Items: map[string]upstream.Captured329{"item1": {Code: "abcd"}, "item2": {Code: "xyz"}}},
	}}
}

func TestNestedIssueBufferReuse(t *testing.T) {
	prefix := velo.Issue{Path: "/prefix", Rule: "keep"}
	dst := []velo.Issue{prefix, {Path: "/old", Rule: "old"}, {Path: "/tail", Rule: "old"}}
	for _, key := range []string{"first", "first", "a/~", "\xff界", "other", "first"} {
		model := nestedIssueModel(key)
		want := []velo.Issue{prefix, {Path: "/Levels/" + velo.EscapePointerToken(key) + "/Items/item1/Code", Rule: "len"}}
		for _, limit := range []int{-1, 0, 1, 2} {
			got := model.AppendIssues(dst[:1], limit)
			if limit < 0 {
				if !slices.Equal(got, want[:1]) {
					t.Fatalf("negative limit changed destination: %v", got)
				}
			} else if !slices.Equal(got, want) {
				t.Fatalf("key %q, limit %d: %v, want %v", key, limit, got, want)
			}
		}
	}
}

func BenchmarkNestedIssueBuffers(b *testing.B) {
	first, other := nestedIssueModel("first"), nestedIssueModel("other")
	for _, mode := range []string{"reused", "fresh", "wrong_cache", "changing_keys", "prefix", "limit", "negative_limit"} {
		b.Run(mode, func(b *testing.B) {
			dst := make([]velo.Issue, 0, 4)
			index := 0
			b.ReportAllocs()
			for b.Loop() {
				model, limit := first, 0
				switch mode {
				case "fresh":
					dst = nil
				case "wrong_cache":
					dst = dst[:1]
					dst[0] = velo.Issue{Path: "/wrong", Rule: "old"}
				case "changing_keys":
					if index%2 != 0 {
						model = other
					}
				case "prefix":
					dst = dst[:1]
					dst[0] = velo.Issue{Path: "/prefix", Rule: "keep"}
				case "limit":
					limit = 1
				case "negative_limit":
					limit = -1
				}
				start := 0
				if mode == "prefix" {
					start = 1
				}
				dst = model.AppendIssues(dst[:start], limit)
				index++
			}
			sinkIssues = dst
		})
	}
}
