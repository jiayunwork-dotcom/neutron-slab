package numeric

import "fmt"

// RayleighQuotient evaluates v^T A v / v^T F v for the generalized problem
// A x = lambda F x, where F is a scaled identity with scale nu*Sigma_f. The
// quotient converges to the eigenvalue of the dominant iteration direction.
func RayleighQuotient(t *Tridiag, fScale float64, v []float64) (float64, error) {
	av, err := t.MatVec(v)
	if err != nil {
		return 0, err
	}
	num, den := 0.0, 0.0
	for i := range v {
		num += v[i] * av[i]
		den += fScale * v[i] * v[i]
	}
	if den == 0 {
		return 0, fmt.Errorf("Rayleigh quotient denominator is zero (nu*Sigma_f = 0?)")
	}
	return num / den, nil
}

// GeneralizedRayleighQuotient evaluates the quotient with an arbitrary
// positive-definite mass vector used by the shifted iteration diagnostics.
func GeneralizedRayleighQuotient(t *Tridiag, mass []float64, v []float64) (float64, error) {
	if len(mass) != len(v) || len(v) != t.N {
		return 0, fmt.Errorf("Rayleigh quotient size mismatch (order %d)", t.N)
	}
	av, err := t.MatVec(v)
	if err != nil {
		return 0, err
	}
	num, den := 0.0, 0.0
	for i := range v {
		num += v[i] * av[i]
		den += mass[i] * v[i] * v[i]
	}
	if den == 0 {
		return 0, fmt.Errorf("Rayleigh quotient denominator is zero")
	}
	return num / den, nil
}
