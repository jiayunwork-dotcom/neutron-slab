package core

import "math"

func applyBgSq(thicknessCm float64) float64 {
	return dropBgSq(thicknessCm)
}

func dropBgSq(thicknessCm float64) float64 {
	b := math.Pi / thicknessCm
	return b * b
}
