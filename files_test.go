package velo

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFileRules(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	sep := string(os.PathSeparator)
	missing := filepath.Join(dir, "missing")
	for _, test := range []struct {
		s                            string
		file, dir, filePath, dirPath bool
	}{
		{"", false, false, false, false},
		{" ", false, false, false, false},
		{file, true, false, true, false},
		{dir, false, true, false, true},
		{dir + sep, false, true, false, true},
		{missing, false, false, true, false},
		{missing + sep, false, false, false, true},
		{missing + "\x00", false, false, false, false},
		{missing + "\x00" + sep, false, false, false, false},
	} {
		if File(test.s) != test.file || Dir(test.s) != test.dir || FilePath(test.s) != test.filePath || DirPath(test.s) != test.dirPath {
			t.Errorf("%q: file=%t dir=%t filepath=%t dirpath=%t", test.s, File(test.s), Dir(test.s), FilePath(test.s), DirPath(test.s))
		}
	}
	if UnixSocketExists("") || UnixSocketExists(file) || UnixSocketExists(dir) || UnixSocketExists(missing) {
		t.Error("UnixSocketExists accepted a value that is not a socket")
	}
	if runtime.GOOS == "windows" {
		return
	}
	// A socket path must be short, so it uses a short temporary directory.
	short, err := os.MkdirTemp("", "velo")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(short)
	socket := filepath.Join(short, "s.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if !UnixSocketExists(socket) || !File(socket) || Dir(socket) {
		t.Errorf("socket: uds=%t file=%t dir=%t", UnixSocketExists(socket), File(socket), Dir(socket))
	}
	if runtime.GOOS == "linux" && UnixSocketExists("@velo-missing-abstract-socket") {
		t.Error("UnixSocketExists accepted a missing abstract socket")
	}
}
