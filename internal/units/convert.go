package units

import "math"

// MacroFromBarn builds a macroscopic cross section (1/cm) from an atom
// number density (1/cm^3) and a microscopic cross section (barn):
//
//	Sigma [1/cm] = N [1/cm^3] * sigma [barn] * 1e-24 [cm^2/barn].
func MacroFromBarn(density, micro float64) float64 {
	return density * micro * BarnCm2
}

// BarnFromMacro inverts MacroFromBarn and reports NaN for a zero density.
func BarnFromMacro(density, macro float64) float64 {
	if density == 0 {
		return math.NaN()
	}
	return macro / (density * BarnCm2)
}

// MacroToMicro is an alias of BarnFromMacro kept for call sites that name
// the microscopic side explicitly.
func MacroToMicro(density, macro float64) float64 {
	return BarnFromMacro(density, macro)
}

// MicroToMacro is an alias of MacroFromBarn for symmetric naming.
func MicroToMacro(density, micro float64) float64 {
	return MacroFromBarn(density, micro)
}

// AtomsPerCm3FromDensity converts a mass density (g/cm^3) to an atom number
// density (1/cm^3) given the molar mass (g/mol).
func AtomsPerCm3FromDensity(rho, molarMass float64) float64 {
	return rho / molarMass * Avogadro
}

// NumberDensityFromBulk fills the atom number density of a pure element
// from its mass density and molar mass.
func NumberDensityFromBulk(rho, molarMass float64) float64 {
	return AtomsPerCm3FromDensity(rho, molarMass)
}

// CrossSectionPair is a microscopic (barn) and macroscopic (1/cm) view of
// the same cross section for a fixed density.
type CrossSectionPair struct {
	DensityCm3 float64
	MicroBarn  float64
	MacroCm1   float64
}

// PairFromMicro builds a CrossSectionPair from a density and a micro value.
func PairFromMicro(density, micro float64) CrossSectionPair {
	return CrossSectionPair{
		DensityCm3: density,
		MicroBarn:  micro,
		MacroCm1:   MacroFromBarn(density, micro),
	}
}

// PairFromMacro builds a CrossSectionPair from a density and a macro value.
func PairFromMacro(density, macro float64) CrossSectionPair {
	return CrossSectionPair{
		DensityCm3: density,
		MicroBarn:  BarnFromMacro(density, macro),
		MacroCm1:   macro,
	}
}
