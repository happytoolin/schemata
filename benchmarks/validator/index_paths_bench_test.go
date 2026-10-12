package compare

import (
	"fmt"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

func BenchmarkNestedIndexPaths(b *testing.B) {
	for _, indices := range [][2]int{{0, 0}, {0, 9}, {9, 9}, {0, 10}, {10, 10}, {0, 99}, {99, 99}, {0, 100}, {100, 100}, {0, 1024}, {1024, 1024}} {
		for _, state := range []string{"valid", "invalid"} {
			values := make([][]*upstream.Captured6, indices[0]+1)
			inner := make([]*upstream.Captured6, indices[1]+1)
			for i := range inner {
				inner[i] = new(upstream.Captured6{Name: "ok"})
			}
			if state == "invalid" {
				inner[indices[1]].Name = ""
			}
			values[indices[0]] = inner
			model := &upstream.Rule024{Value: values}
			issues := model.AppendIssues(nil, 0)
			if state == "invalid" {
				if len(issues) != 1 || issues[0] != (velo.Issue{Path: fmt.Sprintf("/value/%d/%d/Name", indices[0], indices[1]), Rule: "required"}) {
					b.Fatalf("incorrect index path: %v", issues)
				}
			} else if len(issues) != 0 {
				b.Fatalf("valid input has issues: %v", issues)
			}
			for _, mode := range []string{"Check", "AllIssues"} {
				b.Run(fmt.Sprintf("%d_%d/%s/%s", indices[0], indices[1], state, mode), func(b *testing.B) {
					dst := make([]velo.Issue, 0, 1)
					b.ReportAllocs()
					for b.Loop() {
						if mode == "Check" {
							upstreamBool = model.Check()
						} else {
							dst = model.AppendIssues(dst[:0], 0)
						}
					}
					sinkIssues = dst
				})
			}
		}
	}
}
