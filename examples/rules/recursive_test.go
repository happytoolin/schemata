package rules

import (
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/velotest"
)

func TestRecursiveTree(t *testing.T) {
	leaf := func(name string) *Tree { return &Tree{Name: name} }
	valid := &Tree{
		Name:     "root",
		Next:     &Tree{Name: "next", Children: []Tree{{Name: "a"}, {Name: "b"}}},
		Children: []Tree{{Name: "c", Named: map[string]*Tree{"x": leaf("d")}}},
		Named:    map[string]*Tree{"k": leaf("e"), "j": {Name: "f", Counts: map[int]*Tree{3: leaf("g")}}},
		Counts:   map[int]*Tree{1: leaf("h"), 2: nil},
	}
	velotest.Modes(t, valid, nil)
	for name, run := range map[string]func(){
		"IsValid": func() { valid.IsValid() }, "Validate": func() { _ = valid.Validate() }, "ValidateAll": func() { valid.ValidateAll() },
	} {
		if n := testing.AllocsPerRun(20, run); n != 0 {
			t.Errorf("%s: %v allocations for a valid tree, want 0", name, n)
		}
	}

	// The issues of a map follow its key order, whatever the map order.
	invalid := &Tree{
		Name: "root",
		Named: map[string]*Tree{
			"z": {}, "b": {Name: strings.Repeat("x", 9)}, "": leaf("ok"), "m": {Counts: map[int]*Tree{9: {}, -1: {}}},
		},
		Counts: map[int]*Tree{10: {}, 2: {}},
	}
	velotest.Modes(t, invalid, []velo.Issue{
		{Path: "/named/", Rule: "min"},
		{Path: "/named/b/name", Rule: "max"},
		{Path: "/named/m/name", Rule: "required"},
		{Path: "/named/m/counts/-1/name", Rule: "required"},
		{Path: "/named/m/counts/9/name", Rule: "required"},
		{Path: "/named/z/name", Rule: "required"},
		{Path: "/counts/2/name", Rule: "required"},
		{Path: "/counts/10/name", Rule: "required"},
	})

	// A path longer than the stack buffer of the method grows on the heap.
	deep := &Tree{Name: "n"}
	last := deep
	for range 40 {
		last.Next = &Tree{Name: "n"}
		last = last.Next
	}
	last.Children = []Tree{{Named: map[string]*Tree{"a/~": {}}, Name: "x"}}
	velotest.Modes(t, deep, []velo.Issue{{Path: strings.Repeat("/next", 40) + "/children/0/named/a~1~0/name", Rule: "required"}})
}
