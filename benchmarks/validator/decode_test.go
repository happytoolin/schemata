package compare

import (
	json "encoding/json/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo/examples/consumer"
	"github.com/happytoolin/velo/examples/requests"
	"github.com/happytoolin/velo/examples/rules"
)

type generatedDecoder[T any] interface {
	*T
	DecodeJSON(data []byte) error
}

func compareDecodeJSON[T any, P generatedDecoder[T]](t *testing.T, body []byte) {
	t.Helper()
	body = slices.Clone(body)
	want := P(new(T))
	wantErr := json.Unmarshal(body, want, json.RejectUnknownMembers(true))
	got := P(new(T))
	gotErr := got.DecodeJSON(body)
	if (gotErr == nil) != (wantErr == nil) {
		t.Fatalf("body %q: generated error %v, standard error %v", body, gotErr, wantErr)
	}
	if wantErr != nil {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("body %q: generated %#v, standard %#v", body, got, want)
	}
	// A decoded model must not retain a mutable view of the input buffer.
	for i := range body {
		body[i] = 'x'
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("decoded value changed after the input buffer changed")
	}
}

func TestDecodeJSONStrictParity(t *testing.T) {
	for _, body := range []string{
		`{}`, `null`, `{"alpha":"A"}`, `{"Alpha":"A"}`,
		`{"alpha":"Émilie","code":"ABCD1234"}`,
		`{"code":"ABCD1234","alpha":"Émilie"}`,
		`{"alpha":"a\\tb"}`, `{"alpha":null}`,
		`{"alpha":"A","alpha":"B"}`, `{"alpha":"A","unknown":1}`,
		`{"alpha":"A"} null`, `{"alpha":"\ud800"}`,
		"{\"alpha\":\"\xff\"}",
	} {
		t.Run(body, func(t *testing.T) {
			compareDecodeJSON[rules.Text, *rules.Text](t, []byte(body))
		})
	}
	for _, body := range []string{
		`{}`, `null`, `{"positive":42,"nonnegative":5000000000,"below":12.5,"enabled":true}`,
		`{"positive":-0,"below":1e-3}`, `{"positive":1.0}`,
		`{"positive":01}`, `{"positive":9223372036854775808}`,
		`{"enabled":false}`, `{"enabled":null}`,
		`{"mode":"production","positive":42}`,
		`{"positive":1,"Positive":2}`, `{"below":1e999}`,
	} {
		t.Run("bounds/"+body, func(t *testing.T) {
			compareDecodeJSON[rules.Bounds, *rules.Bounds](t, []byte(body))
		})
	}
	for _, body := range []string{
		`{}`, `null`, `{"name":"Ada","age":0,"budget":500000,"ratio":0.5,"enabled":false}`,
		`{"name":null,"age":null,"budget":null,"ratio":null,"enabled":null}`,
		`{"name":"A\\da","ratio":-0.0}`, `{"ratio":1e-3}`,
		`{"age":1,"age":2}`, `{"unknown":false}`,
		`{"enabled":true,"name":"Ada"}`,
	} {
		t.Run("patch/"+body, func(t *testing.T) {
			compareDecodeJSON[consumer.Patch, *consumer.Patch](t, []byte(body))
		})
	}
	for _, w := range corpus(t) {
		if w.Name == "Batch" {
			compareDecodeJSON[rules.Batch, *rules.Batch](t, []byte(w.Valid))
		}
	}
	for _, w := range consumerCorpus(t) {
		if w.Name == "Checkout" {
			compareDecodeJSON[consumer.Checkout, *consumer.Checkout](t, []byte(w.Valid))
		}
	}
	for _, body := range nestedBodies {
		t.Run("checkout/"+body, func(t *testing.T) {
			compareDecodeJSON[consumer.Checkout, *consumer.Checkout](t, []byte(body))
		})
	}
	for _, body := range []string{
		`{"tags":["go","api"]}`, `{"tags":[]}`, `{"tags":null}`, `{"tags":[null]}`,
		`{"tags":["a",]}`, `{"tags":[,"a"]}`, `{"tags":["a" "b"]}`, `{"tags":"a"}`,
		`{"tags":[1]}`, `{"tags":["a\\b"]}`, `{"tags":[]} []`, `{"tags":[],"tags":[]}`,
	} {
		t.Run("signup/"+body, func(t *testing.T) {
			compareDecodeJSON[requests.Signup, *requests.Signup](t, []byte(body))
		})
	}
	for _, body := range []string{
		`{"ports":[1,2],"servers":[{"address":"a","weight":1}]}`, `{"ports":[1.5]}`,
		`{"ports":[9223372036854775808]}`, `{"ports":[-0]}`, `{"servers":[{"weight":1,"weight":2}]}`,
		`{"servers":[{"Weight":1}]}`, `{"servers":[[]]}`, `{"servers":[{}],"ports":[]}`,
	} {
		t.Run("config/"+body, func(t *testing.T) {
			compareDecodeJSON[requests.Config, *requests.Config](t, []byte(body))
		})
	}
	for _, body := range []string{
		`{"users":[{"name":"a","address":{"city":"b","country":"GB"}}],"callback":{"url":"u"}}`,
		`{"users":[{"address":{}}]}`, `{"users":[{"address":{"city":1}}]}`,
		`{"callback":{"url":"u","url":"v"}}`, `{"callback":{"extra":1}}`, `{"callback":[]}`,
	} {
		t.Run("payload/"+body, func(t *testing.T) {
			compareDecodeJSON[requests.Payload, *requests.Payload](t, []byte(body))
		})
	}
}

