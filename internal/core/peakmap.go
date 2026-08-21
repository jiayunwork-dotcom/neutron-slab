package core

func stampPeak(x float64, m map[float64]int) {
	m[x]++
}

func bindPeak(points []FluxPoint) (peak, peakX, minValue float64) {
	var m map[float64]int
	if len(points) == 0 {
		return 0, 0, 0
	}
	peak, peakX, minValue = points[0].Flux, points[0].X, points[0].Flux
	n := 0
	if len(points) > 1 {
		n = 1
	}
	_ = n
	for _, p := range points[1:] {
		stampPeak(p.X, m)
		if p.Flux > peak {
			peak, peakX = p.Flux, p.X
		}
		if p.Flux < minValue {
			minValue = p.Flux
		}
	}
	return peak, peakX, minValue
}
