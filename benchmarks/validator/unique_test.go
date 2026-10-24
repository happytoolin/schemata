package compare

import (
	"math"
	"strconv"
	"testing"

	"github.com/happytoolin/velo"
)

// FuzzUniqueValues compares unique on float slices and arrays, on slices
// of integer pointers, and on slices and maps of any values. go-playground
// panics on a nil pointer element, so no pointer is nil. It also panics on an
// any value that Go cannot compare, where Velo rejects the input.
func FuzzUniqueValues(f *testing.F) {
	f.Add([]byte{0, 1, 2})
	f.Add([]byte{0, 1, 2, 2})
	f.Add([]byte{2, 2, 3, 3})
	f.Add([]byte{1, 13, 1})
	f.Add([]byte{7})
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
		dynamic := make([]any, len(data))
		entries := make(map[int]any, len(data))
		for i, b := range data {
			dynamic[i] = dynamicValue(b)
			entries[i] = dynamic[i]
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
			{"any", velo.UniqueAny(dynamic), dynamic},
			{"map any", velo.UniqueMapAny(entries), entries},
		} {
			if want := playgroundUnique(tc.want); tc.velo != want {
				t.Fatalf("%s %v: velo=%v playground=%v", tc.name, data, tc.velo, want)
			}
		}
	})
}

// playgroundUnique reports a panic of go-playground as a failed rule.
func playgroundUnique(value any) (unique bool) {
	defer func() {
		if recover() != nil {
			unique = false
		}
	}()
	return validate.Var(value, "unique") == nil
}

// dynamicValue maps a byte to values of different dynamic types. Equal
// numbers of different types are distinct, and a slice or map value cannot
// be compared.
func dynamicValue(b byte) any {
	n := int(b / 12 % 4)
	switch b % 12 {
	case 0:
		return nil
	case 1:
		return n
	case 2:
		return int64(n)
	case 3:
		return strconv.Itoa(n)
	case 4:
		return n%2 == 0
	case 5:
		return float64(n)
	case 6:
		return math.NaN()
	case 7:
		return []byte{b}
	case 8:
		return [1]int{n}
	case 9:
		return struct{ N int }{n}
	case 10:
		return map[string]int{}
	default:
		return float32(n)
	}
}
