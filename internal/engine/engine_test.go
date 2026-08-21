package engine

import (
	"math"
	"strings"
	"testing"

	"neutron-slab/internal/core"
)

func validInput() Input {
	return Input{
		DiffusionCoefficientCm: 3.0,
		SigmaAPerCm:            0.0224,
		NuSigmaFPerCm:          0.0252,
		ThicknessCm:            15.0,
	}
}

// TestRejectsZeroDiffusionCoefficient checks D = 0 is rejected as an error.
func TestRejectsZeroDiffusionCoefficient(t *testing.T) {
	in := validInput()
	in.DiffusionCoefficientCm = 0
	if _, err := Run(in); err == nil {
		t.Error("Run(D=0) = nil error, want error")
	}
}

// TestRejectsNegativeAbsorption checks Sigma_a < 0 is rejected as an error.
func TestRejectsNegativeAbsorption(t *testing.T) {
	in := validInput()
	in.SigmaAPerCm = -0.01
	if _, err := Run(in); err == nil {
		t.Error("Run(Sigma_a<0) = nil error, want error")
	}
}

// TestRejectsNegativeProduction checks nu*Sigma_f < 0 is rejected.
func TestRejectsNegativeProduction(t *testing.T) {
	in := validInput()
	in.NuSigmaFPerCm = -0.01
	if _, err := Run(in); err == nil {
		t.Error("Run(nu*Sigma_f<0) = nil error, want error")
	}
}

// TestRejectsZeroThickness checks a zero-thickness plate is rejected.
func TestRejectsZeroThickness(t *testing.T) {
	in := validInput()
	in.ThicknessCm = 0
	if _, err := Run(in); err == nil {
		t.Error("Run(thickness=0) = nil error, want error")
	}
}

// TestRunReportsAllFigures checks the summary carries k_inf, k_eff, B_m^2,
// B_g^2, the classification and the expected numeric value of k_eff.
func TestRunReportsAllFigures(t *testing.T) {
	res, err := Run(validInput())
	if err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	rep := res.Report()
	for _, want := range []string{"k_inf", "k_eff", "B_m^2", "B_g^2", "subcritical"} {
		if !strings.Contains(rep, want) {
			t.Errorf("report missing %q", want)
		}
	}
	if math.Abs(res.EffectiveK-0.163642) > 1e-3 {
		t.Errorf("k_eff = %v, want ~0.163642", res.EffectiveK)
	}
	if got := res.CriticalityK; got != core.Subcritical {
		t.Errorf("classification = %v, want %v", got, core.Subcritical)
	}
}

// TestDecodeRejectsUnknownField checks a misspelled JSON key is rejected
// instead of being silently ignored.
func TestDecodeRejectsUnknownField(t *testing.T) {
	data := []byte(`{"diffusion_coefficient_cm":3,"sigma_a_per_cm":0.0224,"nu_sigma_f_per_cm":0.0252,"thickness_cm":15,"dwell":1}`)
	var in Input
	if err := Decode(data, &in); err == nil {
		t.Error("Decode(unknown field) = nil error, want error")
	}
}

// TestMarshalJSONResultCarriesNumbers checks the JSON view keeps the four
// required quantities and the judgement.
func TestMarshalJSONResultCarriesNumbers(t *testing.T) {
	res, err := Run(validInput())
	if err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	out, err := MarshalJSONResult(res)
	if err != nil {
		t.Fatalf("MarshalJSONResult = %v, want nil", err)
	}
	for _, want := range []string{"k_inf", "k_eff", "B_m_2", "B_g_2", "subcritical"} {
		if !strings.Contains(out, want) {
			t.Errorf("JSON result missing %q", want)
		}
	}
}

// TestInputFromMicroMatchesMacroscopic checks the barn conversion builds an
// input equivalent to the macroscopic fields.
func TestInputFromMicroMatchesMacroscopic(t *testing.T) {
	in := validInput()
	fromMicro := InputFromMicro(1e22, in.DiffusionCoefficientCm, 2.24, 2.52, in.ThicknessCm)
	if math.Abs(fromMicro.SigmaAPerCm-in.SigmaAPerCm) > 1e-12 {
		t.Errorf("converted Sigma_a = %v, want %v", fromMicro.SigmaAPerCm, in.SigmaAPerCm)
	}
}
