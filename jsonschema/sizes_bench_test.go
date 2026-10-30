package jsonschema

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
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

func BenchmarkUniqueItems(b *testing.B) {
	s := mustCompile(b, `{"uniqueItems":true}`)
	for _, size := range []int{4, 64, 1024, 16384} {
		items := make([]string, size)
		for i := range items {
			items[i] = strconv.Quote("item-" + strconv.Itoa(size-i))
		}
		body := []byte("[" + strings.Join(items, ",") + "]")
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				schemaSinkBool = s.IsValid(body)
			}
		})
	}
}

func BenchmarkPatternProperties(b *testing.B) {
	const members = 64
	parts := make([]string, members)
	for i := range parts {
		parts[i] = `"name_` + strconv.Itoa(i) + `":1`
	}
	body := []byte("{" + strings.Join(parts, ",") + "}")
	for _, size := range []int{1, 8, 64} {
		patterns := make([]string, size)
		for i := range patterns {
			patterns[i] = `"^name_` + strconv.Itoa(i) + `[a-z]*[0-9]+$":{"type":"integer"}`
		}
		s := mustCompile(b, `{"patternProperties":{`+strings.Join(patterns, ",")+`}}`)
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				schemaSinkBool = s.IsValid(body)
			}
		})
	}
}

// schemaPatterns are common pattern forms, with a body that matches each.
var schemaPatterns = []struct{ name, pattern, body string }{
	{"prefix", "^x-", `"x-trace-identifier"`},
	{"slug", "^[a-z0-9]+(-[a-z0-9]+)*$", `"a-long-slug-with-several-parts-2026"`},
	{"date", "^[0-9]{4}-[0-9]{2}-[0-9]{2}$", `"2026-10-30"`},
	{"search", "[A-Z]{3}[0-9]+", `"a text with the code ABC123 in the middle"`},
	{"unicode", "^\\\\p{L}+$", `"Grüße"`},
}

func BenchmarkPatternKeyword(b *testing.B) {
	for _, c := range schemaPatterns {
		s := mustCompile(b, `{"pattern":"`+c.pattern+`"}`)
		body := []byte(c.body)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				schemaSinkBool = s.IsValid(body)
			}
		})
	}
}

func BenchmarkPatternCompile(b *testing.B) {
	for _, c := range schemaPatterns {
		schema := `{"pattern":"` + c.pattern + `"}`
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Compile([]byte(schema)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
