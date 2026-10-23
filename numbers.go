package velo

import "math"

// Finite rejects NaN and positive or negative infinity.
func Finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
