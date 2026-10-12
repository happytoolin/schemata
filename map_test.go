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
