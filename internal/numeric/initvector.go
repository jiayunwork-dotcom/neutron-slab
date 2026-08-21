package numeric

import "math"

// CosineStart builds the analytic cosine mode sampled on the interior nodes
// as the initial guess of the inverse iteration. The analytic fundamental
// mode is a near-perfect start for the fundamental eigenvector and keeps
// the iteration positive throughout.
func CosineStart(m Mesh, thicknessCm float64) []float64 {
	n := m.Interior()
	v := make([]float64, n)
	for i := 0; i < n; i++ {
		x := m.Node(i + 1)
		v[i] = math.Cos(math.Pi * x / thicknessCm)
	}
	return v
}

// UnitStart builds a constant positive start vector.
func UnitStart(m Mesh) []float64 {
	n := m.Interior()
	v := make([]float64, n)
	for i := range v {
		v[i] = 1.0
	}
	return v
}
