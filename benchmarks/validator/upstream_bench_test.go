package compare

import (
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func upstreamEngineOrder() []string {
	if os.Getenv("VELO_UPSTREAM_PEER_FIRST") == "1" {
		return []string{"GoPlayground", "Velo"}
	}
	return []string{"Velo", "GoPlayground"}
}

func BenchmarkUpstreamRules(b *testing.B) { benchmarkCaptured(b, "rules") }

func BenchmarkUpstreamStructs(b *testing.B) { benchmarkCaptured(b, "structs") }

func BenchmarkUpstreamDurations(b *testing.B) { benchmarkCaptured(b, "durations") }

func BenchmarkUpstreamConditionals(b *testing.B) { benchmarkCaptured(b, "conditionals") }

func BenchmarkUpstreamMaps(b *testing.B) { benchmarkCaptured(b, "maps") }

func BenchmarkUpstreamTimes(b *testing.B) { benchmarkCaptured(b, "times") }

func capturedBenchmarkGroup(c upstream.Case) string {
	if c.Struct {
		return "structs"
	}
	if c.Maps {
		return "maps"
	}
	if c.Times {
		return "times"
	}
	if c.Context {
		return "conditionals"
	}
	if strings.Contains(c.Kind, "time.Duration") {
		return "durations"
	}
	return "rules"
}

func benchmarkCaptured(b *testing.B, group string) {
	groups := map[string][]upstream.Case{}
	for _, c := range upstream.Cases {
		if capturedBenchmarkGroup(c) != group {
			continue
		}
		// A contract case uses another peer configuration, so it is not timed.
		if _, different := upstreamDifferences[c.ID]; different || c.Contract != "" {
			continue
		}
		// A file-system case measures the operating system, so it is not timed.
		if slices.Contains([]string{"file", "filepath", "dir", "dirpath", "uds_exists", "image", "mimetype"}, c.Rule) {
			continue
		}
		if c.Model.Check() != c.Expected {
			b.Fatal("unclassified acceptance difference", c.ID)
		}
		if !slices.Equal(c.Model.AppendIssues(nil, 0), upstreamIssues(nil, c)) {
			continue
		}
		state := "invalid"
		if c.Expected {
			state = "valid"
		}
		name := c.Rule
		if group == "structs" {
			name = c.Function
		}
		groups[name+"/"+state] = append(groups[name+"/"+state], c)
	}
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		cases := groups[name]
		for _, mode := range []string{"Check", "AllIssues"} {
			for _, engine := range upstreamEngineOrder() {
				b.Run(name+"/"+mode+"/"+engine, func(b *testing.B) {
					dst := make([]velo.Issue, 0, 16)
					index := 0
					b.ReportAllocs()
					for b.Loop() {
						c := cases[index%len(cases)]
						if mode == "Check" {
							if engine == "Velo" {
								upstreamBool = c.Model.Check()
							} else {
								upstreamBool = upstreamError(c) == nil
							}
						} else {
							if engine == "Velo" {
								dst = c.Model.AppendIssues(dst[:0], 0)
							} else {
								dst = upstreamIssues(dst[:0], c)
							}
						}
						index++
					}
					sinkIssues = dst
				})
			}
		}
	}
}

func BenchmarkUpstreamCore(b *testing.B) {
	for _, c := range coreCases() {
		if c.difference != "" || c.issuesDiffer {
			continue
		}
		if !slices.Equal(c.model.AppendIssues(nil, 0), playgroundIssues(nil, c.model)) {
			b.Fatal("core diagnostics differ", c.name)
		}
		for _, engine := range upstreamEngineOrder() {
			b.Run(c.name+"/"+engine, func(b *testing.B) {
				dst := make([]velo.Issue, 0, 16)
				b.ReportAllocs()
				for b.Loop() {
					if engine == "Velo" {
						dst = c.model.AppendIssues(dst[:0], 0)
					} else {
						dst = playgroundIssues(dst[:0], c.model)
					}
				}
				sinkIssues = dst
			})
		}
	}
}
