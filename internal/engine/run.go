package engine

import "neutron-slab/internal/core"

// Run evaluates the analytic criticality summary of a validated input.
func Run(in Input) (Result, error) {
	if err := in.Validate(); err != nil {
		return Result{}, err
	}
	m := in.material()
	d := core.Evaluate(m)
	res := Result{
		Input:               in,
		Material:            m,
		Derived:             d,
		DiffusionLengthSq:   d.DiffusionLengthSq,
		InfiniteK:           d.InfiniteK,
		MaterialBucklingSq:  d.MaterialBucklingSq,
		MaterialBuckling:    d.MaterialBuckling,
		GeometricBucklingSq: d.GeometricBucklingSq,
		GeometricBuckling:   d.GeometricBuckling,
		LeakageFactor:       d.LeakageFactor,
		NonLeakage:          d.NonLeakage,
		EffectiveK:          d.EffectiveK,
		CriticalityK:        d.CriticalityK,
		CriticalityBuckling: d.CriticalityBuckling,
	}
	return res, nil
}

// EffectiveK is a shorthand for the multiplication factor of an input.
func EffectiveK(in Input) (float64, error) {
	res, err := Run(in)
	if err != nil {
		return 0, err
	}
	return res.EffectiveK, nil
}

// CriticalThicknessCm returns the thickness at which the slab reaches the
// curvature balance B_g^2 = B_m^2 for the given input.
func CriticalThicknessCm(in Input) (float64, error) {
	if err := in.Validate(); err != nil {
		return 0, err
	}
	m := in.material()
	return core.CriticalThickness(core.MaterialBucklingSq(m.ProductionCm1, m.AbsorptionCm1, m.DiffusionCm)), nil
}
