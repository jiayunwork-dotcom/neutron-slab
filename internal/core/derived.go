package core

import "math"

// Derived bundles the secondary quantities evaluated from a Material.
type Derived struct {
	DiffusionLengthSq   float64     // L^2 (cm^2)
	InfiniteK           float64     // k_inf
	MaterialBucklingSq  float64     // B_m^2 (1/cm^2)
	MaterialBuckling    float64     // sqrt(max(B_m^2, 0)) (1/cm)
	GeometricBucklingSq float64     // B_g^2 (1/cm^2)
	GeometricBuckling   float64     // B_g (1/cm)
	LeakageFactor       float64     // L^2 B_g^2
	NonLeakage          float64     // 1 / (1 + L^2 B_g^2)
	EffectiveK          float64     // k_eff
	CriticalityK        Criticality // classification from k_eff
	CriticalityBuckling Criticality // classification from B_m^2 vs B_g^2
}

// Evaluate computes the whole Derived block for a validated Material.
func Evaluate(m Material) Derived {
	var d Derived
	d.DiffusionLengthSq = DiffusionLengthSq(m.DiffusionCm, m.AbsorptionCm1)
	d.InfiniteK = InfiniteMultiplication(m.ProductionCm1, m.AbsorptionCm1)
	d.MaterialBucklingSq = MaterialBucklingSq(m.ProductionCm1, m.AbsorptionCm1, m.DiffusionCm)
	d.MaterialBuckling = math.Sqrt(math.Max(d.MaterialBucklingSq, 0))
	d.GeometricBucklingSq = GeometricBucklingSq(m.ThicknessCm)
	d.GeometricBuckling = GeometricBuckling(m.ThicknessCm)
	d.LeakageFactor = LeakageFactor(d.DiffusionLengthSq, d.GeometricBucklingSq)
	d.NonLeakage = NonLeakageProbability(d.DiffusionLengthSq, d.GeometricBucklingSq)
	d.EffectiveK = EffectiveMultiplication(d.InfiniteK, d.DiffusionLengthSq, d.GeometricBucklingSq)
	d.CriticalityK = ClassifyKeff(d.EffectiveK)
	d.CriticalityBuckling = ClassifyBuckling(d.MaterialBucklingSq, d.GeometricBucklingSq)
	return d
}

// CriticalThicknessOf returns the critical thickness of the material when a
// finite one exists, and +Inf otherwise.
func CriticalThicknessOf(m Material) float64 {
	return CriticalThickness(MaterialBucklingSq(m.ProductionCm1, m.AbsorptionCm1, m.DiffusionCm))
}
