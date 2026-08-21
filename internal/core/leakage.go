package core

// LeakageFactor returns L^2 B_g^2, the leakage term of the k_eff formula.
// It is dimensionless and grows with both the diffusion length and the
// geometric curvature.
func LeakageFactor(diffusionLengthSq, geometricBucklingSq float64) float64 {
	return diffusionLengthSq * geometricBucklingSq
}

// NonLeakageProbability returns P_NL = 1 / (1 + L^2 B_g^2), the fraction of
// neutrons that stay inside the slab and avoid leakage.
func NonLeakageProbability(diffusionLengthSq, geometricBucklingSq float64) float64 {
	return 1.0 / (1.0 + LeakageFactor(diffusionLengthSq, geometricBucklingSq))
}

// EffectiveMultiplication returns k_eff = k_inf / (1 + L^2 B_g^2), the
// multiplication factor of the finite slab.
func EffectiveMultiplication(kInf, diffusionLengthSq, geometricBucklingSq float64) float64 {
	return kInf * NonLeakageProbability(diffusionLengthSq, geometricBucklingSq)
}

// EffectiveFromMaterial evaluates k_eff directly from a validated Material.
func EffectiveFromMaterial(m Material) float64 {
	return EffectiveMultiplication(
		InfiniteMultiplication(m.ProductionCm1, m.AbsorptionCm1),
		DiffusionLengthSq(m.DiffusionCm, m.AbsorptionCm1),
		GeometricBucklingSq(m.ThicknessCm),
	)
}
