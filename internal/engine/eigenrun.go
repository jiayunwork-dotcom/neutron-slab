package engine

import (
	"fmt"
	"math"
	"strings"

	"neutron-slab/internal/numeric"
)

// RunEigen solves the diffusion eigenvalue problem on a finite-difference
// grid and compares the numeric fundamental k with the analytic k_eff. The
// residual norm and the flux peak complete the diagnostics.
func RunEigen(in Input, cells int) (string, error) {
	if err := in.Validate(); err != nil {
		return "", err
	}
	m := in.material()
	mesh, err := numeric.SlabMesh(cells, m.ThicknessCm)
	if err != nil {
		return "", err
	}
	kDiff, vec, err := numeric.EffectiveK(mesh, m.DiffusionCm, m.AbsorptionCm1, m.ProductionCm1, 2000, 1e-9)
	if err != nil {
		return "", err
	}
	analytic, err := Run(in)
	if err != nil {
		return "", err
	}
	t := numeric.DiffusionOperator(mesh, m.DiffusionCm, m.AbsorptionCm1)
	lambda := 1.0 / kDiff
	residual, err := numeric.ResidualNorm(&t, m.ProductionCm1, lambda, vec)
	if err != nil {
		return "", err
	}
	rel := 0.0
	if analytic.EffectiveK != 0 {
		rel = math.Abs(kDiff-analytic.EffectiveK) / math.Abs(analytic.EffectiveK)
	}
	extrapolated, err := numeric.ExtrapolatedK(mesh, m.DiffusionCm, m.AbsorptionCm1, m.ProductionCm1, 2000, 1e-9)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("neutron-slab eigen\n")
	fmt.Fprintf(&b, "  grid     = %d cells, h = %10.6g cm\n", cells, mesh.H)
	fmt.Fprintf(&b, "  k_diff   = %14.10g\n", kDiff)
	fmt.Fprintf(&b, "  k_eff    = %14.10g (analytic)\n", analytic.EffectiveK)
	fmt.Fprintf(&b, "  richardson = %14.10g\n", extrapolated)
	fmt.Fprintf(&b, "  |diff|   = %10.3g\n", math.Abs(kDiff-analytic.EffectiveK))
	fmt.Fprintf(&b, "  relative = %10.3g\n", rel)
	fmt.Fprintf(&b, "  residual = %10.3g\n", residual)
	fmt.Fprintf(&b, "  flux max = %10.6g (positive fundamental mode)\n", numeric.PeakFlux(vec))
	fmt.Fprintf(&b, "  flux min = %10.6g (>= 0 expected)\n", numeric.MinFlux(vec))
	return b.String(), nil
}
