package main

import (
	"os/exec"
	"testing"
)

// Compile and execute the emitted code. Range folding must hold for signed
// boundaries, optional pointers, nested values, and every public result mode.
func TestIntegerCheckContracts(t *testing.T) {
	fixture(t, map[string]string{
		"models.go": "package sample\n" + `
type Bounds struct { N int ` + "`velo:\"min=1,max=1000\"`" + ` }
type Reverse struct { N int ` + "`velo:\"max=1000,min=1\"`" + ` }
type Signed struct { N int64 ` + "`velo:\"min=-1000,max=1000\"`" + ` }
type Low struct { N int64 ` + "`velo:\"min=-9223372036854775808,max=-9223372036854775800\"`" + ` }
type High struct { N int64 ` + "`velo:\"min=9223372036854775800,max=9223372036854775807\"`" + ` }
type Full struct { N int64 ` + "`velo:\"min=-9223372036854775808,max=9223372036854775807\"`" + ` }
type Exact struct { N int ` + "`velo:\"min=3,max=3\"`" + ` }
type Optional struct { N *int ` + "`velo:\"min=1,max=1000\"`" + ` }
type Required struct { N *int ` + "`velo:\"min=1,required,max=1000\"`" + ` }
type Compared struct { A *int; B *int ` + "`velo:\"min=1,gtefield=A,max=1000\"`" + ` }
type Conflicting struct { N int ` + "`velo:\"gt=10,lt=5\"`" + ` }
type Collection struct { Values []*int ` + "`velo:\"dive,min=1,required,max=1000\"`" + ` }
type Nested struct { Value Bounds ` + "`velo:\"\"`" + ` }
`,
		"models_test.go": `package sample
import (
    "math"
    "slices"
    "testing"
    "github.com/happytoolin/velo"
)
type validator interface {
    Check() bool
    Validate() error
    AppendIssues([]velo.Issue, int) []velo.Issue
}
func assert(t *testing.T, v validator, want []velo.Issue) {
    t.Helper()
    if v.Check() != (len(want)==0) { t.Fatalf("%T: wrong Check result for %+v",v,v) }
    first:=v.Validate()
    if len(want)==0 && first!=nil || len(want)>0 && first!=want[0] { t.Fatalf("first: %v; want %v",first,want) }
    prefix:=velo.Issue{Path:"/existing",Rule:"existing"}
    for _, limit:=range []int{-1,0,1,2,20} {
        n:=len(want)
        if limit<0 { n=0 } else if limit>0 { n=min(n,limit) }
        got:=v.AppendIssues([]velo.Issue{prefix},limit)
        expected:=append([]velo.Issue{prefix},want[:n]...)
        if !slices.Equal(got,expected) { t.Fatalf("%T limit %d: %v; want %v",v,limit,got,expected) }
    }
}
func bounds(n,lo,hi int64) []velo.Issue {
    if n<lo { return []velo.Issue{{Path:"/N",Rule:"min"}} }
    if n>hi { return []velo.Issue{{Path:"/N",Rule:"max"}} }
    return nil
}
func TestBounds(t *testing.T) {
    values:=[]int64{math.MinInt64,math.MinInt64+1,math.MinInt64+8,math.MinInt64+9,-1001,-1000,-1,0,1,2,3,4,999,1000,1001,math.MaxInt64-8,math.MaxInt64-7,math.MaxInt64-1,math.MaxInt64}
    for _,n:=range values {
        assert(t,&Signed{n},bounds(n,-1000,1000))
        assert(t,&Low{n},bounds(n,math.MinInt64,math.MinInt64+8))
        assert(t,&High{n},bounds(n,math.MaxInt64-7,math.MaxInt64))
        assert(t,&Full{n},nil)
    }
    for n:=-1100;n<=1100;n++ {
        want:=bounds(int64(n),1,1000)
        assert(t,&Bounds{n},want)
        assert(t,&Reverse{n},want)
        assert(t,&Optional{new(n)},want)
        assert(t,&Required{new(n)},want)
        assert(t,&Exact{n},bounds(int64(n),3,3))
        if len(want)>0 { want=[]velo.Issue{{Path:"/Value/N",Rule:want[0].Rule}} }
        assert(t,&Nested{Bounds{n}},want)
    }
    for _,n:=range []int{math.MinInt,math.MaxInt} {
        assert(t,&Bounds{n},bounds(int64(n),1,1000))
    }
    assert(t,(*Bounds)(nil),[]velo.Issue{{Rule:"required"}})
    assert(t,&Optional{},nil)
    assert(t,&Required{},[]velo.Issue{{Path:"/N",Rule:"required"}})
    assert(t,&Compared{},nil)
    assert(t,&Compared{B:new(2)},[]velo.Issue{{Path:"/B",Rule:"gtefield"}})
    assert(t,&Compared{A:new(3),B:new(2)},[]velo.Issue{{Path:"/B",Rule:"gtefield"}})
    assert(t,&Compared{A:new(3),B:new(3)},nil)
    assert(t,&Conflicting{7},[]velo.Issue{{Path:"/N",Rule:"gt"},{Path:"/N",Rule:"lt"}})
    assert(t,&Collection{[]*int{nil,new(0),new(1001),new(5)}},[]velo.Issue{{Path:"/Values/0",Rule:"required"},{Path:"/Values/1",Rule:"min"},{Path:"/Values/2",Rule:"max"}})
}
`,
	})
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("integer contracts: %v\n%s", err, output)
	}
}
