package compare

import (
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/fixtures"
)

func BenchmarkFixedMapKeys(b *testing.B) {
	for _, input := range []struct {
		name  string
		value map[int]int
	}{
		{"nil", nil},
		{"empty", map[int]int{}},
		{"matching", map[int]int{3: 4}},
		{"wrong_singleton", map[int]int{2: 4}},
		{"two_keys", map[int]int{2: 4, 3: 4}},
		{"three_keys", map[int]int{1: 4, 2: 4, 3: 4}},
	} {
		model := &fixtures.KeyOnlyMap{Value: input.value}
		for _, mode := range []string{"Check", "Validate", "AllIssues"} {
			b.Run(input.name+"/"+mode, func(b *testing.B) {
				dst := make([]velo.Issue, 0, 3)
				b.ReportAllocs()
				for b.Loop() {
					switch mode {
					case "Check":
						upstreamBool = model.Check()
					case "Validate":
						sinkError = model.Validate()
					case "AllIssues":
						dst = model.AppendIssues(dst[:0], 0)
					}
				}
				sinkIssues = dst
			})
		}
	}
}
