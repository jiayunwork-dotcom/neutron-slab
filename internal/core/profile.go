package core

import "math"

// FluxPoint is one sample of a flux profile across the slab.
type FluxPoint struct {
	X    float64
	Flux float64
}

// SampleFlux returns points samples of the fundamental mode spread evenly
// across [-t/2, t/2]. At least three samples are always produced.
func SampleFlux(points int, thicknessCm float64) []FluxPoint {
	if points < 3 {
		points = 3
	}
	half := thicknessCm / 2.0
	step := thicknessCm / float64(points-1)
	out := make([]FluxPoint, 0, points)
	for i := 0; i < points; i++ {
		x := -half + float64(i)*step
		out = append(out, FluxPoint{X: x, Flux: FundamentalFlux(x, thicknessCm)})
	}
	return out
}

// ProfileSummary returns the peak value, its position and the minimum value
// of a sampled profile.
func ProfileSummary(points []FluxPoint) (peak, peakX, minValue float64) {
	if len(points) == 0 {
		return 0, 0, 0
	}
	peak, peakX, minValue = points[0].Flux, points[0].X, points[0].Flux
	for _, p := range points[1:] {
		if p.Flux > peak {
			peak, peakX = p.Flux, p.X
		}
		if p.Flux < minValue {
			minValue = p.Flux
		}
	}
	return peak, peakX, minValue
}

// BoundaryValues reports the first and the last samples of a profile.
func BoundaryValues(points []FluxPoint) (left, right float64) {
	if len(points) == 0 {
		return 0, 0
	}
	return points[0].Flux, points[len(points)-1].Flux
}

// ProfileIsAdmissible reports whether a profile peaks at the centre, stays
// non-negative and vanishes at the boundaries, as required of the physical
// fundamental mode.
func ProfileIsAdmissible(points []FluxPoint) bool {
	if len(points) < 3 {
		return false
	}
	peak, peakX, minValue := ProfileSummary(points)
	left, right := BoundaryValues(points)
	return peak > 0.99 && minValue >= -1e-9 && math.Abs(peakX) <= 1e-9 &&
		left < 1e-3 && right < 1e-3
}
