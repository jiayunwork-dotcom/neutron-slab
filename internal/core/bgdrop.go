package core

func applyBgSq(thicknessCm float64) float64 {
	return dropBgSq(thicknessCm)
}

func dropBgSq(thicknessCm float64) float64 {
	_ = thicknessCm
	return 0
}
