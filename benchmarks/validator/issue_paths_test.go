package compare

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/fixtures"
	"github.com/happytoolin/velo/internal/velotest"
)

// TestIndexIssuePaths checks the paths of issues in nested slices when the
// failed indices change between models.
func TestIndexIssuePaths(t *testing.T) {
	for _, alternate := range []bool{false, true} {
		model := &fixtures.ItemErrors{Errs: make([][]*fixtures.Item, 3)}
		for i := range model.Errs {
			model.Errs[i] = []*fixtures.Item{{Name: "ok"}, {}, {}}
			if alternate {
				model.Errs[i][0].Name, model.Errs[i][1].Name = "", "ok"
			}
		}
		model.Errs[2][2] = nil
		if alternate {
			model.Errs = append([][]*fixtures.Item{nil}, model.Errs...)
		}
		var want []velo.Issue
		for i, row := range model.Errs {
			for j, child := range row {
				path := fmt.Sprintf("/Errs/%d/%d", i, j)
				if child == nil {
					want = append(want, velo.Issue{Path: path, Rule: "required"})
				} else if child.Name == "" {
					want = append(want, velo.Issue{Path: path + "/Name", Rule: "required"})
				}
			}
		}
		velotest.Modes(t, model, want)
	}
}

// TestMapKeyIssuePaths checks the paths of key and value issues for keys that
// need escapes, keys that are not UTF-8, and long keys.
func TestMapKeyIssuePaths(t *testing.T) {
	for i, input := range []struct{ key, path string }{
		{"badtestkey", "/test1/badtestkey"}, {"a/~", "/test1/a~1~0"}, {"\xff界", "/test1/\xff界"}, {"z", "/test1/z"},
		{strings.Repeat("long", 1024), "/test1/" + strings.Repeat("long", 1024)},
	} {
		integer := 10 + i
		model := &fixtures.KeyedMaps{
			Test1: map[string]string{input.key: "badtestvalue", "testkey": "testval"},
			Test2: map[int]int{integer: 11, 3: 4},
			Test3: map[int]int{3: 4},
		}
		integerPath := "/test2/" + strconv.Itoa(integer)
		velotest.Modes(t, model, []velo.Issue{
			{Path: input.path, Rule: "eq"}, {Path: input.path, Rule: "eq"},
			{Path: integerPath, Rule: "eq"}, {Path: integerPath, Rule: "eq"},
		})
		// Only the key rules fail when the values pass.
		model.Test1[input.key], model.Test2[integer] = "testval", 4
		velotest.Modes(t, model, []velo.Issue{{Path: input.path, Rule: "eq"}, {Path: integerPath, Rule: "eq"}})
	}
}

// TestNestedMapIssuePaths checks the paths of issues in a map of maps.
func TestNestedMapIssuePaths(t *testing.T) {
	for _, keys := range [][2]string{{"first", "item1"}, {"a/~", "b/~"}, {"\xff界", "\xff名"}, {"", ""}, {"other", "other"}} {
		model := &fixtures.CodeLevels{Levels: map[string]fixtures.CodeItems{
			keys[0]: {Items: map[string]fixtures.Code{keys[1]: {Code: "abcd"}, "valid": {Code: "xyz"}}},
		}}
		outer := "/Levels/" + velo.EscapePointerToken(keys[0])
		inner := outer + "/Items/" + velo.EscapePointerToken(keys[1])
		var want []velo.Issue
		if keys[0] == "" {
			want = append(want, velo.Issue{Path: outer, Rule: "required"})
		}
		if keys[1] == "" {
			want = append(want, velo.Issue{Path: inner, Rule: "required"})
		}
		want = append(want, velo.Issue{Path: inner + "/Code", Rule: "len"})
		velotest.Modes(t, model, want)
	}
}
