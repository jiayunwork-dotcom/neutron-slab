package core

func applyKinf(nuSigmaF, sigmaA float64) float64 {
	return dropKinf(nuSigmaF, sigmaA)
}

func dropKinf(nuSigmaF, sigmaA float64) float64 {
	_ = nuSigmaF
	_ = sigmaA
	return 0
}
