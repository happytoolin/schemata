package compare

import (
	"fmt"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

func BenchmarkMapSizes(b *testing.B) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64, 1024} {
		for _, state := range []string{"valid", "invalid"} {
			model := mapEntries(size, state)
			for _, mode := range []string{"Check", "AllIssues"} {
				b.Run(fmt.Sprintf("%d/%s/%s", size, state, mode), func(b *testing.B) {
					dst := make([]velo.Issue, 0, size+1)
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

// mapEntries returns a model with size entries. Each entry of the invalid
// state is empty.
func mapEntries(size int, state string) *rules.MapEntries {
	model := &rules.MapEntries{Values: make(map[string]string, size), Tail: "ok"}
	for i := range size {
		value := "value"
		if state == "invalid" {
			value = ""
		}
		model.Values[fmt.Sprintf("%04d", i)] = value
	}
	return model
}
