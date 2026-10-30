package jsonschema

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
)

func BenchmarkEnumSizes(b *testing.B) {
	for _, size := range []int{4, 8, 16, 64, 1024} {
		values := make([]string, size)
		for i := range values {
			values[i] = "value-" + strconv.Itoa(i)
		}
		enum, err := json.Marshal(values)
		if err != nil {
			b.Fatal(err)
		}
		s := mustCompile(b, `{"enum":`+string(enum)+`}`)
		for _, input := range []struct{ name, body string }{
			{"first", `"value-0"`},
			{"last", strconv.Quote(values[size-1])},
			{"none", `"value-x"`},
		} {
			b.Run(fmt.Sprintf("%d/%s", size, input.name), func(b *testing.B) {
				body := []byte(input.body)
				b.ReportAllocs()
				for b.Loop() {
					schemaSinkBool = s.IsValid(body)
				}
			})
		}
	}
}
