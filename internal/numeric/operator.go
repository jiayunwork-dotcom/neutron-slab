package numeric

import (
	"fmt"
	"math"
)

// Tridiag stores the three diagonals of a symmetric positive-definite
// diffusion operator of order n.
type Tridiag struct {
	N     int
	Lower []float64
	Diag  []float64
	Upper []float64
}

// DiffusionOperator assembles the finite-difference operator
// -D * d2/dx2 + Sigma_a on the interior nodes of the mesh. The flux is
// pinned to zero at both boundary nodes, matching the pinned boundary model.
func DiffusionOperator(m Mesh, d, sigmaA float64) Tridiag {
	n := m.Interior()
	t := Tridiag{
		N:     n,
		Lower: make([]float64, n),
		Diag:  make([]float64, n),
		Upper: make([]float64, n),
	}
	coef := d / (m.H * m.H)
	for i := 0; i < n; i++ {
		t.Diag[i] = 2*coef + sigmaA
		if i > 0 {
			t.Lower[i] = -coef
		}
		if i < n-1 {
			t.Upper[i] = -coef
		}
	}
	return t
}

// MatVec multiplies the operator by the vector v and returns A v.
func (t *Tridiag) MatVec(v []float64) ([]float64, error) {
	if len(v) != t.N {
		return nil, fmt.Errorf("operator order %d cannot multiply a vector of length %d", t.N, len(v))
	}
	out := make([]float64, t.N)
	for i := 0; i < t.N; i++ {
		out[i] = t.Diag[i] * v[i]
		if i > 0 {
			out[i] += t.Lower[i] * v[i-1]
		}
		if i < t.N-1 {
			out[i] += t.Upper[i] * v[i+1]
		}
	}
	return out, nil
}

// Symmetric reports whether the stored diagonals are symmetric within a
// rounding tolerance; used by the residual checks.
func (t *Tridiag) Symmetric(tol float64) bool {
	for i := 0; i < t.N; i++ {
		if i > 0 {
			if !closeTo(t.Lower[i], t.Upper[i-1], tol) {
				return false
			}
		}
	}
	return true
}

func closeTo(a, b, tol float64) bool {
	scale := math.Abs(a) + math.Abs(b)
	if scale == 0 {
		return true
	}
	return math.Abs(a-b) <= tol*scale
}
