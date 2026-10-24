package compare

import (
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo/benchmarks/validator/upstream"
)

// treeReader builds a bounded recursive model from fuzz input.
type treeReader struct{ data []byte }

func (r *treeReader) next() byte {
	if len(r.data) == 0 {
		return 0
	}
	b := r.data[0]
	r.data = r.data[1:]
	return b
}

func (r *treeReader) node(depth int) upstream.TreeNode {
	b := r.next()
	n := upstream.TreeNode{Name: strings.Repeat("a", int(b&7))}
	if depth == 0 {
		return n
	}
	if b&8 != 0 {
		next := r.node(depth - 1)
		n.Next = &next
	}
	if b&16 != 0 {
		n.Children = []upstream.TreeNode{}
		for range r.next() % 3 {
			n.Children = append(n.Children, r.node(depth-1))
		}
	}
	if b&32 != 0 {
		n.Owner = &upstream.TreeOwner{ID: int(r.next()%3) - 1}
		if b&64 != 0 {
			root := r.node(depth - 1)
			n.Owner.Root = &root
		}
	}
	return n
}

// FuzzRecursiveModels compares the recursive helpers with go-playground.
func FuzzRecursiveModels(f *testing.F) {
	for _, seed := range []string{"", "\x03", "\xff\x02\x0b\x18\x01\x2a\x00", "\x7f\x7f\x7f\x7f\x7f\x7f\x7f\x7f\x7f\x7f"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		r := &treeReader{data: data}
		model := r.node(4)
		if got, want := verifyModes(t, &model), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("velo=%v playground=%v", got, want)
		}
	})
}
