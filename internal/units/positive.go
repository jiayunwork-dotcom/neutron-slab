package units

import "fmt"

// RequirePositive returns an error when v is not strictly positive.
func RequirePositive(name string, v float64) error {
	if err := RequireFinite(name, v); err != nil {
		return err
	}
	if v <= 0 {
		return fmt.Errorf("%s must be positive, got %v", name, v)
	}
	return nil
}

// RequireNonNegative returns an error when v is negative. Zero is allowed.
func RequireNonNegative(name string, v float64) error {
	if err := RequireFinite(name, v); err != nil {
		return err
	}
	if v < 0 {
		return fmt.Errorf("%s must be non-negative, got %v", name, v)
	}
	return nil
}
