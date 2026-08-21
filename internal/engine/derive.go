package engine

import "neutron-slab/internal/units"

// InputFromMicro builds an Input from an atom number density (1/cm^3) and
// microscopic cross sections in barn, exercising the pinned conversion
// 1 barn = 1e-24 cm^2.
func InputFromMicro(density, d, sigmaABarn, nuSigmaFBarn, thickness float64) Input {
	return Input{
		DiffusionCoefficientCm: d,
		SigmaAPerCm:            units.MacroFromBarn(density, sigmaABarn),
		NuSigmaFPerCm:          units.MacroFromBarn(density, nuSigmaFBarn),
		ThicknessCm:            thickness,
	}
}

// InputFromMassDensity builds an Input from a mass density and molar mass.
func InputFromMassDensity(rho, molarMass, d, sigmaABarn, nuSigmaFBarn, thickness float64) Input {
	n := units.NumberDensityFromBulk(rho, molarMass)
	return InputFromMicro(n, d, sigmaABarn, nuSigmaFBarn, thickness)
}

// MicroView reports the microscopic cross sections (barn) behind a
// macroscopic input for a given density.
func (in *Input) MicroView(density float64) (sigmaABarn, nuSigmaFBarn float64) {
	return units.BarnFromMacro(density, in.SigmaAPerCm),
		units.BarnFromMacro(density, in.NuSigmaFPerCm)
}

// MacroscopicInspection lists the four raw fields with their pinned units.
func (in *Input) MacroscopicInspection() []SummaryRow {
	return []SummaryRow{
		{Label: "D", Value: units.FormatCm(in.DiffusionCoefficientCm)},
		{Label: "Sigma_a", Value: units.FormatPerCm(in.SigmaAPerCm)},
		{Label: "nu*Sigma_f", Value: units.FormatPerCm(in.NuSigmaFPerCm)},
		{Label: "thickness", Value: units.FormatCm(in.ThicknessCm)},
	}
}
