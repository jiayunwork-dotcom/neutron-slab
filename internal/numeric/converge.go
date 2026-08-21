package numeric

import (
	"fmt"
	"math"
)

// GridConvergence solves the same slab on a coarse and a refined grid and
// returns both multiplication factors together with the cell counts. The
// refined value is the reference.
func GridConvergence(d, sigmaA, nuSigmaF, halfThickness float64, cells int, tol float64) (coarseCells, refinedCells int, coarse, refined float64, err error) {
	coarseMesh, err := NewMesh(cells, -halfThickness, halfThickness)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("coarse grid: %w", err)
	}
	refinedMesh, err := NewMesh(2*cells, -halfThickness, halfThickness)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("refined grid: %w", err)
	}
	coarse, _, err = EffectiveK(coarseMesh, d, sigmaA, nuSigmaF, 2000, tol)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("coarse solve: %w", err)
	}
	refined, _, err = EffectiveK(refinedMesh, d, sigmaA, nuSigmaF, 2000, tol)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("refined solve: %w", err)
	}
	return cells, 2 * cells, coarse, refined, nil
}

// RefinementError returns the relative jump |coarse - refined| / |refined|.
func RefinementError(coarse, refined float64) float64 {
	if refined == 0 {
		return 0
	}
	return math.Abs(coarse-refined) / math.Abs(refined)
}

// ConvergenceStatus classifies a refinement jump against a tolerance.
func ConvergenceStatus(err, tol float64) string {
	if err <= tol {
		return "converged"
	}
	return "not converged"
}

// ConvergenceReport renders the coarse/refined pair for the CLI.
func ConvergenceReport(coarseCells, refinedCells int, coarse, refined float64) string {
	status := ConvergenceStatus(RefinementError(coarse, refined), 1e-3)
	return fmt.Sprintf("k(%d) = %.9g -> k(%d) = %.9g (rel jump %.3g, %s)",
		coarseCells, coarse, refinedCells, refined, RefinementError(coarse, refined), status)
}
