package compare

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"os"
	"testing"

	"github.com/happytoolin/velo/examples/consumer"
)

func consumerCorpus(tb testing.TB) []workload {
	tb.Helper()
	data, err := os.ReadFile("../../testdata/consumer-requests.json")
	if err != nil {
		tb.Fatal(err)
	}
	var rows []struct {
		Name    string           `json:"name"`
		Valid   []jsontext.Value `json:"valid"`
		Invalid []jsontext.Value `json:"invalid"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		tb.Fatal(err)
	}
	var result []workload
	for _, row := range rows {
		result = append(result, workload{Name: row.Name, Valid: row.Valid[0], Invalid: row.Invalid})
	}
	return result
}

func TestConsumerParity(t *testing.T) {
	for _, w := range consumerCorpus(t) {
		switch w.Name {
		case "Checkout":
			compareCorpus[consumer.Checkout, *consumer.Checkout](t, w)
		case "Patch":
			compareCorpus[consumer.Patch, *consumer.Patch](t, w)
		default:
			t.Fatal(w.Name)
		}
	}
}

func BenchmarkConsumer(b *testing.B) {
	for _, w := range consumerCorpus(b) {
		switch w.Name {
		case "Checkout":
			benchmarkWorkload[consumer.Checkout, *consumer.Checkout](b, w)
		case "Patch":
			benchmarkWorkload[consumer.Patch, *consumer.Patch](b, w)
		default:
			b.Fatal(w.Name)
		}
	}
}
