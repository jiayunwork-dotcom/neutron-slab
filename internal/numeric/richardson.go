package numeric

import "fmt"

// RichardsonExtrapolate combines two second-order solutions into a
// fourth-order estimate k* = (4*k_fine - k_coarse) / 3.
func RichardsonExtrapolate(coarse, fine float64) float64 {
	return (4*fine - coarse) / 3
}

// ExtrapolatedK solves on two grid resolutions and returns the
// Richardson-corrected fundamental multiplication factor.
func ExtrapolatedK(m Mesh, d, sigmaA, nuSigmaF float64, maxIters int, tol float64) (float64, error) {
	coarse, _, err := EffectiveK(m, d, sigmaA, nuSigmaF, maxIters, tol)
	if err != nil {
		return 0, fmt.Errorf("coarse solve for extrapolation: %w", err)
	}
	fine := Mesh{Left: m.Left, Right: m.Right, Cells: 2 * m.Cells, H: m.H / 2}
	refined, _, err := EffectiveK(fine, d, sigmaA, nuSigmaF, maxIters, tol)
	if err != nil {
		return 0, fmt.Errorf("fine solve for extrapolation: %w", err)
	}
	return RichardsonExtrapolate(coarse, refined), nil
}

// ExtrapolationGain returns the relative shift the Richardson correction
// applies to the fine-grid value.
func ExtrapolationGain(coarse, fine float64) float64 {
	if fine == 0 {
		return 0
	}
	extrapolated := RichardsonExtrapolate(coarse, fine)
	return (extrapolated - fine) / fine
}
