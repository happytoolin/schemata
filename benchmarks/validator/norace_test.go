//go:build !race

package compare

// raceEnabled reports whether the race detector runs. It makes the slow
// comparison tests skip, because the compared rules share no memory.
const raceEnabled = false
