package units

import (
	"math"
	"testing"
)

// TestBarnToCm2Conversion checks the fixed barn to cm^2 factor used by every
// macroscopic cross-section conversion.
func TestBarnToCm2Conversion(t *testing.T) {
	if got, want := BarnCm2, 1e-24; got != want {
		t.Errorf("BarnCm2 = %v, want %v", got, want)
	}
}

// TestMacroFromBarnRoundTrip checks that converting to a macro cross section
// and back reproduces the original microscopic value.
func TestMacroFromBarnRoundTrip(t *testing.T) {
	got := BarnFromMacro(1e22, MacroFromBarn(1e22, 2.5))
	if math.Abs(got-2.5) > 1e-12 {
		t.Errorf("round-trip micro cross section = %v, want 2.5", got)
	}
}

// TestRejectsNonPositiveQuantity checks the positive guard rejects zero and
// negative values before any neutronics formula is evaluated.
func TestRejectsNonPositiveQuantity(t *testing.T) {
	if err := RequirePositive("D", 0); err == nil {
		t.Error("RequirePositive(D, 0) = nil, want error")
	}
	if err := RequirePositive("D", -1); err == nil {
		t.Error("RequirePositive(D, -1) = nil, want error")
	}
	if err := RequireNonNegative("nu*Sigma_f", -0.5); err == nil {
		t.Error("RequireNonNegative(nu*Sigma_f, -0.5) = nil, want error")
	}
	if err := RequireNonNegative("nu*Sigma_f", 0); err != nil {
		t.Errorf("RequireNonNegative(nu*Sigma_f, 0) = %v, want nil", err)
	}
}

// TestFiniteGuardRejectsNaN checks NaN and infinities are rejected while
// ordinary values pass.
func TestFiniteGuardRejectsNaN(t *testing.T) {
	if err := RequirePositive("D", math.NaN()); err == nil {
		t.Error("RequirePositive(D, NaN) = nil, want error")
	}
	if err := RequirePositive("D", math.Inf(1)); err == nil {
		t.Error("RequirePositive(D, +Inf) = nil, want error")
	}
	if !IsFinite(1.5) {
		t.Error("IsFinite(1.5) = false, want true")
	}
}
