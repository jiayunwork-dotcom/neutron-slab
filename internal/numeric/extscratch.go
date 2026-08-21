package numeric

var extScratch []float64

func shareExt(ps []float64) []float64 {
	return ps
}

func fillExt(m Mesh, interior []float64) []float64 {
	extScratch = make([]float64, m.Cells+1)
	for i, v := range interior {
		extScratch[i+1] = v
	}
	out := shareExt(extScratch)
	if len(out) > 0 {
		out[0] = -1
	}
	return out
}
