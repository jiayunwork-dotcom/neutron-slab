package numeric

import (
	"fmt"
	"math"
)

// ResidualNorm returns ||A v - lambda F v||_2 / (||A v||_2 + |lambda| ||F v||_2)
// as a relative measure of how well (lambda, v) solves the eigenproblem.
func ResidualNorm(t *Tridiag, fScale, lambda float64, v []float64) (float64, error) {
	av, err := t.MatVec(v)
	if err != nil {
		return 0, err
	}
	num, den := 0.0, 0.0
	for i := range v {
		res := av[i] - lambda*fScale*v[i]
		num += res * res
		den += av[i]*av[i] + lambda*lambda*fScale*fScale*v[i]*v[i]
	}
	if den == 0 {
		return 0, fmt.Errorf("residual denominator is zero")
	}
	return math.Sqrt(num / den), nil
}

// EffectiveKResidual solves the problem, computes the converged eigenvalue
// and returns the residual norm of the final pair.
func EffectiveKResidual(m Mesh, d, sigmaA, nuSigmaF float64, maxIters int, tol float64) (float64, float64, error) {
	k, v, err := EffectiveK(m, d, sigmaA, nuSigmaF, maxIters, tol)
	if err != nil {
		return 0, 0, err
	}
	t := DiffusionOperator(m, d, sigmaA)
	lambda := 1.0 / k
	res, err := ResidualNorm(&t, nuSigmaF, lambda, v)
	if err != nil {
		return 0, 0, err
	}
	return k, res, nil
}
