package compare

import (
	"fmt"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

func BenchmarkMapPathLengths(b *testing.B) {
	for _, size := range []int{0, 1, 15, 16, 17, 23, 24, 25, 31, 32, 33, 64, 1024} {
		for _, escaped := range []bool{false, true} {
			key := strings.Repeat("x", size)
			if escaped {
				key = strings.Repeat("/", size)
			}
			model := &rules.MapEntries{Values: map[string]string{key: ""}, Tail: "ok"}
			for _, mode := range []string{"Check", "AllIssues"} {
				b.Run(fmt.Sprintf("%d/escaped_%t/%s", size, escaped, mode), func(b *testing.B) {
					dst := make([]velo.Issue, 0, 2)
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
