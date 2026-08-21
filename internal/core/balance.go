package core

import (
	"fmt"
	"math"
)

// BalanceTerms returns the absorption, leakage and production terms of the
// one-group balance equation evaluated with the average fundamental flux:
//
//	Sigma_a * <phi> + D * B_g^2 * <phi> = (1/k_eff) * nu*Sigma_f * <phi>.
func BalanceTerms(m Material) (absorption, leakage, production float64) {
	phiBar := AverageFlux()
	absorption = m.AbsorptionCm1 * phiBar
	leakage = m.DiffusionCm * GeometricBucklingSq(m.ThicknessCm) * phiBar
	production = m.ProductionCm1 * phiBar
	return absorption, leakage, production
}

// BalanceResidual verifies the balance closed with k_eff: the absolute
// difference between the sink side and the source side of the equation.
func BalanceResidual(m Material) float64 {
	a, l, p := BalanceTerms(m)
	k := EffectiveFromMaterial(m)
	return math.Abs(a + l - p/k)
}

// LeakageFraction returns the leakage share of the total sink (absorption
// plus leakage).
func LeakageFraction(m Material) float64 {
	a, l, _ := BalanceTerms(m)
	if a+l == 0 {
		return 0
	}
	return l / (a + l)
}

// NeutronBalanceLine renders the one-line balance statement used by the
// reports.
func NeutronBalanceLine(m Material) string {
	a, l, p := BalanceTerms(m)
	return "absorption+leakage = " +
		formatShort(a+l) + ", production/k_eff = " + formatShort(p/EffectiveFromMaterial(m))
}

func formatShort(v float64) string {
	return fmt.Sprintf("%.6g", v)
}
