package engine

import "neutron-slab/internal/core"

// material converts the raw input into the physics data holder.
func (in *Input) material() core.Material {
	return core.Material{
		DiffusionCm:   in.DiffusionCoefficientCm,
		AbsorptionCm1: in.SigmaAPerCm,
		ProductionCm1: in.NuSigmaFPerCm,
		ThicknessCm:   in.ThicknessCm,
	}
}

// Validate rejects every physically inadmissible input before any run:
// D <= 0, Sigma_a <= 0, nu*Sigma_f < 0 or a non-positive thickness.
func (in *Input) Validate() error {
	return in.material().Validate()
}
