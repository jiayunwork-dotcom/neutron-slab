package numeric

import "fmt"

// EffectiveK solves the diffusion criticality problem on the mesh and
// returns the fundamental multiplication factor together with the
// fundamental-mode flux vector (positive and unimodal). The analytic cosine
// mode seeds the inverse iteration.
func EffectiveK(m Mesh, d, sigmaA, nuSigmaF float64, maxIters int, tol float64) (float64, []float64, error) {
	if nuSigmaF == 0 {
		n := m.Interior()
		return 0, make([]float64, n), nil
	}
	t := DiffusionOperator(m, d, sigmaA)
	v := CosineStart(m, m.H*float64(m.Cells))
	lambda, vec, _, err := InversePowerIteration(&t, nuSigmaF, v, maxIters, tol)
	if err != nil {
		return 0, nil, fmt.Errorf("eigenvalue solve: %w", err)
	}
	return 1.0 / lambda, vec, nil
}

// EffectiveKWithHistory solves the same problem and also returns the
// iteration step history for diagnostics.
func EffectiveKWithHistory(m Mesh, d, sigmaA, nuSigmaF float64, maxIters int, tol float64) (float64, []float64, []IterationStep, error) {
	if nuSigmaF == 0 {
		n := m.Interior()
		return 0, make([]float64, n), nil, nil
	}
	t := DiffusionOperator(m, d, sigmaA)
	v := CosineStart(m, m.H*float64(m.Cells))
	lambda, vec, steps, err := InversePowerIteration(&t, nuSigmaF, v, maxIters, tol)
	if err != nil {
		return 0, nil, steps, fmt.Errorf("eigenvalue solve: %w", err)
	}
	return 1.0 / lambda, vec, steps, nil
}
