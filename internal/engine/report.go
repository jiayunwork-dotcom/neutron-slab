package engine

import (
	"fmt"
	"strings"

	"neutron-slab/internal/core"
)

// Report renders the keff summary with every number pinned by the prompt:
// k_inf, k_eff, B_g^2, B_m^2 and the criticality verdict.
func (r Result) Report() string {
	var b strings.Builder
	b.WriteString("neutron-slab keff\n")
	fmt.Fprintf(&b, "  D                = %10.6g cm\n", r.Material.DiffusionCm)
	fmt.Fprintf(&b, "  Sigma_a          = %10.6g 1/cm\n", r.Material.AbsorptionCm1)
	fmt.Fprintf(&b, "  nu*Sigma_f       = %10.6g 1/cm\n", r.Material.ProductionCm1)
	fmt.Fprintf(&b, "  thickness        = %10.6g cm\n", r.Material.ThicknessCm)
	fmt.Fprintf(&b, "  boundary         = %s\n", core.BoundaryDescription())
	fmt.Fprintf(&b, "  L^2 = D/Sigma_a  = %10.6g cm^2\n", r.DiffusionLengthSq)
	fmt.Fprintf(&b, "  k_inf            = %10.6g\n", r.InfiniteK)
	fmt.Fprintf(&b, "  B_m^2            = %10.6g 1/cm^2\n", r.MaterialBucklingSq)
	fmt.Fprintf(&b, "  B_g^2            = %10.6g 1/cm^2\n", r.GeometricBucklingSq)
	fmt.Fprintf(&b, "  L^2 * B_g^2      = %10.6g\n", r.LeakageFactor)
	fmt.Fprintf(&b, "  1/(1+L^2*B_g^2)  = %10.6g\n", r.NonLeakage)
	fmt.Fprintf(&b, "  k_eff            = %10.6g\n", r.EffectiveK)
	fmt.Fprintf(&b, "  balance residual = %10.3g\n", core.BalanceResidual(r.Material))
	fmt.Fprintf(&b, "  leakage fraction = %10.6g\n", core.LeakageFraction(r.Material))
	fmt.Fprintf(&b, "  curvature judge  = %s\n", r.CriticalityBuckling)
	fmt.Fprintf(&b, "  k_eff judge      = %s\n", r.CriticalityK)
	if core.HasCriticalThickness(r.MaterialBucklingSq) {
		fmt.Fprintf(&b, "  critical t       = %10.6g cm (B_g^2 = B_m^2)\n", core.CriticalThickness(r.MaterialBucklingSq))
	} else {
		b.WriteString("  critical t       = none (k_inf <= 1)\n")
	}
	return b.String()
}
