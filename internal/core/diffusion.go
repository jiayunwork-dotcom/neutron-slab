package core

import "math"

// DiffusionLengthSq returns L^2 = D / Sigma_a in cm^2. The squared
// diffusion length is the leakage scale of the single-group model; a larger
// L^2 means a stronger leakage term for the same geometry.
func DiffusionLengthSq(d, sigmaA float64) float64 {
	return d / sigmaA
}

// MaterialBucklingSq returns B_m^2 = (nu*Sigma_f - Sigma_a) / D in 1/cm^2.
// A positive material buckling means the fission source alone could sustain
// a critical infinite medium.
func MaterialBucklingSq(nuSigmaF, sigmaA, d float64) float64 {
	return (nuSigmaF - sigmaA) / d
}

// MaterialBuckling returns the square root of B_m^2. Values below zero are
// clamped to zero because a non-positive material buckling has no real
// curvature to balance.
func MaterialBuckling(nuSigmaF, sigmaA, d float64) float64 {
	return math.Sqrt(math.Max(MaterialBucklingSq(nuSigmaF, sigmaA, d), 0))
}

// InfiniteMultiplication returns k_inf = nu*Sigma_f / Sigma_a, the
// multiplication factor of the material without any leakage.
func InfiniteMultiplication(nuSigmaF, sigmaA float64) float64 {
	return applyKinf(nuSigmaF, sigmaA)
}

// ProductionExcess returns nu*Sigma_f - Sigma_a, the net source minus sink
// balance of the material.
func ProductionExcess(nuSigmaF, sigmaA float64) float64 {
	return nuSigmaF - sigmaA
}

// MeanFreePath returns the transport-scale quantity D * 3 / v_ave proxy
// used only to document why no extrapolation distance is applied. The
// zero-flux boundary model deliberately keeps the extrapolated surface at
// the physical edge.
func MeanFreePath(d, sigmaA float64) float64 {
	return 3.0 * DiffusionLengthSq(d, sigmaA) * sigmaA / 3.0
}
