package gen

import "testing"

// TestPointerPathSiblings checks that two paths from one parent do not share
// parts. Three fields give the parent spare capacity.
func TestPointerPathSiblings(t *testing.T) {
	parent := pointerPath{}.field("a").field("b").field("c")
	x, y := parent.field("x"), parent.indexed("i")
	if got := x.expression().prefix; got != "/a/b/c/x" {
		t.Errorf("x = %q", got)
	}
	if got := y.expression().indices; len(got) != 1 || got[0] != "i" {
		t.Errorf("y indices = %q", got)
	}
}
