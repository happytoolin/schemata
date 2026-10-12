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

func TestNestedMapPathPairBuffers(t *testing.T) {
	prefix := velo.Issue{Path: "/prefix", Rule: "keep"}
	for _, start := range []int{0, 1} {
		dst := make([]velo.Issue, start, 8)
		if start > 0 {
			dst[0] = prefix
		}
		for _, keys := range [][2]string{{"first", "item1"}, {"first", "item1"}, {"a/~", "b/~"}, {"\xff界", "\xff名"}, {"", ""}, {"other", "other"}} {
			model := &upstream.Captured331{Levels: map[string]upstream.Captured330{
				keys[0]: {Items: map[string]upstream.Captured329{keys[1]: {Code: "abcd"}, "valid": {Code: "xyz"}}},
			}}
			want := slices.Clone(dst[:start])
			outer := "/Levels/" + velo.EscapePointerToken(keys[0])
			inner := outer + "/Items/" + velo.EscapePointerToken(keys[1])
			if keys[0] == "" {
				want = append(want, velo.Issue{Path: outer, Rule: "required"})
			}
			if keys[1] == "" {
				want = append(want, velo.Issue{Path: inner, Rule: "required"})
			}
			want = append(want, velo.Issue{Path: inner + "/Code", Rule: "len"})
			if model.Check() || model.Validate() != want[start] {
				t.Fatal("acceptance or first issue changed")
			}
			for _, limit := range []int{-1, 0, 1, 2, 3} {
				expected := want
				if limit < 0 {
					expected = want[:start]
				} else if limit > 0 {
					expected = want[:min(len(want), start+limit)]
				}
				dst = model.AppendIssues(dst[:start], limit)
				if !slices.Equal(dst, expected) {
					t.Fatalf("keys %q, start %d, limit %d: %v, want %v", keys, start, limit, dst, expected)
				}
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
