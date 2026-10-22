package compare

import (
	"errors"
	"fmt"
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
	return m.Run()
}
