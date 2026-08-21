package core

import "math"

// FundamentalFlux evaluates the cosine fundamental mode on [-t/2, t/2]. The
// profile is normalized to unity at the centre and vanishes at the zero-flux
// boundaries, so it never takes negative values inside the slab.
func FundamentalFlux(x, thicknessCm float64) float64 {
	return math.Cos(math.Pi * x / thicknessCm)
}

// NormalizeToPeak rescales a profile so its largest absolute sample equals
// one, preserving the sign of every sample.
func NormalizeToPeak(values []float64) []float64 {
	out := make([]float64, len(values))
	peak := 0.0
	for _, v := range values {
		if math.Abs(v) > peak {
			peak = math.Abs(v)
		}
	}
	if peak == 0 {
		return out
	}
	for i, v := range values {
		out[i] = v / peak
	}
	return out
}

// FirstPositiveIndex returns the index of the first strictly positive
// sample, or -1 when the profile has none.
func FirstPositiveIndex(values []float64) int {
	for i, v := range values {
		if v > 0 {
			return i
		}
	}
	return -1
}

// FundamentalFluxAtMaterial is a convenience wrapper for the same cosine
// mode built from a Material.
func FundamentalFluxAtMaterial(m Material, x float64) float64 {
	return FundamentalFlux(x, m.ThicknessCm)
}
