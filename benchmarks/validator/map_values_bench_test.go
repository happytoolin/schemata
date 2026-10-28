package compare

import (
	"fmt"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/mapvalue"
)

func mapValueModels(size int, invalid bool) []struct {
	name  string
	model velo.Validator
} {
	small := &mapvalue.SmallMap{Values: make(map[string]mapvalue.SmallValue, size)}
	boundary := &mapvalue.BoundaryMap{Values: make(map[string]mapvalue.BoundaryValue, size)}
	large := &mapvalue.LargeMap{Values: make(map[string]mapvalue.LargeValue, size)}
	keys := &mapvalue.LargeKeyMap{Values: make(map[string]mapvalue.LargeValue, size)}
	for i := range size {
		key, code := fmt.Sprintf("%04d", i), "abc"
		if invalid {
			code = "abcd"
		}
		small.Values[key] = mapvalue.SmallValue{Code: code}
		boundary.Values[key] = mapvalue.BoundaryValue{Code: code, First: int64(i), Second: int64(size - i)}
		large.Values[key] = mapvalue.LargeValue{Code: code}
		keys.Values[key] = mapvalue.LargeValue{Code: code}
	}
	return []struct {
		name  string
		model velo.Validator
	}{{"small", small}, {"boundary", boundary}, {"large", large}, {"large_key_rule", keys}}
}

func TestMapValueCopyModes(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64} {
		for _, invalid := range []bool{false, true} {
			for _, input := range mapValueModels(size, invalid) {
				want := mapValueIssues(input.name, size, invalid)
				if got := verifyModes(t, input.model); !slices.Equal(got, want) {
					t.Fatalf("%s size %d invalid %t: %v, want %v", input.name, size, invalid, got, want)
				}
			}
		}
	}
}

// mapValueIssues returns the issues of the model name from mapValueModels.
func mapValueIssues(name string, size int, invalid bool) []velo.Issue {
	var want []velo.Issue
	for i := range size {
		path := fmt.Sprintf("/values/%04d", i)
		if name == "large_key_rule" {
			want = append(want, velo.Issue{Path: path, Rule: "max"})
		}
		if invalid {
			want = append(want, velo.Issue{Path: path + "/code", Rule: "len"})
		}
	}
	return want
}

func BenchmarkMapValueCopies(b *testing.B) {
	for _, size := range []int{0, 1, 2, 3, 8, 9, 64} {
		for _, invalid := range []bool{false, true} {
			benchmarkMapValues(b, size, invalid)
		}
	}
}

// benchmarkMapValues times each mode on the models of mapValueModels.
func benchmarkMapValues(b *testing.B, size int, invalid bool) {
	for _, input := range mapValueModels(size, invalid) {
		for _, mode := range []string{"Check", "Validate", "AllIssues"} {
			b.Run(fmt.Sprintf("%s/%d/invalid_%t/%s", input.name, size, invalid, mode), func(b *testing.B) {
				dst := make([]velo.Issue, 0, size*2)
				b.ReportAllocs()
				for b.Loop() {
					switch mode {
					case "Check":
						upstreamBool = input.model.IsValid()
					case "Validate":
						sinkError = input.model.Validate()
					case "AllIssues":
						dst = input.model.ValidateAll()
					}
				}
				sinkIssues = dst
			})
		}
	}
}
