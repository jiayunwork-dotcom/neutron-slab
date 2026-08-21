// Package engine wires the input JSON to the physics packages and renders
// the CLI output. It is the only package that knows the file schema.
package engine

// Input is the JSON schema of a slab criticality problem. Every field is a
// macroscopic quantity in the pinned unit system (cm and 1/cm).
type Input struct {
	DiffusionCoefficientCm float64 `json:"diffusion_coefficient_cm"`
	SigmaAPerCm            float64 `json:"sigma_a_per_cm"`
	NuSigmaFPerCm          float64 `json:"nu_sigma_f_per_cm"`
	ThicknessCm            float64 `json:"thickness_cm"`
}
