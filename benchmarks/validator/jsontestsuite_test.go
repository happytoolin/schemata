package compare

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path"
	"testing"

	"github.com/happytoolin/velo/examples/consumer"
	"github.com/happytoolin/velo/examples/requests"
	"github.com/happytoolin/velo/examples/rules"
)

// jsonTestSuiteCase is one parsing case of JSONTestSuite. See
// ../schema/testdata/jsontestsuite/README.md.
type jsonTestSuiteCase struct {
	name string // The file name, such as n_string_escape_x.json.
	body []byte
}

// jsonTestSuite returns the parsing cases of JSONTestSuite.
func jsonTestSuite(tb testing.TB) []jsonTestSuiteCase {
	tb.Helper()
	file, err := os.Open("../schema/testdata/jsontestsuite/test_parsing.tar.gz")
	if err != nil {
		tb.Fatal(err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		tb.Fatal(err)
	}
	var cases []jsonTestSuiteCase
	r := tar.NewReader(unzipped)
	for {
		header, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			tb.Fatal(err)
		}
		if header.Typeflag != tar.TypeReg || path.Ext(header.Name) != ".json" {
			continue
		}
		body, err := io.ReadAll(r)
		if err != nil {
			tb.Fatal(err)
		}
		cases = append(cases, jsonTestSuiteCase{path.Base(header.Name), body})
	}
	if len(cases) < 300 {
		tb.Fatalf("read %d JSONTestSuite cases", len(cases))
	}
	return cases
}

// memberValues returns body, and the value in body when body is an array of
// one value. Most cases are such an array.
func memberValues(body []byte) [][]byte {
	values := [][]byte{body}
	if inner := bytes.TrimSpace(body); len(inner) >= 2 && inner[0] == '[' && inner[len(inner)-1] == ']' {
		values = append(values, inner[1:len(inner)-1])
	}
	return values
}

// member returns the object {"name":value}.
func member(name string, value []byte) []byte {
	return append(append([]byte(`{"`+name+`":`), value...), '}')
}

// TestDecodeJSONTestSuite compares generated DecodeJSON with encoding/json/v2
// for each JSONTestSuite case: as a whole body, and as a value of members of
// each type. The strings and numbers of the cases then reach the string,
// integer, float, bool, slice, and struct members of the generated decoders.
// A body within the size limit of the fast path uses it.
func TestDecodeJSONTestSuite(t *testing.T) {
	members := map[string][]string{
		"Text":     {"alpha", "code"},
		"Bounds":   {"positive", "nonnegative", "below", "enabled"},
		"Patch":    {"name", "age", "budget", "ratio", "enabled"},
		"Batch":    {"id", "entries"},
		"Checkout": {"shipping", "items", "discount", "confirmed"},
		"Signup":   {"name", "age", "tags"},
		"Payload":  {"users", "callback"},
		"Config":   {"sample_rate", "ports", "servers"},
	}
	for _, c := range jsonTestSuite(t) {
		for model, names := range members {
			decodeModel(t, model, c.body)
			for _, name := range names {
				for _, value := range memberValues(c.body) {
					decodeModel(t, model, member(name, value))
				}
			}
		}
	}
}

// decodeModel compares DecodeJSON of the named model with encoding/json/v2.
func decodeModel(t *testing.T, model string, body []byte) {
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
	default:
		t.Fatalf("unknown model %q", model)
	}
}
