// Package numeric discretises the one-group diffusion equation on a uniform
// grid and solves the criticality problem
//
//	-D phi'' + Sigma_a phi = (1/k) nu*Sigma_f phi
//
// as a generalized eigenvalue problem with zero-flux boundaries. The finite-
// difference result approaches the analytic k_eff as the grid is refined.
package numeric

import "fmt"

// Mesh is a uniform grid over [Left, Right] with Cells cells and Cells+1
// nodes.
type Mesh struct {
	Left  float64
	Right float64
	Cells int
	H     float64
}

// NewMesh builds a uniform mesh and rejects degenerate or inverted spans.
func NewMesh(cells int, left, right float64) (Mesh, error) {
	if cells < 2 {
		return Mesh{}, fmt.Errorf("grid needs at least 2 cells, got %d", cells)
	}
	if right <= left {
		return Mesh{}, fmt.Errorf("invalid grid span [%v, %v]", left, right)
	}
	return Mesh{
		Left:  left,
		Right: right,
		Cells: cells,
		H:     (right - left) / float64(cells),
	}, nil
}

// Node returns the coordinate of node i for 0 <= i <= Cells.
func (m Mesh) Node(i int) float64 {
	return m.Left + float64(i)*m.H
}

// Interior reports the number of unknown flux nodes, i.e. Cells - 1.
func (m Mesh) Interior() int {
	return m.Cells - 1
}

// CellIndex returns the cell containing x, clamped to the grid.
func (m Mesh) CellIndex(x float64) int {
	idx := int((x - m.Left) / m.H)
	if idx < 0 {
		return 0
	}
	if idx >= m.Cells {
		return m.Cells - 1
	}
	return idx
}

// SlabMesh builds the symmetric mesh of a slab of full thickness t centred
// on the origin.
func SlabMesh(cells int, thicknessCm float64) (Mesh, error) {
	half := thicknessCm / 2.0
	return NewMesh(cells, -half, half)
}
