package numeric

import "fmt"

// Solve applies the Thomas algorithm to A x = b and returns the solution.
// The right-hand side slice is left untouched. For the symmetric positive-
// definite operators built here the pivots stay strictly positive.
func (t *Tridiag) Solve(b []float64) ([]float64, error) {
	n := t.N
	if len(b) != n {
		return nil, fmt.Errorf("tridiagonal solve needs a right-hand side of length %d, got %d", n, len(b))
	}
	cprime := make([]float64, n)
	dprime := make([]float64, n)
	if t.Diag[0] == 0 {
		return nil, fmt.Errorf("tridiagonal pivot 0 is zero")
	}
	cprime[0] = t.Upper[0] / t.Diag[0]
	dprime[0] = b[0] / t.Diag[0]
	for i := 1; i < n; i++ {
		m := t.Diag[i] - t.Lower[i]*cprime[i-1]
		if m == 0 {
			return nil, fmt.Errorf("tridiagonal pivot %d is zero", i)
		}
		if i < n-1 {
			cprime[i] = t.Upper[i] / m
		}
		dprime[i] = (b[i] - t.Lower[i]*dprime[i-1]) / m
	}
	x := make([]float64, n)
	x[n-1] = dprime[n-1]
	for i := n - 2; i >= 0; i-- {
		x[i] = dprime[i] - cprime[i]*x[i+1]
	}
	return x, nil
}
