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
	"github.com/happytoolin/velo/internal/velotest"
	"github.com/happytoolin/velo/jsonschema"
)

func TestPatchPointers(t *testing.T) {
	for _, body := range []string{`{}`, `{"name":null,"age":null,"budget":null,"ratio":null,"enabled":null}`, `{"name":"Ada","age":0,"budget":0,"ratio":0,"enabled":false}`} {
		var p Patch
		if err := json.Unmarshal([]byte(body), &p, json.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		velotest.Modes(t, &p, nil)
	}
	p := Patch{Name: new("x"), Age: new(-1), Budget: new(int64(-1)), Ratio: new(2.0), Enabled: new(false)}
	velotest.Modes(t, &p, []velo.Issue{{Path: "/name", Rule: "min"}, {Path: "/age", Rule: "min"}, {Path: "/budget", Rule: "min"}, {Path: "/ratio", Rule: "max"}})
	p = Patch{Ratio: new(math.NaN())}
	velotest.Modes(t, &p, []velo.Issue{{Path: "/ratio", Rule: "finite"}, {Path: "/ratio", Rule: "min"}, {Path: "/ratio", Rule: "max"}})
}

const checkout = `{"id":"order-1","shipping":{"street":"12 Main St","city":"London","country":"GB"},"billing":{"street":"12 Main St","city":"London","country":"GB"},"items":[{"sku":"book","quantity":2,"price":1299}],"discount":0,"confirmed":false}`

func TestCheckout(t *testing.T) {
	var value Checkout
	if err := json.Unmarshal([]byte(checkout), &value, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	velotest.Modes(t, &value, nil)
	value.Shipping.City = ""
	value.Billing.Country = "GBR"
	value.Items[0].Quantity = 0
	value.Confirmed = nil
	velotest.Modes(t, &value, []velo.Issue{{Path: "/shipping/city", Rule: "min"}, {Path: "/billing/country", Rule: "len"}, {Path: "/items/0/quantity", Rule: "min"}, {Path: "/confirmed", Rule: "required"}})
	value.Shipping = nil
	if got := value.Validate(); got != (velo.Issue{Path: "/shipping", Rule: "required"}) {
		t.Fatal(got)
	}
	velotest.Modes(t, (*Checkout)(nil), []velo.Issue{{Rule: "required"}})
}

func TestPointerOrderAndComparisons(t *testing.T) {
	velotest.Modes(t, &Window{}, []velo.Issue{{Path: "/start", Rule: "required"}, {Path: "/end", Rule: "required"}, {Path: "/cap", Rule: "gtefield"}})
	w := Window{Start: new(3), End: new(-1), Cap: 5, Names: []*string{nil, new("x"), new("ok")}}
	velotest.Modes(t, &w, []velo.Issue{{Path: "/end", Rule: "min"}, {Path: "/end", Rule: "gtefield"}, {Path: "/names/0", Rule: "required"}, {Path: "/names/1", Rule: "min"}})
	w.Start = nil
	w.End = new(0)
	w.Names = nil
	velotest.Modes(t, &w, []velo.Issue{{Path: "/start", Rule: "required"}, {Path: "/end", Rule: "gtefield"}})
}

func TestConcurrentPointers(t *testing.T) {
	p := &Patch{Name: new("Ada"), Age: new(0), Enabled: new(false)}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				velotest.Modes(t, p, nil)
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
			velotest.Modes(t, p, p.ValidateAll())
		}
		var c *Checkout
		if err := json.Unmarshal(raw, &c, json.RejectUnknownMembers(true)); err == nil {
			velotest.Modes(t, c, c.ValidateAll())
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
		schema, err := jsonschema.Compile(row.Schema)
		if err != nil {
			t.Fatal(err)
		}
		for i, body := range append(slices.Clone(row.Valid), row.Invalid...) {
			checkCorpusRequest(t, schema, row.Name, i, body, i < len(row.Valid))
		}
	}
}

// checkCorpusRequest decodes body i of the corpus row for the model name, and
// checks that the model and the schema agree on it. want reports whether
// body is valid.
func checkCorpusRequest(t *testing.T, schema *jsonschema.Schema, name string, i int, body jsontext.Value, want bool) {
	t.Helper()
	var value velo.Validator
	switch name {
	case "Checkout":
		value = new(Checkout)
	case "Patch":
		value = new(Patch)
	default:
		t.Fatal(name)
	}
	if err := json.Unmarshal(body, value, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	velotest.Modes(t, value, value.ValidateAll())
	if value.IsValid() != want || schema.IsValid(body) != want {
		t.Fatal(name, i, "acceptance mismatch")
	}
	issues := schema.ValidateAll(body)
	if (issues == nil) != want || (schema.Validate(body) == nil) != want {
		t.Fatal("schema modes differ")
	}
	if !want && schema.Validate(body) != issues[0] {
		t.Fatal("schema first error differs")
	}
}
