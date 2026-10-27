package compare

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net"
	"os"
	"path/filepath"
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
		listener, err := listenUpstreamSocket()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if listener != nil {
			defer listener.Close()
		}
	}
	// The images stay after the run, because a parallel test process, such
	// as a mutation test run, can still read them. Git ignores testdata/tmp.
	if err := writeUpstreamImages(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

// listenUpstreamSocket creates the upstream socket. It returns no listener when
// another test process serves the socket, such as the coordinator of a fuzz
// worker. It replaces a socket that an interrupted run left behind, because
// the upstream test cannot bind a stale socket.
func listenUpstreamSocket() (net.Listener, error) {
	if conn, err := net.Dial("unix", upstreamSocket); err == nil {
		return nil, conn.Close()
	}
	if err := os.Remove(upstreamSocket); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	listener, err := net.Listen("unix", upstreamSocket)
	if err != nil {
		// A parallel test process, such as a mutation test run, can create
		// the socket after the first dial. Then that process serves it.
		if info, statErr := os.Stat(upstreamSocket); statErr == nil && info.Mode().Type() == fs.ModeSocket {
			return nil, nil
		}
	}
	return listener, err
}

// writeUpstreamImages writes the images that the upstream image and mimetype
// tests encode in t.TempDir. The importer maps that directory to testdata/tmp.
func writeUpstreamImages() error {
	if err := os.MkdirAll("testdata/tmp", 0o755); err != nil {
		return err
	}
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		return err
	}
	if err := replaceFile("testdata/tmp/image.png", data.Bytes()); err != nil {
		return err
	}
	data.Reset()
	if err := jpeg.Encode(&data, image.NewGray(image.Rect(0, 0, 10, 10)), &jpeg.Options{}); err != nil {
		return err
	}
	return replaceFile("testdata/tmp/image.jpg", data.Bytes())
}

// replaceFile writes name in one rename, so a parallel fuzz worker never reads
// a partial image.
func replaceFile(name string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(name), "image-")
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err == nil {
		err = os.Rename(file.Name(), name)
	}
	if err != nil {
		os.Remove(file.Name())
	}
	return err
}
