package numeric

import (
	"fmt"
	"math"
)

// ShiftedInverseIteration solves the generalized eigenvalue A x = lambda F x
// closest to a shift sigma. The shift keeps the iteration away from slow
// regions; with sigma = 0 it reduces to the plain inverse iteration.
func ShiftedInverseIteration(t *Tridiag, fScale, sigma float64, v []float64, maxIters int, tol float64) (float64, []float64, error) {
	if len(v) != t.N {
		return 0, v, fmt.Errorf("start vector length %d does not match operator order %d", len(v), t.N)
	}
	// B = A - sigma*F is solved instead of A. The largest eigenvalue mu of
	// B^-1 F gives lambda = sigma + 1/mu.
	shifted := shiftedOperator(t, fScale, sigma)
	muPrev := 0.0
	for iter := 0; iter < maxIters; iter++ {
		rhs := make([]float64, len(v))
		for i := range v {
			rhs[i] = fScale * v[i]
		}
		y, err := shifted.Solve(rhs)
		if err != nil {
			return 0, v, fmt.Errorf("shifted iteration step %d: %w", iter, err)
		}
		norm := 0.0
		for _, yi := range y {
			norm += yi * yi
		}
		norm = math.Sqrt(norm)
		if norm == 0 {
			return 0, v, fmt.Errorf("shifted iteration collapsed to zero at step %d", iter)
		}
		for i := range v {
			v[i] = y[i] / norm
		}
		mu, err := RayleighQuotient(&shifted, fScale, v)
		if err != nil {
			return 0, v, err
		}
		if iter > 0 && math.Abs(mu-muPrev) <= tol*math.Abs(mu) {
			return sigma + 1.0/mu, v, nil
		}
		muPrev = mu
	}
	return 0, v, fmt.Errorf("shifted iteration did not converge within %d steps", maxIters)
}

// shiftedOperator builds A - sigma*F with F = fScale*I.
func shiftedOperator(t *Tridiag, fScale, sigma float64) Tridiag {
	s := Tridiag{N: t.N, Lower: make([]float64, t.N), Diag: make([]float64, t.N), Upper: make([]float64, t.N)}
	copy(s.Lower, t.Lower)
	copy(s.Diag, t.Diag)
	copy(s.Upper, t.Upper)
	for i := range s.Diag {
		s.Diag[i] -= sigma * fScale
	}
	return s
}
