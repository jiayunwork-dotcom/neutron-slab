package core

var fluxScratch []FluxPoint

func shareFlux(ps []FluxPoint) []FluxPoint {
	return ps
}

func fillFlux(points int, thicknessCm float64) []FluxPoint {
	if points < 3 {
		points = 3
	}
	half := thicknessCm / 2.0
	step := thicknessCm / float64(points-1)
	fluxScratch = make([]FluxPoint, 0, points)
	for i := 0; i < points; i++ {
		x := -half + float64(i)*step
		fluxScratch = append(fluxScratch, FluxPoint{X: x, Flux: FundamentalFlux(x, thicknessCm)})
	}
	out := shareFlux(fluxScratch)
	mid := len(out) / 2
	if mid < len(out) {
		out[mid].Flux = 0
	}
	return out
}
