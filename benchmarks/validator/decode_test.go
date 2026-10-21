package compare

import (
	json "encoding/json/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo/examples/consumer"
	"github.com/happytoolin/velo/examples/rules"
)

type generatedDecoder[T any] interface {
	*T
	DecodeJSON([]byte) error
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
	long := []byte(`{"alpha":"` + strings.Repeat("a", 1025) + `"}`)
	compareDecodeJSON[rules.Text, *rules.Text](t, long)
}

func FuzzGeneratedDecodeJSON(f *testing.F) {
	for _, w := range corpus(f) {
		if w.Name == "Text" || w.Name == "Bounds" {
			f.Add(w.Name, []byte(w.Valid))
			for _, body := range w.Invalid {
				f.Add(w.Name, []byte(body))
			}
		}
	}
	for _, w := range consumerCorpus(f) {
		if w.Name == "Patch" {
			f.Add(w.Name, []byte(w.Valid))
			for _, body := range w.Invalid {
				f.Add(w.Name, []byte(body))
			}
		}
	}
	f.Fuzz(func(t *testing.T, model string, body []byte) {
		if len(body) > 2048 {
			t.Skip()
		}
		switch model {
		case "Text":
			compareDecodeJSON[rules.Text, *rules.Text](t, body)
		case "Bounds":
			compareDecodeJSON[rules.Bounds, *rules.Bounds](t, body)
		case "Patch":
			compareDecodeJSON[consumer.Patch, *consumer.Patch](t, body)
		}
	})
}
