package velo

import (
	"math"
	"testing"
)

func TestMapUniqueness(t *testing.T) {
	for _, values := range []map[string]int{nil, {}, {"a": 0}, {"a": 0, "b": 1}} {
		if !UniqueMapValues(values) {
			t.Fatal("distinct values rejected", values)
		}
	}
	if UniqueMapValues(map[int]bool{1: false, 2: false}) {
		t.Fatal("duplicate zero values accepted")
	}
	if !UniqueMapValues(map[int]float64{1: math.NaN(), 2: math.NaN()}) {
		t.Fatal("NaNs compare unequal")
	}
	for _, values := range []map[int]*int{nil, {}, {1: nil}, {1: new(0)}, {1: nil, 2: new(0)}, {1: new(0), 2: new(1)}} {
		if !UniqueMapPointers(values) {
			t.Fatal("distinct pointer values rejected", values)
		}
	}
	for _, values := range []map[int]*int{{1: nil, 2: nil}, {1: new(0), 2: new(0)}} {
		if UniqueMapPointers(values) {
			t.Fatal("duplicate pointer values accepted", values)
		}
	}
}

func TestMapUniquenessSizes(t *testing.T) {
	for _, size := range []int{0, 1, 2, 7, 8, 9, 32, 33, 64} {
		values := make(map[int]int, size)
		for i := range size {
			values[i] = i
		}
		if !UniqueMapValues(values) {
			t.Fatalf("distinct values at size %d", size)
		}
		if size > 1 {
			values[size-1] = 0
			if UniqueMapValues(values) {
				t.Fatalf("duplicate values at size %d", size)
			}
		}
	}
}

func TestMapPointerUniquenessSizes(t *testing.T) {
	for _, size := range []int{0, 1, 2, 7, 8, 9, 32, 64, 1024} {
		values := make(map[int]*int, size)
		for i := range size {
			values[i] = new(i)
		}
		if !UniqueMapPointers(values) {
			t.Fatalf("distinct pointer values at size %d", size)
		}
		if size < 2 {
			continue
		}
		values[size-1] = new(0)
		if UniqueMapPointers(values) {
			t.Fatalf("duplicate pointed-to values at size %d", size)
		}
		values[size-1] = nil
		if !UniqueMapPointers(values) {
			t.Fatalf("nil and zero values at size %d", size)
		}
		values[0] = nil
		if UniqueMapPointers(values) {
			t.Fatalf("duplicate nil values at size %d", size)
		}
	}
	if !UniqueMapPointers(map[int]*float64{0: new(math.NaN()), 1: new(math.NaN())}) {
		t.Fatal("pointed-to NaNs compare unequal")
	}
}

func TestUniqueBySizes(t *testing.T) {
	// Missing keys equal each other and differ from every present key.
	for _, size := range []int{0, 1, 2, 32, 33, 64} {
		keys := make([]int, size)
		present := make([]bool, size)
		for i := range size {
			keys[i], present[i] = i, true
		}
		unique := func() bool { return UniqueBy(size, func(i int) (int, bool) { return keys[i], present[i] }) }
		if !unique() {
			t.Fatalf("distinct keys at size %d", size)
		}
		if size < 2 {
			continue
		}
		keys[size-1] = 0
		if unique() {
			t.Fatalf("duplicate keys at size %d", size)
		}
		present[size-1] = false
		if !unique() {
			t.Fatalf("one missing key at size %d", size)
		}
		present[0] = false
		if unique() {
			t.Fatalf("two missing keys at size %d", size)
		}
	}
}

func TestAnyUniqueness(t *testing.T) {
	for _, values := range [][]any{nil, {}, {nil}, {"a", "b"}, {1, "1"}, {1, int64(1)}, {math.NaN(), math.NaN()}, {new(1), new(1)}} {
		if !UniqueAny(values) {
			t.Fatal("distinct values rejected", values)
		}
		entries := map[int]any{}
		for i, value := range values {
			entries[i] = value
		}
		if !UniqueMapAny(entries) {
			t.Fatal("distinct map values rejected", entries)
		}
	}
	for _, values := range [][]any{{nil, nil}, {"a", "a"}, {1, "a", 1}, {[]int{1}}, {"a", map[string]any{}}, {struct{ A []int }{}}} {
		if UniqueAny(values) {
			t.Fatal("duplicate or incomparable values accepted", values)
		}
		entries := map[string]any{}
		for i, value := range values {
			entries[string(rune('a'+i))] = value
		}
		if UniqueMapAny(entries) {
			t.Fatal("duplicate or incomparable map values accepted", entries)
		}
	}
	values := []any{"a", 1, true}
	if allocs := testing.AllocsPerRun(100, func() { UniqueAny(values) }); allocs != 0 {
		t.Fatalf("UniqueAny allocates %.0f times", allocs)
	}
}

func TestUniqueFloatsAtBothSizes(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	for _, size := range []int{2, 8, 9, 32} {
		values := make([]float64, size)
		for i := range values {
			values[i] = float64(i + 1)
		}
		values[0], values[1] = math.NaN(), math.NaN()
		if !Unique(values) {
			t.Fatalf("NaNs compare unequal at size %d", size)
		}
		values[0], values[1] = 0, negativeZero
		if Unique(values) {
			t.Fatalf("zeros compare equal at size %d", size)
		}
	}
}
