package compare

import (
	"fmt"
	"testing"

	"github.com/happytoolin/velo/examples/rules"
)

func BenchmarkEnumSizes(b *testing.B) {
	for _, c := range []struct {
		size  int
		check func(code string) bool
	}{
		{4, func(code string) bool { return (&rules.Enum4{Code: code}).IsValid() }},
		{8, func(code string) bool { return (&rules.Enum8{Code: code}).IsValid() }},
		{16, func(code string) bool { return (&rules.Enum16{Code: code}).IsValid() }},
		{64, func(code string) bool { return (&rules.Enum64{Code: code}).IsValid() }},
	} {
		for _, input := range []struct{ name, code string }{{"first", "AED"}, {"none", "ZZZ"}} {
			b.Run(fmt.Sprintf("%d/%s", c.size, input.name), func(b *testing.B) {
				for b.Loop() {
					upstreamBool = c.check(input.code)
				}
			})
		}
	}
	for _, code := range []int{0, 1} {
		b.Run(fmt.Sprintf("number64/%d", code), func(b *testing.B) {
			for b.Loop() {
				upstreamBool = (&rules.NumberEnum64{Code: code}).IsValid()
			}
		})
	}
}
