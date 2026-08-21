package core

import "math"

// AverageFlux returns the spatial average of the normalized fundamental
// mode over [-t/2, t/2]: 2/pi, independent of the thickness.
func AverageFlux() float64 {
	return 2.0 / math.Pi
}

// PeakToAverageRatio returns the peaking factor of the cosine mode, the
// ratio of the centre value to the spatial average.
func PeakToAverageRatio() float64 {
	return math.Pi / 2.0
}

// EscapeProbability returns the leakage probability 1 - P_NL of the slab.
func EscapeProbability(diffusionLengthSq, geometricBucklingSq float64) float64 {
	return 1.0 - NonLeakageProbability(diffusionLengthSq, geometricBucklingSq)
}

// AbsorptionReactionRate returns Sigma_a * <phi> per unit length.
func AbsorptionReactionRate(m Material) float64 {
	return m.AbsorptionCm1 * AverageFlux()
}

// ProductionReactionRate returns nu*Sigma_f * <phi> per unit length.
func ProductionReactionRate(m Material) float64 {
	return m.ProductionCm1 * AverageFlux()
}

// RateRatio returns the infinite-medium reaction rate ratio, identical to
// k_inf by construction.
func RateRatio(m Material) float64 {
	return ProductionReactionRate(m) / AbsorptionReactionRate(m)
}

// MeanDiffusionLength returns L = sqrt(D / Sigma_a) in cm.
func MeanDiffusionLength(d, sigmaA float64) float64 {
	return math.Sqrt(DiffusionLengthSq(d, sigmaA))
}

// DiffusionArea returns the same quantity as MeanDiffusionLength squared,
// kept under the classical name for readers of the reactor physics
// literature.
func DiffusionArea(d, sigmaA float64) float64 {
	return DiffusionLengthSq(d, sigmaA)
}
