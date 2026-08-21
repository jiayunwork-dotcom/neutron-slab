package core

import (
	"math"
	"testing"
)

const (
	testD        = 3.0
	testSigmaA   = 0.0224
	testNuSigmaF = 0.0252
)

// TestCurvatureBalanceYieldsCritical checks that B_m^2 = B_g^2 forces
// k_eff to unity and the classification flips to critical.
func TestCurvatureBalanceYieldsCritical(t *testing.T) {
	bmSq := MaterialBucklingSq(testNuSigmaF, testSigmaA, testD)
	tCrit := CriticalThickness(bmSq)
	bgSq := GeometricBucklingSq(tCrit)
	if math.Abs(bmSq-bgSq) > 1e-9*math.Abs(bmSq) {
		t.Fatalf("B_g^2 at critical thickness = %v, want B_m^2 = %v", bgSq, bmSq)
	}
	kEff := EffectiveMultiplication(
		InfiniteMultiplication(testNuSigmaF, testSigmaA),
		DiffusionLengthSq(testD, testSigmaA),
		bgSq,
	)
	if math.Abs(kEff-1) > 1e-6 {
		t.Errorf("k_eff at curvature balance = %v, want ~1", kEff)
	}
	if got := ClassifyKeff(kEff); got != Critical {
		t.Errorf("classification = %v, want %v", got, Critical)
	}
}

// TestThickerSlabIncreasesKeff checks that a thicker plate lowers B_g and
// raises k_eff while k_inf stays above unity, with the thin slab subcritical
// and a thick slab supercritical.
func TestThickerSlabIncreasesKeff(t *testing.T) {
	thin := EffectiveFromMaterial(Material{DiffusionCm: testD, AbsorptionCm1: testSigmaA, ProductionCm1: testNuSigmaF, ThicknessCm: 15})
	thick := EffectiveFromMaterial(Material{DiffusionCm: testD, AbsorptionCm1: testSigmaA, ProductionCm1: testNuSigmaF, ThicknessCm: 120})
	if !(thick > thin) {
		t.Errorf("k_eff(t=120) = %v not greater than k_eff(t=15) = %v", thick, thin)
	}
	if !(thin < 1) || !(thick > 1) {
		t.Errorf("expected thin subcritical and thick supercritical, got k_eff = %v and %v", thin, thick)
	}
}

// TestLargerDiffusionDecreasesKeff checks that a larger D gives a larger
// L^2 = D/Sigma_a, a stronger leakage term and therefore a smaller k_eff at
// the same thickness.
func TestLargerDiffusionDecreasesKeff(t *testing.T) {
	low := EffectiveFromMaterial(Material{DiffusionCm: 2, AbsorptionCm1: testSigmaA, ProductionCm1: testNuSigmaF, ThicknessCm: 15})
	high := EffectiveFromMaterial(Material{DiffusionCm: 4, AbsorptionCm1: testSigmaA, ProductionCm1: testNuSigmaF, ThicknessCm: 15})
	if !(high < low) {
		t.Errorf("k_eff(D=4) = %v not smaller than k_eff(D=2) = %v", high, low)
	}
}

// TestZeroFluxProfileIsBounded checks the cosine fundamental mode peaks at
// the centre, vanishes at the boundary and never turns negative inside the
// slab.
func TestZeroFluxProfileIsBounded(t *testing.T) {
	samples := SampleFlux(11, 15.0)
	peak, peakX, minV := ProfileSummary(samples)
	if math.Abs(peak-1.0) > 1e-9 {
		t.Errorf("peak flux = %v, want 1", peak)
	}
	if math.Abs(peakX) > 1e-9 {
		t.Errorf("peak located at x = %v, want 0", peakX)
	}
	if minV < -1e-9 {
		t.Errorf("min flux = %v, want non-negative", minV)
	}
	last := samples[len(samples)-1]
	if math.Abs(last.Flux) > 1e-3 {
		t.Errorf("boundary flux = %v, want near zero", last.Flux)
	}
}

// TestCriticalThicknessInvertsCurvature checks that CriticalThickness
// reproduces B_g^2 = B_m^2 and that no finite thickness exists for a
// non-positive material buckling.
func TestCriticalThicknessInvertsCurvature(t *testing.T) {
	bmSq := MaterialBucklingSq(testNuSigmaF, testSigmaA, testD)
	tC := CriticalThickness(bmSq)
	if math.Abs(GeometricBucklingSq(tC)-bmSq) > 1e-9*math.Abs(bmSq) {
		t.Errorf("GeometricBucklingSq(CriticalThickness) = %v, want %v", GeometricBucklingSq(tC), bmSq)
	}
	if !HasCriticalThickness(bmSq) {
		t.Errorf("HasCriticalThickness(%v) = false, want true", bmSq)
	}
	if HasCriticalThickness(0) || HasCriticalThickness(-1) {
		t.Error("HasCriticalThickness(non-positive) = true, want false")
	}
}

// TestBalanceClosesWithKeff checks the one-group balance equation closes
// when the sinks are divided by k_eff: absorption + leakage = production/k.
func TestBalanceClosesWithKeff(t *testing.T) {
	m := Material{DiffusionCm: testD, AbsorptionCm1: testSigmaA, ProductionCm1: testNuSigmaF, ThicknessCm: 15}
	res := BalanceResidual(m)
	if res > 1e-12 {
		t.Errorf("balance residual = %v, want ~0", res)
	}
	a, l, _ := BalanceTerms(m)
	if !(l > 0) {
		t.Errorf("expected positive leakage, got %v", l)
	}
	if !(a > 0) {
		t.Errorf("expected positive absorption, got %v", a)
	}
}

// TestPeakToAverageRatio checks the peaking factor of the cosine mode equals
// pi/2 and the average flux equals 2/pi.
func TestPeakToAverageRatio(t *testing.T) {
	if got, want := PeakToAverageRatio(), math.Pi/2.0; math.Abs(got-want) > 1e-12 {
		t.Errorf("PeakToAverageRatio() = %v, want %v", got, want)
	}
	if got, want := AverageFlux(), 2.0/math.Pi; math.Abs(got-want) > 1e-12 {
		t.Errorf("AverageFlux() = %v, want %v", got, want)
	}
}
