package velo

import (
	"strings"
	"testing"
)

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
