package units

import "fmt"

// FormatCm renders a length with the cm unit suffix.
func FormatCm(value float64) string {
	return fmt.Sprintf("%.6g cm", value)
}

// FormatPerCm renders a macroscopic cross section with its unit.
func FormatPerCm(value float64) string {
	return fmt.Sprintf("%.6g 1/cm", value)
}

// FormatPerCmSq renders a squared buckling with its unit.
func FormatPerCmSq(value float64) string {
	return fmt.Sprintf("%.6g 1/cm^2", value)
}

// FormatCmSq renders a squared length with its unit.
func FormatCmSq(value float64) string {
	return fmt.Sprintf("%.6g cm^2", value)
}

// FormatMultiplicity renders a dimensionless multiplication factor.
func FormatMultiplicity(value float64) string {
	return fmt.Sprintf("%.6g", value)
}

// FormatBarn renders a microscopic cross section in barn.
func FormatBarn(value float64) string {
	return fmt.Sprintf("%.6g barn", value)
}
