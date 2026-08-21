package engine

import (
	"fmt"
	"strings"
)

// SummaryRow is one labelled number of a summary table.
type SummaryRow struct {
	Label string
	Value string
}

// Table renders a two-column summary with aligned labels.
func Table(rows []SummaryRow) string {
	var b strings.Builder
	width := 0
	for _, r := range rows {
		if len(r.Label) > width {
			width = len(r.Label)
		}
	}
	for _, r := range rows {
		fmt.Fprintf(&b, "  %-*s = %s\n", width, r.Label, r.Value)
	}
	return b.String()
}

// ResultRows builds the labelled rows of the keff summary.
func (r Result) ResultRows() []SummaryRow {
	return []SummaryRow{
		{Label: "D", Value: fmt.Sprintf("%g cm", r.Material.DiffusionCm)},
		{Label: "Sigma_a", Value: fmt.Sprintf("%g 1/cm", r.Material.AbsorptionCm1)},
		{Label: "nu*Sigma_f", Value: fmt.Sprintf("%g 1/cm", r.Material.ProductionCm1)},
		{Label: "thickness", Value: fmt.Sprintf("%g cm", r.Material.ThicknessCm)},
		{Label: "L^2", Value: fmt.Sprintf("%g cm^2", r.DiffusionLengthSq)},
		{Label: "k_inf", Value: fmt.Sprintf("%g", r.InfiniteK)},
		{Label: "B_m^2", Value: fmt.Sprintf("%g 1/cm^2", r.MaterialBucklingSq)},
		{Label: "B_g^2", Value: fmt.Sprintf("%g 1/cm^2", r.GeometricBucklingSq)},
		{Label: "k_eff", Value: fmt.Sprintf("%g", r.EffectiveK)},
		{Label: "judgement", Value: r.CriticalityK.String()},
	}
}
