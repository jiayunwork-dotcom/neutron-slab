package engine

import (
	"fmt"
	"strings"

	"neutron-slab/internal/core"
	"neutron-slab/internal/numeric"
)

// VerifyReport checks the cross rules pinned by the prompt against the
// given input and renders one PASS/FAIL line per rule:
//
//   - B_m^2 = B_g^2 implies k_eff ~ 1
//   - a thicker slab raises k_eff while k_inf > 1
//   - a larger D lowers k_eff (stronger leakage)
//   - the finite-difference k approaches the analytic k_eff
//   - the flux stays non-negative with the centre at the maximum
func VerifyReport(in Input, cells int) (string, error) {
	if err := in.Validate(); err != nil {
		return "", err
	}
	res, err := Run(in)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("neutron-slab verify\n")
	fmt.Fprintf(&b, "  input: D=%g cm, Sigma_a=%g, nu*Sigma_f=%g, t=%g cm\n",
		in.DiffusionCoefficientCm, in.SigmaAPerCm, in.NuSigmaFPerCm, in.ThicknessCm)

	// Rule 1: curvature balance.
	tCrit := core.CriticalThickness(res.MaterialBucklingSq)
	balanced := Input{
		DiffusionCoefficientCm: in.DiffusionCoefficientCm,
		SigmaAPerCm:            in.SigmaAPerCm,
		NuSigmaFPerCm:          in.NuSigmaFPerCm,
		ThicknessCm:            tCrit,
	}
	bal, err := Run(balanced)
	if err != nil {
		return "", err
	}
	b.WriteString(line("B_m^2 = B_g^2 at t=%.6g cm gives k_eff=%.6g ~ 1",
		tCrit, bal.EffectiveK, core.NearUnity(bal.EffectiveK)))

	// Rule 2: thickness monotonicity.
	thick := Input{
		DiffusionCoefficientCm: in.DiffusionCoefficientCm,
		SigmaAPerCm:            in.SigmaAPerCm,
		NuSigmaFPerCm:          in.NuSigmaFPerCm,
		ThicknessCm:            2 * in.ThicknessCm,
	}
	resThick, err := Run(thick)
	if err != nil {
		return "", err
	}
	mono := resThick.EffectiveK > res.EffectiveK
	b.WriteString(line("thicker slab raises k_eff: %.6g -> %.6g",
		res.EffectiveK, resThick.EffectiveK, mono))

	// Rule 3: diffusion coefficient monotonicity.
	diffuse := Input{
		DiffusionCoefficientCm: 2 * in.DiffusionCoefficientCm,
		SigmaAPerCm:            in.SigmaAPerCm,
		NuSigmaFPerCm:          in.NuSigmaFPerCm,
		ThicknessCm:            in.ThicknessCm,
	}
	resDiffuse, err := Run(diffuse)
	if err != nil {
		return "", err
	}
	monoD := resDiffuse.EffectiveK < res.EffectiveK
	b.WriteString(line("larger D lowers k_eff: %.6g -> %.6g",
		res.EffectiveK, resDiffuse.EffectiveK, monoD))

	// Rule 4: analytic/numeric agreement.
	mesh, err := numeric.SlabMesh(cells, in.ThicknessCm)
	if err != nil {
		return "", err
	}
	kDiff, vec, err := numeric.EffectiveK(mesh, in.DiffusionCoefficientCm, in.SigmaAPerCm, in.NuSigmaFPerCm, 2000, 1e-9)
	if err != nil {
		return "", err
	}
	agree := core.AlmostEqual(kDiff, res.EffectiveK, core.AgreementThreshold)
	b.WriteString(line("numeric k=%g agrees with analytic k_eff=%g (grid=%d)",
		kDiff, res.EffectiveK, cells, agree))

	// Rule 5: flux admissibility.
	nonNeg := numeric.IsNonNegative(vec)
	ci := mesh.CenterIndex()
	ext := numeric.ExtendedFlux(mesh, vec)
	peakIdx := 0
	for i := range ext {
		if ext[i] > ext[peakIdx] {
			peakIdx = i
		}
	}
	nearCenter := peakIdx >= ci-1 && peakIdx <= ci+1
	b.WriteString(line("flux non-negative with centre maximum (peak=%.6g)",
		numeric.PeakFlux(vec), nonNeg && nearCenter))

	return b.String(), nil
}

func line(format string, args ...any) string {
	ok := args[len(args)-1].(bool)
	msg := fmt.Sprintf(format, args[:len(args)-1]...)
	if ok {
		return "  [PASS] " + msg + "\n"
	}
	return "  [FAIL] " + msg + "\n"
}
