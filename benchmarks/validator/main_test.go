package compare

import (
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net"
	"os"
	"runtime"
	"testing"
)

// upstreamSocket is the socket that the upstream uds_exists test creates.
const upstreamSocket = "/tmp/test_validator.sock"

// TestMain gives the replay the file system of the upstream tests. The
// testdata directory holds the file of the file and directory tests.
func TestMain(m *testing.M) {
	os.Exit(runUpstream(m))
}

func runUpstream(m *testing.M) int {
	if runtime.GOOS != "windows" {
		if _, err := os.Lstat(upstreamSocket); errors.Is(err, fs.ErrNotExist) {
			listener, err := net.Listen("unix", upstreamSocket)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			defer listener.Close()
		}
	}
	if err := writeUpstreamImages(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll("testdata/tmp")
	return m.Run()
}

// writeUpstreamImages writes the images that the upstream image and mimetype
// tests encode in t.TempDir. The importer maps that directory to testdata/tmp.
func writeUpstreamImages() error {
	if err := os.MkdirAll("testdata/tmp", 0o755); err != nil {
		return err
	}
	file, err := os.Create("testdata/tmp/image.png")
	if err != nil {
		return err
	}
	err = png.Encode(file, image.NewRGBA(image.Rect(0, 0, 10, 10)))
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	if file, err = os.Create("testdata/tmp/image.jpg"); err != nil {
		return err
	}
	err = jpeg.Encode(file, image.NewGray(image.Rect(0, 0, 10, 10)), &jpeg.Options{})
	return errors.Join(err, file.Close())
}
