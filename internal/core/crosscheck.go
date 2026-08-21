package core

import "math"

// AgreementThreshold is the relative tolerance for the analytic versus
// numeric cross check on a fine grid.
const AgreementThreshold = 5e-3

// RelativeDifference returns |a-b| / max(|a|, |b|) with a guard against
// both values being zero.
func RelativeDifference(a, b float64) float64 {
	scale := math.Max(math.Abs(a), math.Abs(b))
	if scale == 0 {
		return 0
	}
	return math.Abs(a-b) / scale
}

// AlmostEqual reports whether the relative difference stays below tol.
func AlmostEqual(a, b, tol float64) bool {
	return RelativeDifference(a, b) <= tol
}

// MonotoneRising reports whether each next value exceeds its predecessor.
func MonotoneRising(values []float64) bool {
	for i := 1; i < len(values); i++ {
		if !(values[i] > values[i-1]) {
			return false
		}
	}
	return true
}

// MonotoneFalling reports whether each next value is below its predecessor.
func MonotoneFalling(values []float64) bool {
	for i := 1; i < len(values); i++ {
		if !(values[i] < values[i-1]) {
			return false
		}
	}
	return true
}
