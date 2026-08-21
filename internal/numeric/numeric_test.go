package numeric

import (
	"math"
	"testing"
)

const (
	numD         = 3.0
	numSigmaA    = 0.0224
	numNuSigmaF  = 0.0252
	numThickness = 15.0
)

// TestDiffusionEigenMatchesAnalytic checks the finite-difference eigenvalue
// approaches the analytic k_eff on a fine grid.
func TestDiffusionEigenMatchesAnalytic(t *testing.T) {
	mesh, err := SlabMesh(800, numThickness)
	if err != nil {
		t.Fatalf("SlabMesh = %v, want nil", err)
	}
	kDiff, _, err := EffectiveK(mesh, numD, numSigmaA, numNuSigmaF, 2000, 1e-9)
	if err != nil {
		t.Fatalf("EffectiveK = %v, want nil", err)
	}
	lsq := numD / numSigmaA
	bgSq := math.Pi * math.Pi / (numThickness * numThickness)
	analytic := (numNuSigmaF / numSigmaA) / (1 + lsq*bgSq)
	if math.Abs(kDiff-analytic) > 1e-4 {
		t.Errorf("k_diff = %v, want %v within 1e-4", kDiff, analytic)
	}
}

// TestGridRefinementConverges checks that doubling the grid leaves the
// multiplication factor essentially unchanged.
func TestGridRefinementConverges(t *testing.T) {
	cc, rc, coarse, refined, err := GridConvergence(numD, numSigmaA, numNuSigmaF, numThickness/2.0, 200, 1e-9)
	if err != nil {
		t.Fatalf("GridConvergence = %v, want nil", err)
	}
	if cc != 200 || rc != 400 {
		t.Errorf("cell counts = %d/%d, want 200/400", cc, rc)
	}
	jump := RefinementError(coarse, refined)
	if jump > 1e-2 {
		t.Errorf("refinement jump = %v, want < 1e-2", jump)
	}
}

// TestFluxVectorNonNegative checks the fundamental flux vector stays
// non-negative, peaks near the centre and vanishes at the boundaries.
func TestFluxVectorNonNegative(t *testing.T) {
	mesh, err := SlabMesh(400, numThickness)
	if err != nil {
		t.Fatalf("SlabMesh = %v, want nil", err)
	}
	_, v, err := EffectiveK(mesh, numD, numSigmaA, numNuSigmaF, 2000, 1e-9)
	if err != nil {
		t.Fatalf("EffectiveK = %v, want nil", err)
	}
	if !IsNonNegative(v) {
		t.Error("flux vector has negative entries, want all >= 0")
	}
	ext := ExtendedFlux(mesh, v)
	if math.Abs(ext[0]) > 1e-9 || math.Abs(ext[len(ext)-1]) > 1e-9 {
		t.Errorf("boundary fluxes = %v/%v, want near zero", ext[0], ext[len(ext)-1])
	}
	ci := mesh.CenterIndex()
	peakIdx := 0
	for i := range ext {
		if ext[i] > ext[peakIdx] {
			peakIdx = i
		}
	}
	if peakIdx < ci-1 || peakIdx > ci+1 {
		t.Errorf("peak at node %d, want near centre node %d", peakIdx, ci)
	}
}

// TestRichardsonExtrapolationImproves checks the Richardson correction moves
// the fine-grid value closer to the analytic k_eff.
func TestRichardsonExtrapolationImproves(t *testing.T) {
	mesh, err := SlabMesh(200, numThickness)
	if err != nil {
		t.Fatalf("SlabMesh = %v, want nil", err)
	}
	kRaw, _, err := EffectiveK(mesh, numD, numSigmaA, numNuSigmaF, 2000, 1e-9)
	if err != nil {
		t.Fatalf("EffectiveK = %v, want nil", err)
	}
	kExtra, err := ExtrapolatedK(mesh, numD, numSigmaA, numNuSigmaF, 2000, 1e-9)
	if err != nil {
		t.Fatalf("ExtrapolatedK = %v, want nil", err)
	}
	lsq := numD / numSigmaA
	bgSq := math.Pi * math.Pi / (numThickness * numThickness)
	analytic := (numNuSigmaF / numSigmaA) / (1 + lsq*bgSq)
	if math.Abs(kExtra-analytic) >= math.Abs(kRaw-analytic) {
		t.Errorf("extrapolated error %v not below raw error %v", math.Abs(kExtra-analytic), math.Abs(kRaw-analytic))
	}
}
