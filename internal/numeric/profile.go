package numeric

// ExtendedFlux maps an interior-node vector onto the full grid including
// the zero boundary nodes.
func ExtendedFlux(m Mesh, interior []float64) []float64 {
	out := make([]float64, m.Cells+1)
	for i, v := range interior {
		out[i+1] = v
	}
	return out
}

// PeakFlux returns the largest entry of a flux vector.
func PeakFlux(flux []float64) float64 {
	peak := 0.0
	for _, v := range flux {
		if v > peak {
			peak = v
		}
	}
	return peak
}

// MinFlux returns the smallest entry of a flux vector.
func MinFlux(flux []float64) float64 {
	if len(flux) == 0 {
		return 0
	}
	min := flux[0]
	for _, v := range flux[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

// IsNonNegative reports whether no sample of the vector is negative.
func IsNonNegative(flux []float64) bool {
	for _, v := range flux {
		if v < 0 {
			return false
		}
	}
	return true
}

// CenterIndex returns the index of the node closest to the mesh centre.
func (m Mesh) CenterIndex() int {
	half := (m.Left + m.Right) / 2.0
	for i := 0; i <= m.Cells; i++ {
		if m.Node(i) >= half {
			return i
		}
	}
	return m.Cells
}
