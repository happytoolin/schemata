package velo

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCachedIssuePath(t *testing.T) {
	for _, parts := range [][]string{
		nil, {""}, {"/Levels/", "first", "/Items/", "item1", "/Code"},
		{"/test1/", "badtestkey"}, {"", ""}, {"/\xff/", "\xff界~1~0"}, {strings.Repeat("p", 4096), "key"},
		{"/", "a~1b~0", "/", "\xff界"}, {"", "a", "", "b", ""},
		{"/\xff/", "a~1b~0", "/界/", "\xff名", "/Code"},
		{strings.Repeat("p", 4096), "first", strings.Repeat("m", 4096), "second", strings.Repeat("s", 4096)},
	} {
		want := strings.Join(parts, "")
		for _, cached := range []string{"", want, want + "extra", "wrong", "\xff", strings.Replace(want, "/Items/", "/Other/", 1)} {
			storage := []Issue{{Path: "/prefix", Rule: "keep"}, {Path: cached, Rule: "old"}, {Path: "/tail", Rule: "old"}}
			before := slices.Clone(storage)
			for _, dst := range [][]Issue{nil, storage[:0], storage[:1], storage[:1:1], storage} {
				matched := ""
				if len(dst) < cap(dst) && storage[len(dst)].Path == want {
					matched = want
				}
				if got := CachedIssuePath(dst, parts...); got != matched {
					t.Fatalf("parts %q, cached %q, len/cap %d/%d: %q, want %q", parts, cached, len(dst), cap(dst), got, matched)
				}
				if len(parts) == 5 {
					if got := CachedIssuePathPair(dst, parts[0], parts[1], parts[2], parts[3], parts[4]); got != matched {
						t.Fatalf("pair parts %q, cached %q: %q, want %q", parts, cached, got, matched)
					}
				}
				if len(parts) == 2 {
					if got := CachedIssuePathKey(dst, parts[0], parts[1]); got != matched {
						t.Fatalf("key parts %q, cached %q: %q, want %q", parts, cached, got, matched)
					}
				}
				if !slices.Equal(storage, before) {
					t.Fatal("changed destination storage")
				}
			}
		}
	}
}

func FuzzCachedIssuePath(f *testing.F) {
	f.Add("/Levels/", "first", "/Items/", "item1", "/Code", "/Levels/first/Items/item1/Code")
	f.Add("", "\xff", "", "~1", "", "\xff~1extra")
	f.Add("/test1/", "badtestkey", "", "", "", "/test1/badtestkey")
	f.Fuzz(func(t *testing.T, prefix, first, middle, second, suffix, cached string) {
		want := prefix + first + middle + second + suffix
		storage := []Issue{{Path: "/prefix", Rule: "keep"}, {Path: cached, Rule: "old"}}
		before := slices.Clone(storage)
		for _, dst := range [][]Issue{nil, storage[:1], storage[:1:1]} {
			matched := ""
			if len(dst) < cap(dst) && cached == want {
				matched = want
			}
			if got := CachedIssuePath(dst, prefix, first, middle, second, suffix); got != matched {
				t.Fatalf("path %q, want %q", got, matched)
			}
			if got := CachedIssuePathPair(dst, prefix, first, middle, second, suffix); got != matched {
				t.Fatalf("pair path %q, want %q", got, matched)
			}
			keyPath := ""
			if len(dst) < cap(dst) && cached == prefix+first {
				keyPath = cached
			}
			if got := CachedIssuePathKey(dst, prefix, first); got != keyPath {
				t.Fatalf("key path %q, want %q", got, keyPath)
			}
			if !slices.Equal(storage, before) {
				t.Fatal("changed destination storage")
			}
		}
	})
}

func TestPointerIndexPair(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	indices := []int{-maxInt - 1, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 99, 100, maxInt}
	for _, prefix := range []string{"", "/value/", "/é/界/", "/a\xff/", strings.Repeat("/long~0", 128) + "/"} {
		for _, suffix := range []string{"", "/Name", "/a~1b~0+"} {
			for _, first := range indices {
				for _, second := range indices {
					want := prefix + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
					if got := PointerIndexPair(prefix, suffix, first, second); got != want {
						t.Fatalf("PointerIndexPair(%q, %q, %d, %d)=%q, want %q", prefix, suffix, first, second, got, want)
					}
				}
			}
		}
	}
}

func FuzzPointerIndexPair(f *testing.F) {
	for _, indices := range [][2]int{{0, 1}, {9, 9}, {9, 10}, {100, 1024}, {-1, 10}} {
		f.Add("/value/", "/Name", indices[0], indices[1])
	}
	for _, size := range []int{12, 13, 14, 29, 30, 61, 62} {
		f.Add(strings.Repeat("p", size), "", 0, 9)
		f.Add("", strings.Repeat("s", size), 9, 0)
	}
	f.Fuzz(func(t *testing.T, prefix, suffix string, first, second int) {
		want := prefix + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
		if got := PointerIndexPair(prefix, suffix, first, second); got != want {
			t.Fatalf("PointerIndexPair(%q, %q, %d, %d)=%q, want %q", prefix, suffix, first, second, got, want)
		}
	})
}

func TestPointerIndexPairFragmentBounds(t *testing.T) {
	for _, size := range []int{0, 1, 12, 13, 14, 29, 30, 31, 61, 62, 63, 4096} {
		for _, split := range []int{0, size / 2, size} {
			prefix, suffix := strings.Repeat("p", split), strings.Repeat("s", size-split)
			for _, indices := range [][2]int{{0, 0}, {9, 9}, {9, 10}, {-1, 9}} {
				want := prefix + strconv.Itoa(indices[0]) + "/" + strconv.Itoa(indices[1]) + suffix
				if got := PointerIndexPair(prefix, suffix, indices[0], indices[1]); got != want {
					t.Fatalf("fragment bytes %d/%d, indices %v: %q, want %q", split, size-split, indices, got, want)
				}
			}
		}
	}
}

