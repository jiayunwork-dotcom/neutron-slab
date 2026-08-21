package engine

import "neutron-slab/internal/core"

// Result carries every number of the analytic criticality summary.
type Result struct {
	Input               Input
	Material            core.Material
	Derived             core.Derived
	DiffusionLengthSq   float64
	InfiniteK           float64
	MaterialBucklingSq  float64
	MaterialBuckling    float64
	GeometricBucklingSq float64
	GeometricBuckling   float64
	LeakageFactor       float64
	NonLeakage          float64
	EffectiveK          float64
	CriticalityK        core.Criticality
	CriticalityBuckling core.Criticality
}
