package compare

import (
	"math"
	"testing"

	"github.com/happytoolin/velo"
)

// FuzzUniqueValues compares unique on float slices and arrays and on slices
// of integer pointers. go-playground panics on a nil element, so no pointer is
// nil.
func FuzzUniqueValues(f *testing.F) {
	f.Add([]byte{0, 1, 2})
	f.Add([]byte{0, 1, 2, 2})
	f.Add([]byte{2, 2, 3, 3})
	long := make([]byte, 40)
	for i := range long {
		long[i] = byte(64 + i)
	}
	f.Add(long)
	special := []float64{0, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1), 1, 1.5, -1}
	f.Fuzz(func(t *testing.T, data []byte) {
		floats := make([]float64, len(data))
		small := make([]float32, len(data))
		pointers := make([]*int, len(data))
		for i, b := range data {
			floats[i] = float64(b)
			if b < 64 {
				floats[i] = special[b%8]
			}
			small[i] = float32(floats[i])
			pointers[i] = new(int(b % 16))
		}
		var array [4]float64
		copy(array[:], floats)
		for _, tc := range []struct {
			name string
			velo bool
			want any
		}{
			{"float64", velo.Unique(floats), floats},
			{"float32", velo.Unique(small), small},
			{"array", velo.Unique(array[:]), array},
			{"pointers", velo.UniquePointers(pointers), pointers},
		} {
			if want := validate.Var(tc.want, "unique") == nil; tc.velo != want {
				t.Fatalf("%s %v: velo=%v playground=%v", tc.name, data, tc.velo, want)
			}
		}
	})
}
