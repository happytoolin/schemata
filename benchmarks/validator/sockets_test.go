package compare

import (
	"testing"

	"github.com/happytoolin/velo/examples/rules"
	"github.com/happytoolin/velo/internal/velotest"
)

// socketSeeds cover the host and port edges of the IP, TCP, UDP, and Unix
// address rules.
var socketSeeds = []string{
	"1.2.3.4", "::1", "::ffff:1.2.3.4", "fe80::1%en0", "1.2.3.4:80", "[::1]:80", "1.2.3.4:", "1.2.3.4:+80", "1.2.3.4:-1",
	"1.2.3.4:http", "1.2.3.4:domain", "1.2.3.4:65536", "1.2.3.4:4294967296", "[1.2.3.4]:80", "::1:80", "[::ffff:1.2.3.4]:80",
	"]:80", "]:", "x]:80", "[::1]80", "[fe80::1%en0]:80", "0.0.0.0:0", "localhost:80", "[::1]:http",
}

func TestEndpointsParity(t *testing.T) {
	for _, model := range []rules.Endpoints{
		{Host: "::1", Listen: "127.0.0.1:8080", Socket: "/tmp/velo.sock", Payload: []byte(`{"ok":true}`)},
		{Host: "1.2.3", Listen: "[::1]:http", Metrics: "10.0.0.1:", Mirror: "[::1]:80", Payload: []byte(" null ")},
		{Host: "localhost", Listen: "x]:80", Metrics: "[::1]:53", Mirror: "1.2.3.4:80", Socket: "\x00"},
	} {
		velotest.Modes(t, &model, playgroundIssues(nil, &model))
	}
}
