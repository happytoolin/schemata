package compare

import (
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
	"testing"
)

// Keep individual inputs visible when a rotating group hides parser costs.
func BenchmarkAddressCases(b *testing.B) {
	for _, c := range upstream.Cases {
		if c.Rule != "email" && c.Rule != "http_url" {
			continue
		}
		if _, different := upstreamDifferences[c.ID]; different {
			continue
		}
		b.Run(c.Rule+"/"+c.ID, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				upstreamBool = c.Model.IsValid()
			}
		})
	}
}
