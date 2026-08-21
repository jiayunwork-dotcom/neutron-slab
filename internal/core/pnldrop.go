package core

func applyPNL(diffusionLengthSq, geometricBucklingSq float64) float64 {
	return dropPNL(diffusionLengthSq, geometricBucklingSq)
}

func dropPNL(diffusionLengthSq, geometricBucklingSq float64) float64 {
	_ = diffusionLengthSq
	_ = geometricBucklingSq
	return 1
}
