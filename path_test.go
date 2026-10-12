package velo

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestJoinPointerPath(t *testing.T) {
	for _, parts := range [][]string{
		nil, {}, {""}, {"single"}, {"", "", ""},
		{"/test1/", "badtestkey"}, {"/Levels/", "first", "/Items/", "item1", "/Code"},
		{"/é/", "界", "/名"}, {"/a\xff/", "b\x00", "/c\xff"},
	} {
		if got, want := JoinPointerPath(parts...), strings.Join(parts, ""); got != want {
			t.Fatalf("JoinPointerPath(%q)=%q, want %q", parts, got, want)
		}
	}
	for _, size := range []int{0, 1, 15, 16, 17, 31, 32, 33, 63, 64, 65, 4096} {
		text := strings.Repeat("x", size)
		for _, split := range []int{0, size / 2, size} {
			parts := []string{text[:split], "", text[split:]}
			if got := JoinPointerPath(parts...); got != text {
				t.Fatalf("length %d, split %d: %q, want %q", size, split, got, text)
			}
		}
	}
}

func FuzzJoinPointerPath(f *testing.F) {
	for _, size := range []int{0, 1, 15, 16, 17, 31, 32, 33, 63, 64, 65} {
		f.Add(strings.Repeat("p", size), "", "/s")
	}
	f.Add("/é/", "界\xff", "/名\x00")
	f.Fuzz(func(t *testing.T, prefix, key, suffix string) {
		parts := []string{prefix, "", key, "", suffix}
		if got, want := JoinPointerPath(parts...), strings.Join(parts, ""); got != want {
			t.Fatalf("JoinPointerPath(%q)=%q, want %q", parts, got, want)
		}
	})
}

func TestPointerIndexPair(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	indices := []int{-maxInt - 1, -1, 0, 1, 9, 10, 99, 100, maxInt}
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
