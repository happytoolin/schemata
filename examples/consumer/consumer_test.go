package consumer

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"math"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/happytoolin/velo"
)

type checked interface {
	Check() bool
	Validate() error
	ValidateAll() []velo.Issue
	AppendIssues([]velo.Issue, int) []velo.Issue
}

func modes(t testing.TB, value checked, want []velo.Issue) {
	t.Helper()
	got := value.AppendIssues(nil, 0)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	if all := value.ValidateAll(); !slices.Equal(all, want) {
		t.Fatalf("ValidateAll: got %v; want %v", all, want)
	}
	if value.Check() != (len(want) == 0) || (value.Validate() == nil) != (len(want) == 0) {
		t.Fatal("acceptance differs")
	}
	if len(want) > 0 && value.Validate() != want[0] {
		t.Fatal("first issue differs", value.Validate())
	}
	prefix := velo.Issue{Path: "/existing", Rule: "existing"}
	for _, limit := range []int{-1, 0, 1, 2, 20} {
		n := len(want)
		if limit < 0 {
			n = 0
		} else if limit > 0 {
			n = min(n, limit)
		}
		got := value.AppendIssues([]velo.Issue{prefix}, limit)
		if len(got) != n+1 || got[0] != prefix || !slices.Equal(got[1:], want[:n]) {
			t.Fatal("limit or prefix", limit, got)
		}
	}
}

func TestPatchPointers(t *testing.T) {
	for _, body := range []string{`{}`, `{"name":null,"age":null,"budget":null,"ratio":null,"enabled":null}`, `{"name":"Ada","age":0,"budget":0,"ratio":0,"enabled":false}`} {
		var p Patch
		if err := json.Unmarshal([]byte(body), &p, json.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		modes(t, &p, nil)
	}
	p := Patch{Name: new("x"), Age: new(-1), Budget: new(int64(-1)), Ratio: new(2.0), Enabled: new(false)}
	modes(t, &p, []velo.Issue{{Path: "/name", Rule: "min"}, {Path: "/age", Rule: "min"}, {Path: "/budget", Rule: "min"}, {Path: "/ratio", Rule: "max"}})
	p = Patch{Ratio: new(math.NaN())}
	modes(t, &p, []velo.Issue{{Path: "/ratio", Rule: "finite"}, {Path: "/ratio", Rule: "min"}, {Path: "/ratio", Rule: "max"}})
}

const checkout = `{"id":"order-1","shipping":{"street":"12 Main St","city":"London","country":"GB"},"billing":{"street":"12 Main St","city":"London","country":"GB"},"items":[{"sku":"book","quantity":2,"price":1299}],"discount":0,"confirmed":false}`

func TestCheckout(t *testing.T) {
	var value Checkout
	if err := json.Unmarshal([]byte(checkout), &value, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	modes(t, &value, nil)
	value.Shipping.City = ""
	value.Billing.Country = "GBR"
	value.Items[0].Quantity = 0
	value.Confirmed = nil
	modes(t, &value, []velo.Issue{{Path: "/shipping/city", Rule: "min"}, {Path: "/billing/country", Rule: "len"}, {Path: "/items/0/quantity", Rule: "min"}, {Path: "/confirmed", Rule: "required"}})
	value.Shipping = nil
	if got := value.Validate(); got != (velo.Issue{Path: "/shipping", Rule: "required"}) {
		t.Fatal(got)
	}
	modes(t, (*Checkout)(nil), []velo.Issue{{Rule: "required"}})
}

func TestPointerOrderAndComparisons(t *testing.T) {
	modes(t, &Window{}, []velo.Issue{{Path: "/start", Rule: "required"}, {Path: "/end", Rule: "required"}, {Path: "/cap", Rule: "gtefield"}})
	w := Window{Start: new(3), End: new(-1), Cap: 5, Names: []*string{nil, new("x"), new("ok")}}
	modes(t, &w, []velo.Issue{{Path: "/end", Rule: "min"}, {Path: "/end", Rule: "gtefield"}, {Path: "/names/0", Rule: "required"}, {Path: "/names/1", Rule: "min"}})
	w.Start = nil
	w.End = new(0)
	w.Names = nil
	modes(t, &w, []velo.Issue{{Path: "/start", Rule: "required"}, {Path: "/end", Rule: "gtefield"}})
}

func TestConcurrentPointers(t *testing.T) {
	p := &Patch{Name: new("Ada"), Age: new(0), Enabled: new(false)}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				modes(t, p, nil)
			}
		})
	}
	wg.Wait()
}

func FuzzConsumer(f *testing.F) {
	for _, raw := range []string{`{}`, `null`, checkout, `{"age":-1,"name":"x"}`, `{"name":"\ud800"}`} {
		f.Add([]byte(raw))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		var p *Patch
		if err := json.Unmarshal(raw, &p, json.RejectUnknownMembers(true)); err == nil {
			modes(t, p, p.AppendIssues(nil, 0))
		}
		var c *Checkout
		if err := json.Unmarshal(raw, &c, json.RejectUnknownMembers(true)); err == nil {
			modes(t, c, c.AppendIssues(nil, 0))
		}
	})
}

func TestSharedRequestCorpus(t *testing.T) {
	data, err := os.ReadFile("../../testdata/consumer-requests.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Name    string           `json:"name"`
		Schema  jsontext.Value   `json:"schema"`
		Valid   []jsontext.Value `json:"valid"`
		Invalid []jsontext.Value `json:"invalid"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		schema, err := velo.Compile(row.Schema)
		if err != nil {
			t.Fatal(err)
		}
		for i, body := range append(slices.Clone(row.Valid), row.Invalid...) {
			var value checked
			switch row.Name {
			case "Checkout":
				value = new(Checkout)
			case "Patch":
				value = new(Patch)
			default:
				t.Fatal(row.Name)
			}
			if err := json.Unmarshal(body, value, json.RejectUnknownMembers(true)); err != nil {
				t.Fatal(err)
			}
			want := i < len(row.Valid)
			modes(t, value, value.AppendIssues(nil, 0))
			if value.Check() != want || schema.CheckJSON(body) != want {
				t.Fatal(row.Name, i, "acceptance mismatch")
			}
			issues := schema.AppendIssues(nil, body, 0)
			if (len(issues) == 0) != want || (schema.ValidateJSON(body) == nil) != want {
				t.Fatal("schema modes differ")
			}
			if !want && schema.ValidateJSON(body) != issues[0] {
				t.Fatal("schema first error differs")
			}
		}
	}
}
