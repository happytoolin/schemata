package compare

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path"
	"testing"
)

// archiveFile is one JSON file of a test archive.
type archiveFile struct {
	name string // The path in the archive.
	body []byte
}

// readArchive returns the JSON files of the gzip-compressed tar file name, in
// archive order. The archives hold copies of the tests of other projects.
func readArchive(tb testing.TB, name string) []archiveFile {
	tb.Helper()
	file, err := os.Open(name)
	if err != nil {
		tb.Fatal(err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		tb.Fatal(err)
	}
	var files []archiveFile
	r := tar.NewReader(unzipped)
	for {
		header, err := r.Next()
		if errors.Is(err, io.EOF) {
			return files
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
		files = append(files, archiveFile{header.Name, body})
	}
}
