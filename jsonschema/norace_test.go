//go:build !race

package jsonschema

// raceEnabled reports whether the race detector runs. It makes sync.Pool drop
// values at random, so allocation counts vary between runs.
const raceEnabled = false
