package core

import "math"

// GeometricBuckling returns B_g = pi / t in 1/cm for the fundamental cosine
// mode of a bare slab with zero-flux boundaries at x = +/- t/2.
func GeometricBuckling(thicknessCm float64) float64 {
	return math.Pi / thicknessCm
}

// GeometricBucklingSq returns B_g^2 = (pi / t)^2 in 1/cm^2.
func GeometricBucklingSq(thicknessCm float64) float64 {
	b := GeometricBuckling(thicknessCm)
	return b * b
}

// CriticalThickness inverts the curvature balance B_g^2 = B_m^2 and returns
// the thickness (cm) at which the slab becomes critical. A non-positive
// material buckling cannot be balanced by geometry and yields an infinite
// thickness.
func CriticalThickness(materialBucklingSq float64) float64 {
	if materialBucklingSq <= 0 {
		return math.Inf(1)
	}
	return math.Pi / math.Sqrt(materialBucklingSq)
}

// HasCriticalThickness reports whether a finite critical thickness exists.
func HasCriticalThickness(materialBucklingSq float64) bool {
	return materialBucklingSq > 0
}
