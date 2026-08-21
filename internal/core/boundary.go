package core

// BoundaryKind identifies the boundary model pinned by the README.
type BoundaryKind int

const (
	// ZeroFlux pins phi = 0 at x = +/- t/2. No extrapolation distance is
	// applied; the extrapolated surface coincides with the physical edge,
	// so the geometric buckling depends on the thickness alone.
	ZeroFlux BoundaryKind = iota
)

func (b BoundaryKind) String() string {
	switch b {
	case ZeroFlux:
		return "zero-flux at x = +/- t/2"
	default:
		return "unknown"
	}
}

// Boundary returns the pinned boundary model of this codebase.
func Boundary() BoundaryKind {
	return ZeroFlux
}

// BoundaryDescription returns the one-line boundary statement used by the
// CLI reports.
func BoundaryDescription() string {
	return Boundary().String()
}

// ExtrapolationDistance returns the extrapolation distance of the pinned
// boundary model. The zero-flux model uses none, so the value is always
// zero and D/Sigma_a is never needed for a surface correction.
func ExtrapolationDistance() float64 {
	return 0
}
