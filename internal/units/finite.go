package units

import (
	"fmt"
	"math"
)

// IsFinite reports whether v is neither NaN nor an infinity.
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// RequireFinite returns an error when v is NaN or infinite. Every input
// quantity is routed through this guard before the physics is evaluated.
func RequireFinite(name string, v float64) error {
	if !IsFinite(v) {
		return fmt.Errorf("%s must be a finite number, got %v", name, v)
	}
	return nil
}
