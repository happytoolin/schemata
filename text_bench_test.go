package velo

import "testing"

var textProbeResult bool

func BenchmarkTextProbe(b *testing.B) {
	for _, tc := range []struct {
		name string
		fn   func(string) bool
		text string
	}{
		{"lower/ascii-valid", Lowercase, "hello-world-12345"},
		{"lower/ascii-invalid-early", Lowercase, "Hello-world-12345"},
		{"lower/ascii-invalid-late", Lowercase, "hello-world-12345X"},
		{"lower/unicode-valid", Lowercase, "école-東京"},
		{"lower/unicode-invalid", Lowercase, "École-東京"},
		{"upper/ascii-valid", Uppercase, "HELLO-WORLD-12345"},
		{"upper/ascii-invalid-early", Uppercase, "hELLO-WORLD-12345"},
		{"upper/ascii-invalid-late", Uppercase, "HELLO-WORLD-12345x"},
		{"upper/unicode-valid", Uppercase, "ÉCOLE-東京"},
		{"upper/unicode-invalid", Uppercase, "éCOLE-東京"},
		{"numeric/integer", Numeric, "1234567890123456"},
		{"numeric/decimal", Numeric, "+12345678.12345678"},
		{"numeric/long", Numeric, "1234567890123456789012345678901234567890123456789012345678901234"},
		{"numeric/invalid-late", Numeric, "1234567890123456x"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				textProbeResult = tc.fn(tc.text)
			}
		})
	}
}
