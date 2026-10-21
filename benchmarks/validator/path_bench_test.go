package compare

import (
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

func BenchmarkMapPathKeys(b *testing.B) {
	for _, input := range []struct{ name, key string }{
		{"empty", ""}, {"plain", "toolong"}, {"slash", "a/b"}, {"tilde", "a~b"},
		{"both", "a/~.[x]"}, {"unicode", "é/界"}, {"invalid_utf8", "a\xff~"},
		{"long", strings.Repeat("plain", 128)}, {"long_escaped", strings.Repeat("a/~", 128)},
	} {
		model := &rules.MapEntries{Values: map[string]string{input.key: ""}, Tail: "ok"}
		for _, mode := range []string{"Check", "AllIssues"} {
			b.Run(input.name+"/"+mode, func(b *testing.B) {
				dst := make([]velo.Issue, 0, 4)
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
