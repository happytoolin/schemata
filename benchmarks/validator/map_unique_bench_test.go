package compare

import (
	"fmt"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

func BenchmarkMapUniqueCases(b *testing.B) {
	for _, c := range upstream.Cases {
		if c.Rule != "unique" || capturedBenchmarkGroup(c) != "maps" {
			continue
		}
		if _, different := upstreamDifferences[c.ID]; different {
			continue
		}
		b.Run(c.ID, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				upstreamBool = c.Model.IsValid()
			}
		})
	}
}

func BenchmarkMapPointerSizes(b *testing.B) {
	for _, size := range []int{0, 1, 8, 9, 64, 1024} {
		for _, state := range []string{"valid", "invalid"} {
			values := make(map[int]*int, size)
			for i := range size {
				values[i] = new(i)
			}
			if size > 1 && state == "invalid" {
				values[size-1] = new(0)
			}
			b.Run(fmt.Sprintf("%d/%s", size, state), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					upstreamBool = velo.UniqueMapPointers(values)
				}
			})
		}
	}
}
