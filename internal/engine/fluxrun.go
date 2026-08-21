package engine

import (
	"fmt"
	"strings"

	"neutron-slab/internal/core"
)

// RunFlux renders the fundamental-mode profile sampled across the slab.
// The report states the peak, the near-zero boundary values and the
// non-negativity of the physical profile.
func RunFlux(in Input, points int) (string, error) {
	if err := in.Validate(); err != nil {
		return "", err
	}
	m := in.material()
	samples := core.SampleFlux(points, m.ThicknessCm)
	peak, peakX, minValue := core.ProfileSummary(samples)
	left, right := core.BoundaryValues(samples)
	var b strings.Builder
	b.WriteString("neutron-slab flux\n")
	fmt.Fprintf(&b, "  thickness = %10.6g cm\n", m.ThicknessCm)
	fmt.Fprintf(&b, "  samples   = %d\n", len(samples))
	fmt.Fprintf(&b, "  peak      = %10.6g at x = %10.6g cm\n", peak, peakX)
	fmt.Fprintf(&b, "  peak/avg  = %10.6g (average flux 2/pi)\n", core.PeakToAverageRatio())
	fmt.Fprintf(&b, "  boundary  = %10.6g / %10.6g (near zero expected)\n", left, right)
	fmt.Fprintf(&b, "  minimum   = %10.6g (>= 0 expected)\n", minValue)
	b.WriteString("        x (cm)        flux\n")
	for _, p := range samples {
		fmt.Fprintf(&b, "  %12.6f  %12.6f\n", p.X, p.Flux)
	}
	return b.String(), nil
}