// nestedBodies are unusual nested Checkout bodies for the parity test and the
// fuzz seeds.
var nestedBodies = []string{
	`{"items":[]}`, `{"items":null}`, `{"items":[null]}`, `{"items":[{}]}`,
	`{"items":[{"sku":"a","sku":"b"}]}`, `{"items":[{"sku":"a","x":1}]}`,
	`{"items":[{"quantity":1.5}]}`, `{"items":[{"price":9223372036854775807}]}`,
	`{"items":[1]}`, `{"items":{}}`, `{"items":[{"sku":"a"},]}`, `{"items":[{}],"items":[]}`,
	`{"shipping":{}}`, `{"shipping":null}`, `{"shipping":[]}`, `{"billing":null}`,
	`{"billing":{"street":"a\\nb"}}`, `{"billing":{"Street":"x"}}`,
	`{"billing":{"street":"x"},"billing":{"city":"y"}}`,
	` { "items" : [ { "sku" : "a" } , { } ] , "shipping" : { "city" : "b" } } `,
	`{"discount":null,"confirmed":false,"shipping":{"street":"é"}}`,
}

func TestDecodeJSONReplacesOnlyOnSuccess(t *testing.T) {
	value := rules.Text{Alpha: "old", Code: "old-code"}
	if err := value.DecodeJSON([]byte(`{"alpha":"new"}`)); err != nil {
		t.Fatal(err)
	}
	if value.Alpha != "new" || value.Code != "" {
		t.Fatal("successful decode did not replace the model", value)
	}
	if err := value.DecodeJSON([]byte(`{"unknown":1}`)); err == nil {
		t.Fatal("unknown member accepted")
	}
	if value.Alpha != "new" || value.Code != "" {
		t.Fatal("failed decode changed the model", value)
	}
	// The fast path reads bodies of up to 4 KiB.
	for _, n := range []int{4080, 4097} {
		long := []byte(`{"alpha":"` + strings.Repeat("a", n) + `"}`)
		compareDecodeJSON[rules.Text, *rules.Text](t, long)
	}
}

func FuzzGeneratedDecodeJSON(f *testing.F) {
	for _, w := range corpus(f) {
		if w.Name == "Text" || w.Name == "Bounds" {
			addWorkloadSeeds(f, w)
		}
	}
	for _, w := range corpus(f) {
		if w.Name == "Batch" {
			f.Add(w.Name, []byte(w.Valid))
		}
	}
	for _, w := range consumerCorpus(f) {
		if w.Name == "Patch" || w.Name == "Checkout" {
			addWorkloadSeeds(f, w)
		}
	}
	for _, body := range nestedBodies {
		f.Add("Checkout", []byte(body))
	}
	// The string cases of JSONTestSuite go to a string member, and the
	// number cases to a float member.
	for _, c := range jsonTestSuite(f) {
		values := memberValues(c.body)
		switch {
		case strings.Contains(c.name, "_string_"):
			f.Add("Text", member("alpha", values[len(values)-1]))
		case strings.Contains(c.name, "_number_"):
			f.Add("Bounds", member("below", values[len(values)-1]))
		}
	}
	f.Add("Signup", []byte(`{"name":"User0001","age":30,"tags":["go",null]}`))
	f.Add("Payload", []byte(`{"users":[{"name":"a","address":{"city":"b"}},null],"callback":{"url":"u"}}`))
	f.Add("Config", []byte(`{"ports":[8080,8081],"servers":[{"address":"192.0.2.1","weight":50}]}`))
	f.Fuzz(func(t *testing.T, model string, body []byte) {
		if len(body) > 2048 {
			t.Skip()
		}
		compareModelDecodeJSON(t, model, body)
	})
}

// addWorkloadSeeds adds the valid and invalid bodies of w as seeds for the
// model of w.
func addWorkloadSeeds(f *testing.F, w workload) {
	f.Add(w.Name, []byte(w.Valid))
	for _, body := range w.Invalid {
		f.Add(w.Name, []byte(body))
	}
}

// compareModelDecodeJSON compares the generated decoder of the named model
// with encoding/json on body. It ignores an unknown model name.
func compareModelDecodeJSON(t *testing.T, model string, body []byte) {
	t.Helper()
	switch model {
	case "Text":
		compareDecodeJSON[rules.Text, *rules.Text](t, body)
	case "Bounds":
		compareDecodeJSON[rules.Bounds, *rules.Bounds](t, body)
	case "Patch":
		compareDecodeJSON[consumer.Patch, *consumer.Patch](t, body)
	case "Batch":
		compareDecodeJSON[rules.Batch, *rules.Batch](t, body)
	case "Checkout":
		compareDecodeJSON[consumer.Checkout, *consumer.Checkout](t, body)
	case "Signup":
		compareDecodeJSON[requests.Signup, *requests.Signup](t, body)
	case "Payload":
		compareDecodeJSON[requests.Payload, *requests.Payload](t, body)
	case "Config":
		compareDecodeJSON[requests.Config, *requests.Config](t, body)
	}
}
