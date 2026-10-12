package compare

import (
	"fmt"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

func indexIssueModel(alternate bool) *upstream.Captured9 {
	model := &upstream.Captured9{Errs: make([][]*upstream.Captured6, 3)}
	for i := range model.Errs {
		model.Errs[i] = []*upstream.Captured6{{Name: "ok"}, {}, {}}
		if alternate {
			model.Errs[i][0].Name, model.Errs[i][1].Name = "", "ok"
		}
	}
	model.Errs[2][2] = nil
	if alternate {
		model.Errs = append([][]*upstream.Captured6{nil}, model.Errs...)
	}
	return model
}

func TestIndexIssueBufferReuse(t *testing.T) {
	prefix := velo.Issue{Path: "/prefix", Rule: "keep"}
	dst := make([]velo.Issue, 1, 8)
	dst[0] = prefix
	for _, alternate := range []bool{false, false, true, false} {
		model := indexIssueModel(alternate)
		want := []velo.Issue{prefix}
		for i, row := range model.Errs {
			for j, child := range row {
				path := fmt.Sprintf("/Errs/%d/%d", i, j)
				if child == nil {
					want = append(want, velo.Issue{Path: path, Rule: "required"})
				} else if child.Name == "" {
					want = append(want, velo.Issue{Path: path + "/Name", Rule: "required"})
				}
			}
		}
		for _, limit := range []int{-1, 0, 1, 2, 6, 8} {
			expected := want
			if limit < 0 {
				expected = want[:1]
			} else if limit > 0 && limit < len(want)-1 {
				expected = want[:limit+1]
			}
			got := model.AppendIssues(dst[:1], limit)
			if !slices.Equal(got, expected) {
				t.Fatalf("alternate %t, limit %d: %v, want %v", alternate, limit, got, expected)
			}
		}
	}
}

func BenchmarkIndexIssueBuffers(b *testing.B) {
	first, alternate := indexIssueModel(false), indexIssueModel(true)
	for _, mode := range []string{"reused", "fresh", "wrong_cache", "changing_indices", "prefix", "limit", "negative_limit", "full_capacity"} {
		b.Run(mode, func(b *testing.B) {
			dst := make([]velo.Issue, 0, 8)
			index := 0
			b.ReportAllocs()
			for b.Loop() {
				model, start, limit := first, 0, 0
				switch mode {
				case "fresh":
					dst = nil
				case "wrong_cache":
					dst = dst[:6]
					for i := range dst {
						dst[i] = velo.Issue{Path: "/wrong", Rule: "old"}
					}
				case "changing_indices":
					if index%2 != 0 {
						model = alternate
					}
				case "prefix":
					dst = dst[:1]
					dst[0] = velo.Issue{Path: "/prefix", Rule: "keep"}
					start = 1
				case "limit":
					limit = 2
				case "negative_limit":
					limit = -1
				case "full_capacity":
					dst = dst[:0:0]
				}
				dst = model.AppendIssues(dst[:start], limit)
				index++
			}
			sinkIssues = dst
		})
	}
}
