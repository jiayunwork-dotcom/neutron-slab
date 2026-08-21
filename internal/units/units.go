// Package units pins the unit system shared by every neutronics formula.
//
// Lengths and the diffusion coefficient D are expressed in cm. Macroscopic
// cross sections are expressed in 1/cm. A microscopic cross section given in
// barn is converted with the fixed factor 1 barn = 1e-24 cm^2, and the atom
// number density is expressed in 1/cm^3.
package units

// BarnCm2 is one barn expressed in cm^2. The conversion factor is pinned
// here and reused by every macro/micro cross-section helper.
const BarnCm2 = 1e-24

// CmPerMeter keeps the SI prefix conversion explicit for length inputs.
const CmPerMeter = 100.0

// Avogadro is the mole constant used by the density conversions.
const Avogadro = 6.02214076e23

// DiffusionCoefficientCm marks a diffusion coefficient in cm.
func DiffusionCoefficientCm(value float64) float64 { return value }

// ThicknessCm marks a slab thickness in cm.
func ThicknessCm(value float64) float64 { return value }

// MacroCrossSectionCm1 marks a macroscopic cross section in 1/cm.
func MacroCrossSectionCm1(value float64) float64 { return value }

// BucklingSqCm2 marks a squared buckling in 1/cm^2.
func BucklingSqCm2(value float64) float64 { return value }

// DiffusionLengthSqCm2 marks a squared diffusion length in cm^2.
func DiffusionLengthSqCm2(value float64) float64 { return value }
