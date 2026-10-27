package velo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImageFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	png := write("a.png", "\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
	apng := write("a.apng", "\x89PNG\r\n\x1a\n\x00\x00\x00\x00acTL")
	heic := write("a.heic", "\x00\x00\x00\x18ftypheic\x00\x00\x00\x00")
	svg := write("a.svg", ` <svg xmlns="http://www.w3.org/2000/svg"/>`)
	text := write("a.txt", "plain text")
	for _, test := range []struct {
		path, mime string
		image      bool
	}{
		{"", "", false}, {dir, "", false}, {filepath.Join(dir, "missing"), "", false},
		{png, "image/png", true}, {apng, "image/apng", false}, {heic, "image/heic", false},
		{svg, "image/svg+xml", true}, {text, "", false},
	} {
		if got := FileImageType(test.path); got != test.mime || Image(test.path) != test.image {
			t.Errorf("%s: type=%q image=%t", test.path, got, Image(test.path))
		}
	}
}
