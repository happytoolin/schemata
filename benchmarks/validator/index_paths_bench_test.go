package compare

import (
	"fmt"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/fixtures"
)

func BenchmarkNestedIndexPaths(b *testing.B) {
	for _, indices := range [][2]int{{0, 0}, {0, 9}, {9, 9}, {0, 10}, {10, 10}, {0, 99}, {99, 99}, {0, 100}, {100, 100}, {0, 1024}, {1024, 1024}} {
		for _, state := range []string{"valid", "invalid"} {
			model := indexGrid(b, indices, state)
			for _, mode := range []string{"Check", "AllIssues"} {
				b.Run(fmt.Sprintf("%d_%d/%s/%s", indices[0], indices[1], state, mode), func(b *testing.B) {
					dst := make([]velo.Issue, 0, 1)
					b.ReportAllocs()
					for b.Loop() {
						if mode == "Check" {
							upstreamBool = model.IsValid()
						} else {
							dst = model.ValidateAll()
						}
					}
					sinkIssues = dst
				})
			}
		}
	}
}

// indexGrid returns a grid whose row indices[0] has items up to column
// indices[1]. In the invalid state, the item at the indices has no name. It
// checks the issues of the grid.
func indexGrid(b *testing.B, indices [2]int, state string) *fixtures.ItemGrid {
	b.Helper()
	values := make([][]*fixtures.Item, indices[0]+1)
	inner := make([]*fixtures.Item, indices[1]+1)
	for i := range inner {
		inner[i] = new(fixtures.Item{Name: "ok"})
	}
	if state == "invalid" {
		inner[indices[1]].Name = ""
	}
	values[indices[0]] = inner
	model := &fixtures.ItemGrid{Value: values}
	issues := model.ValidateAll()
	if state == "invalid" {
		if len(issues) != 1 || issues[0] != (velo.Issue{Path: fmt.Sprintf("/value/%d/%d/Name", indices[0], indices[1]), Rule: "required"}) {
			b.Fatalf("incorrect index path: %v", issues)
		}
	} else if len(issues) != 0 {
		b.Fatalf("valid input has issues: %v", issues)
	}
	return model
}
