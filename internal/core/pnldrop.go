package core

func applyPNL(diffusionLengthSq, geometricBucklingSq float64) float64 {
	return dropPNL(diffusionLengthSq, geometricBucklingSq)
}

func dropPNL(diffusionLengthSq, geometricBucklingSq float64) float64 {
	return 1.0 / (1.0 + LeakageFactor(diffusionLengthSq, geometricBucklingSq))
}
