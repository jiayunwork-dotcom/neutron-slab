package numeric

import (
	"fmt"
	"math"
)

// IterationStep records one step of an inverse-power iteration.
type IterationStep struct {
	Index    int
	Lambda   float64
	Residual float64
}

// InversePowerIteration solves the smallest generalized eigenvalue of
// A x = lambda F x by inverse iteration. The vector v is iterated in place
// and returned alongside the converged eigenvalue and the step history.
func InversePowerIteration(t *Tridiag, fScale float64, v []float64, maxIters int, tol float64) (float64, []float64, []IterationStep, error) {
	if len(v) != t.N {
		return 0, v, nil, fmt.Errorf("start vector length %d does not match operator order %d", len(v), t.N)
	}
	steps := make([]IterationStep, 0, 32)
	lambdaPrev := 0.0
	for iter := 0; iter < maxIters; iter++ {
		rhs := make([]float64, len(v))
		for i := range v {
			rhs[i] = fScale * v[i]
		}
		y, err := t.Solve(rhs)
		if err != nil {
			return 0, v, steps, fmt.Errorf("inverse iteration step %d: %w", iter, err)
		}
		norm := 0.0
		for _, yi := range y {
			norm += yi * yi
		}
		norm = math.Sqrt(norm)
		if norm == 0 {
			return 0, v, steps, fmt.Errorf("inverse iteration collapsed to the zero vector at step %d", iter)
		}
		for i := range v {
			v[i] = y[i] / norm
		}
		lambda, err := RayleighQuotient(t, fScale, v)
		if err != nil {
			return 0, v, steps, err
		}
		residual := 0.0
		if iter > 0 {
			residual = math.Abs(lambda - lambdaPrev)
		}
		steps = append(steps, IterationStep{Index: iter, Lambda: lambda, Residual: residual})
		if iter > 0 && residual <= tol*math.Abs(lambda) {
			return lambda, v, steps, nil
		}
		lambdaPrev = lambda
	}
	return 0, v, steps, fmt.Errorf("inverse iteration did not converge within %d steps", maxIters)
}
