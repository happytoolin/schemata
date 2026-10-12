package velo

import (
	"strconv"
	"strings"
	"testing"
)

func TestPointerIndexPair(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	indices := []int{-maxInt - 1, -1, 0, 1, 9, 10, 99, 100, maxInt}
	for _, prefix := range []string{"", "/value", "/é/界", "/a\xff", strings.Repeat("/long~0", 128)} {
		for _, suffix := range []string{"", "/Name", "/a~1b~0+"} {
			for _, first := range indices {
				for _, second := range indices {
					want := prefix + "/" + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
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
		f.Add("/value", "/Name", indices[0], indices[1])
	}
	f.Fuzz(func(t *testing.T, prefix, suffix string, first, second int) {
		want := prefix + "/" + strconv.Itoa(first) + "/" + strconv.Itoa(second) + suffix
		if got := PointerIndexPair(prefix, suffix, first, second); got != want {
			t.Fatalf("PointerIndexPair(%q, %q, %d, %d)=%q, want %q", prefix, suffix, first, second, got, want)
		}
	})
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
