package gen

import (
	"bytes"
	"go/format"
	"testing"
)

func TestTidyLoops(t *testing.T) {
	for _, test := range []struct{ name, in, want string }{
		{
			"read index",
			"for i := range xs {\n_ = i\nif !ok(xs[i]) { return false }\n}",
			"for i := range xs {\nif !ok(xs[i]) { return false }\n}",
		},
		{
			"unread key",
			"for k, v := range m {\n_ = k\n_ = v\nif !ok(v) { return false }\n}",
			"for _, v := range m {\nif !ok(v) { return false }\n}",
		},
		{
			"unread value",
			"for _, k := range keys {\n_ = k\nv := m[k]\n_ = v\nif !ok(k) { return false }\n}",
			"for _, k := range keys {\nif !ok(k) { return false }\n}",
		},
		{
			"nothing read",
			"for _, k := range keys {\n_ = k\nv := m[k]\n_ = v\n}",
			"for range keys {\n}",
		},
		{
			"read in a definition",
			"for k := range m {\n_ = k\nv := m[k]\n_ = v\nif !ok(v) { return false }\n}",
			"for k := range m {\nv := m[k]\nif !ok(v) { return false }\n}",
		},
		{
			"no blank read",
			"for k, v := range m {\nuse(k, v)\n}",
			"for k, v := range m {\nuse(k, v)\n}",
		},
	} {
		in := "func f() bool {\n" + test.in + "\nreturn true\n}\n"
		want := "func f() bool {\n" + test.want + "\nreturn true\n}\n"
		got, err := format.Source(tidyLoops([]byte(in)))
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		if wantFormatted, _ := format.Source([]byte(want)); !bytes.Equal(got, wantFormatted) {
			t.Errorf("%s:\n%s\nwant:\n%s", test.name, got, wantFormatted)
		}
	}
}