func TestEscapePointerToken(t *testing.T) {
	for _, token := range []string{"", "plain", "~", "/", "~0", "~1", "~/", "a/~.[x]", "é/界", "a\xff~"} {
		want := strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
		if got := EscapePointerToken(token); got != want {
			t.Fatalf("EscapePointerToken(%q)=%q, want %q", token, got, want)
		}
	}
	for _, seed := range []string{"plain", "a/~.[x]", "é/界"} {
		bytes := []byte(seed)
		for i := range bytes {
			original := bytes[i]
			for value := range 256 {
				bytes[i] = byte(value)
				token := string(bytes)
				want := strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
				if got := EscapePointerToken(token); got != want {
					t.Fatalf("EscapePointerToken(%q)=%q, want %q", token, got, want)
				}
			}
			bytes[i] = original
		}
	}
}

func FuzzEscapePointerToken(f *testing.F) {
	for _, token := range []string{"", "plain", "~", "/", "~0", "~1", "a/~.[x]", "é/界", "a\xff~"} {
		f.Add(token)
	}
	f.Fuzz(func(t *testing.T, token string) {
		want := strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
		if got := EscapePointerToken(token); got != want {
			t.Fatalf("EscapePointerToken(%q)=%q, want %q", token, got, want)
		}
	})
}

var pathTokenSink string

func TestReusePointerIndexPair(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, indices := range [][2]int{{0, 1}, {9, 9}, {9, 10}, {100, 1024}, {-1, 9}, {-maxInt - 1, maxInt}} {
		for _, prefix := range []string{"", "/Errs/", "/é/\xff/", strings.Repeat("p", 4096)} {
			for _, suffix := range []string{"", "/Name", strings.Repeat("s", 4096)} {
				want := prefix + strconv.Itoa(indices[0]) + "/" + strconv.Itoa(indices[1]) + suffix
				for _, cached := range []string{"", want, want + "extra", "/wrong", strings.ReplaceAll(want, "/", "~"), "!" + want[1:], want[:len(want)-1] + "!"} {
					storage := []Issue{{Path: "/prefix", Rule: "keep"}, {Path: cached, Rule: "old"}}
					before := slices.Clone(storage)
					for _, dst := range [][]Issue{nil, storage[:1], storage[:1:1]} {
						if got := ReusePointerIndexPair(dst, prefix, suffix, indices[0], indices[1]); got != want {
							t.Fatalf("indices %v: %q, want %q", indices, got, want)
						}
						if !slices.Equal(storage, before) {
							t.Fatal("changed destination storage")
						}
					}
				}
			}
		}
	}
}

func FuzzReusePointerIndexPair(f *testing.F) {
	f.Add("/Errs/", "/Name", 0, 1, "/Errs/0/1/Name")
	f.Add("/\xff/", "", 9, 10, "/wrong")
	f.Add("", "", -1, 9, "0/9")
	f.Fuzz(func(t *testing.T, prefix, suffix string, first, second int, cached string) {
		want := prefix + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
		storage := []Issue{{Path: "/prefix", Rule: "keep"}, {Path: cached, Rule: "old"}}
		before := slices.Clone(storage)
		for _, dst := range [][]Issue{nil, storage[:1], storage[:1:1]} {
			if got := ReusePointerIndexPair(dst, prefix, suffix, first, second); got != want {
				t.Fatalf("path %q, want %q", got, want)
			}
			if !slices.Equal(storage, before) {
				t.Fatal("changed destination storage")
			}
		}
	})
}

func BenchmarkPointerIndexPairs(b *testing.B) {
	for _, input := range []struct{ name, prefix, suffix string }{
		{"empty", "", ""}, {"field", "/value/", ""}, {"child", "/value/", "/Name"},
		{"unicode", "/é/界/", "/名"}, {"invalid_utf8", "/a\xff/", "/b\xff"},
		{"prefix_12", strings.Repeat("p", 12), ""}, {"prefix_13", strings.Repeat("p", 13), ""},
		{"prefix_14", strings.Repeat("p", 14), ""}, {"suffix_13", "", strings.Repeat("s", 13)},
		{"suffix_14", "", strings.Repeat("s", 14)},
		{"split_13", strings.Repeat("p", 6), strings.Repeat("s", 7)},
		{"split_14", strings.Repeat("p", 7), strings.Repeat("s", 7)},
		{"long", strings.Repeat("/long~0", 128), "/Name"},
	} {
		for _, indices := range [][2]int{{0, 9}, {9, 10}, {100, 1024}, {-1, 9}} {
			b.Run(fmt.Sprintf("%s/%d_%d", input.name, indices[0], indices[1]), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					pathTokenSink = PointerIndexPair(input.prefix, input.suffix, indices[0], indices[1])
				}
			})
		}
	}
}

func BenchmarkPointerTokens(b *testing.B) {
	for _, input := range []struct{ name, token string }{
		{"empty", ""}, {"short", "ok"}, {"plain", "toolong"}, {"unicode", "é界"},
		{"slash", "a/b"}, {"tilde", "a~b"}, {"both", "a/~.[x]"},
		{"long", strings.Repeat("plain", 128)}, {"long_escaped", strings.Repeat("a/~", 128)},
	} {
		for _, method := range []struct {
			name string
			fn   func(string) string
		}{
			{"Legacy", func(token string) string {
				return strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
			}},
			{"Velo", EscapePointerToken},
		} {
			b.Run(input.name+"/"+method.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					pathTokenSink = method.fn(input.token)
				}
			})
		}
	}
}
