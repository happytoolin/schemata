package compare

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

func mapKeyIssueModel(key string, integer int) *upstream.Captured149 {
	return &upstream.Captured149{
		Test1: map[string]string{key: "badtestvalue", "testkey": "testval"},
		Test2: map[int]int{integer: 11, 3: 4},
		Test3: map[int]int{3: 4},
	}
}

func TestMapKeyIssueBufferReuse(t *testing.T) {
	prefix := velo.Issue{Path: "/prefix", Rule: "keep"}
	dst := make([]velo.Issue, 1, 8)
	dst[0] = prefix
	for i, input := range []struct{ key, path string }{
		{"badtestkey", "/test1/badtestkey"}, {"badtestkey", "/test1/badtestkey"},
		{"a/~", "/test1/a~1~0"}, {"\xff界", "/test1/\xff界"}, {"z", "/test1/z"},
		{strings.Repeat("long", 1024), "/test1/" + strings.Repeat("long", 1024)},
	} {
		integer := 10 + i
		model := mapKeyIssueModel(input.key, integer)
		integerPath := "/test2/" + strconv.Itoa(integer)
		want := []velo.Issue{prefix,
			{Path: input.path, Rule: "eq"}, {Path: input.path, Rule: "eq"},
			{Path: integerPath, Rule: "eq"}, {Path: integerPath, Rule: "eq"},
		}
		if model.Check() || model.Validate() != want[1] {
			t.Fatal("acceptance or first issue changed")
		}
		for _, limit := range []int{-1, 0, 1, 2, 4, 8} {
			expected := want
			if limit < 0 {
				expected = want[:1]
			} else if limit > 0 && limit < len(want)-1 {
				expected = want[:limit+1]
			}
			got := model.AppendIssues(dst[:1], limit)
			if !slices.Equal(got, expected) {
				t.Fatalf("key %q, limit %d: %v, want %v", input.key, limit, got, expected)
			}
		}
		model.Test1[input.key], model.Test2[integer] = "testval", 4
		expected := []velo.Issue{prefix, want[1], want[3]}
		if got := model.AppendIssues(dst[:1], 0); !slices.Equal(got, expected) {
			t.Fatalf("changed values: %v, want %v", got, expected)
		}
	}
}

func TestMapKeyIssueSpareStorage(t *testing.T) {
	prefix := velo.Issue{Path: "/prefix", Rule: "keep"}
	for _, input := range []struct{ key, path string }{
		{"badtestkey", "/test1/badtestkey"}, {"a/~", "/test1/a~1~0"}, {"\xff界", "/test1/\xff界"},
	} {
		for _, start := range []int{0, 1} {
			for spare := range 4 {
				for _, cached := range []string{"", "/wrong", input.path} {
					storage := make([]velo.Issue, start+spare)
					if start > 0 {
						storage[0] = prefix
					}
					seed := velo.Issue{Path: cached, Rule: "old"}
					if spare > 1 {
						storage[start+1] = seed
					}
					want := append(slices.Clone(storage[:start]), velo.Issue{Path: input.path, Rule: "eq"})
					got := mapKeyIssueModel(input.key, 10).AppendIssues(storage[:start], 1)
					if !slices.Equal(got, want) {
						t.Fatalf("key %q, start %d, spare %d: %v, want %v", input.key, start, spare, got, want)
					}
					if spare > 1 && storage[start+1] != seed {
						t.Fatal("changed adjacent storage after reaching the issue limit")
					}
				}
			}
		}
	}
}

func BenchmarkMapKeyIssueBuffers(b *testing.B) {
	first, alternate := mapKeyIssueModel("badtestkey", 10), mapKeyIssueModel("otherbadkey", 11)
	for _, mode := range []string{"reused", "fresh", "wrong_cache", "changing_keys", "prefix", "limit", "negative_limit", "full_capacity"} {
		b.Run(mode, func(b *testing.B) {
			dst := make([]velo.Issue, 0, 8)
			index := 0
			b.ReportAllocs()
			for b.Loop() {
				model, start, limit := first, 0, 0
				switch mode {
				case "fresh":
					dst = nil
				case "wrong_cache":
					dst = dst[:4]
					for i := range dst {
						dst[i] = velo.Issue{Path: "/wrong", Rule: "old"}
					}
				case "changing_keys":
					if index%2 != 0 {
						model = alternate
					}
				case "prefix":
					dst = dst[:1]
					dst[0] = velo.Issue{Path: "/prefix", Rule: "keep"}
					start = 1
				case "limit":
					limit = 2
				case "negative_limit":
					limit = -1
				case "full_capacity":
					dst = dst[:0:0]
				}
				dst = model.AppendIssues(dst[:start], limit)
				index++
			}
			sinkIssues = dst
		})
	}
}
