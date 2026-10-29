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
	groups := capturedBenchmarkCases(b, group)
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		cases := groups[name]
		for _, mode := range []string{"Check", "AllIssues"} {
			for _, engine := range upstreamEngineOrder() {
				b.Run(name+"/"+mode+"/"+engine, func(b *testing.B) {
					runCaptured(b, cases, mode, engine)
				})
			}
		}
	}
}

// capturedBenchmarkCases returns the timed cases of group by rule, or by
// test function for structs, and by state. It skips contract cases,
// file-system cases, and cases whose issues differ.
func capturedBenchmarkCases(b *testing.B, group string) map[string][]upstream.Case {
	b.Helper()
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
		if c.Model.IsValid() != c.Expected {
			b.Fatal("unclassified acceptance difference", c.ID)
		}
		if !slices.Equal(c.Model.ValidateAll(), upstreamIssues(c)) {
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
	return groups
}

// runCaptured times one mode and engine on the cases in turn. In the
// AllIssues mode, each engine returns its own result: Velo issues, or the
// go-playground error. The conversion of go-playground errors is not timed.
func runCaptured(b *testing.B, cases []upstream.Case, mode, engine string) {
	var dst []velo.Issue
	var err error
	index := 0
	b.ReportAllocs()
	for b.Loop() {
		c := cases[index%len(cases)]
		switch mode {
		case "Check":
			if engine == "Velo" {
				upstreamBool = c.Model.IsValid()
			} else {
				upstreamBool = upstreamError(c) == nil
			}
		default:
			if engine == "Velo" {
				dst = c.Model.ValidateAll()
			} else {
				err = upstreamError(c)
			}
		}
		index++
	}
	sinkIssues, sinkError = dst, err
}

func BenchmarkUpstreamCore(b *testing.B) {
	for _, c := range coreCases() {
		if c.difference != "" || c.issuesDiffer {
			continue
		}
		if !slices.Equal(c.model.ValidateAll(), playgroundIssues(c.model)) {
			b.Fatal("core diagnostics differ", c.name)
		}
		for _, engine := range upstreamEngineOrder() {
			b.Run(c.name+"/"+engine, func(b *testing.B) {
				var dst []velo.Issue
				var err error
				b.ReportAllocs()
				for b.Loop() {
					if engine == "Velo" {
						dst = c.model.ValidateAll()
					} else {
						err = validate.Struct(c.model)
					}
				}
				sinkIssues, sinkError = dst, err
			})
		}
	}
}
