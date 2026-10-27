package compare

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

func BenchmarkMapKeyCases(b *testing.B) {
	for _, c := range upstream.Cases {
		if c.Function != "TestKeys" {
			continue
		}
		if _, different := upstreamDifferences[c.ID]; different {
			continue
		}
		if c.Model.IsValid() != c.Expected || !slices.Equal(c.Model.ValidateAll(), upstreamIssues(nil, c)) {
			b.Fatal("unclassified map-key difference", c.ID)
		}
		for _, mode := range []string{"Check", "AllIssues"} {
			b.Run(c.ID+"/"+mode, func(b *testing.B) {
				dst := make([]velo.Issue, 0, 16)
				b.ReportAllocs()
				for b.Loop() {
					if mode == "Check" {
						upstreamBool = c.Model.IsValid()
					} else {
						dst = c.Model.ValidateAll()
					}
				}
				sinkIssues = dst
			})
		}
	}
}
