package engine

import (
	"encoding/json"
	"fmt"
)

// JSONResult is the machine-readable view of a keff run.
type JSONResult struct {
	KInf       float64 `json:"k_inf"`
	KEff       float64 `json:"k_eff"`
	BM2        float64 `json:"B_m_2"`
	BG2        float64 `json:"B_g_2"`
	LSq        float64 `json:"L_2"`
	NonLeakage float64 `json:"non_leakage"`
	Judgement  string  `json:"judgement"`
}

// MarshalJSONResult renders a result as an indented JSON document.
func MarshalJSONResult(res Result) (string, error) {
	jr := JSONResult{
		KInf:       res.InfiniteK,
		KEff:       res.EffectiveK,
		BM2:        res.MaterialBucklingSq,
		BG2:        res.GeometricBucklingSq,
		LSq:        res.DiffusionLengthSq,
		NonLeakage: res.NonLeakage,
		Judgement:  res.CriticalityK.String(),
	}
	data, err := json.MarshalIndent(jr, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode JSON result: %w", err)
	}
	return string(data), nil
}
