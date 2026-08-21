// Package core evaluates the analytic single-group diffusion model of a
// bare slab: material buckling, geometric buckling, k_inf, k_eff and the
// criticality classification, all in the pinned cm / 1/cm unit system.
//
// The model is the textbook one-dimensional reactor:
//
//	L^2  = D / Sigma_a
//	k_inf = nu*Sigma_f / Sigma_a
//	B_m^2 = (nu*Sigma_f - Sigma_a) / D
//	B_g^2 = (pi / t)^2           (zero-flux boundaries at x = +/- t/2)
//	k_eff = k_inf / (1 + L^2 B_g^2)
package core

import "neutron-slab/internal/units"

// Material bundles the four macroscopic inputs of the single-group model.
type Material struct {
	DiffusionCm   float64 // D, diffusion coefficient (cm)
	AbsorptionCm1 float64 // Sigma_a, absorption cross section (1/cm)
	ProductionCm1 float64 // nu*Sigma_f, fission production cross section (1/cm)
	ThicknessCm   float64 // t, full slab thickness (cm)
}

// Validate rejects every physically inadmissible combination: D <= 0,
// Sigma_a <= 0, nu*Sigma_f < 0 or a non-positive thickness.
func (m Material) Validate() error {
	if err := units.ValidateDiffusionCoefficient(m.DiffusionCm); err != nil {
		return err
	}
	if err := units.ValidateAbsorptionCrossSection(m.AbsorptionCm1); err != nil {
		return err
	}
	if err := units.ValidateProductionCrossSection(m.ProductionCm1); err != nil {
		return err
	}
	if err := units.ValidateThickness(m.ThicknessCm); err != nil {
		return err
	}
	return nil
}

// HalfThickness returns t/2, the distance from the centre to one boundary.
func (m Material) HalfThickness() float64 {
	return m.ThicknessCm / 2.0
}

// IsCapable reports whether the material alone could sustain a chain
// reaction in an infinite medium, i.e. k_inf > 1.
func (m Material) IsCapable() bool {
	return InfiniteMultiplication(m.ProductionCm1, m.AbsorptionCm1) > 1
}
