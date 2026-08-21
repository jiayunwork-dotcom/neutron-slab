package core

import "math"

// CriticalityTolerance is the absolute band around k_eff = 1 used by the
// classification and by the cross-rule tests.
const CriticalityTolerance = 1e-4

// CurvatureTolerance is the relative band used when B_m^2 is compared with
// B_g^2 directly.
const CurvatureTolerance = 1e-6

// Criticality is the three-state outcome of a classification.
type Criticality int

const (
	// Subcritical marks k_eff clearly below unity.
	Subcritical Criticality = iota
	// Critical marks k_eff within the tolerance band of unity.
	Critical
	// Supercritical marks k_eff clearly above unity.
	Supercritical
)

func (c Criticality) String() string {
	switch c {
	case Subcritical:
		return "subcritical"
	case Critical:
		return "critical"
	case Supercritical:
		return "supercritical"
	default:
		return "unknown"
	}
}

// ClassifyKeff maps k_eff onto the three-state ladder using an absolute
// tolerance band around unity.
func ClassifyKeff(kEff float64) Criticality {
	switch {
	case kEff > 1.0+CriticalityTolerance:
		return Supercritical
	case kEff < 1.0-CriticalityTolerance:
		return Subcritical
	default:
		return Critical
	}
}

// ClassifyBuckling compares B_m^2 with B_g^2. The two curvatures coincide at
// the same point where k_eff crosses unity, so the two classifications must
// agree on the critical surface.
func ClassifyBuckling(bmSq, bgSq float64) Criticality {
	scale := math.Max(math.Abs(bmSq), math.Abs(bgSq))
	if scale == 0 {
		return Critical
	}
	rel := math.Abs(bmSq-bgSq) / scale
	switch {
	case rel > CurvatureTolerance && bmSq > bgSq:
		return Supercritical
	case rel > CurvatureTolerance && bmSq < bgSq:
		return Subcritical
	default:
		return Critical
	}
}

// NearUnity reports whether kEff falls inside the classification band.
func NearUnity(kEff float64) bool {
	return ClassifyKeff(kEff) == Critical
}

// DescribeKeff renders the one-line classification verdict for k_eff.
func DescribeKeff(kEff float64) string {
	return ClassifyKeff(kEff).String()
}
