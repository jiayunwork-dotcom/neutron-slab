package units

import (
	"errors"
	"fmt"
)

// ErrInvalidQuantity is the shared cause wrapped by every validation error.
var ErrInvalidQuantity = errors.New("invalid quantity")

// ValidateDiffusionCoefficient guards D > 0.
func ValidateDiffusionCoefficient(d float64) error {
	if err := RequirePositive("diffusion coefficient D", d); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuantity, err)
	}
	return nil
}

// ValidateAbsorptionCrossSection guards Sigma_a > 0.
func ValidateAbsorptionCrossSection(sigmaA float64) error {
	if err := RequirePositive("absorption cross section Sigma_a", sigmaA); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuantity, err)
	}
	return nil
}

// ValidateProductionCrossSection guards nu*Sigma_f >= 0.
func ValidateProductionCrossSection(nuSigmaF float64) error {
	if err := RequireNonNegative("production cross section nu*Sigma_f", nuSigmaF); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuantity, err)
	}
	return nil
}

// ValidateThickness guards the slab thickness > 0.
func ValidateThickness(thickness float64) error {
	if err := RequirePositive("slab thickness", thickness); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuantity, err)
	}
	return nil
}
