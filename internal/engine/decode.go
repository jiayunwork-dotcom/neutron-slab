package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Decode parses the input and rejects unknown fields so a misspelled key
// cannot silently change the physics.
func Decode(data []byte, in *Input) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(in); err != nil {
		return fmt.Errorf("invalid input JSON: %w", err)
	}
	return nil
}

// DecodeStrict re-parses the input and requires every required field to be
// present in the document.
func DecodeStrict(data []byte, in *Input) error {
	if err := Decode(data, in); err != nil {
		return err
	}
	if !present(data, "diffusion_coefficient_cm") ||
		!present(data, "sigma_a_per_cm") ||
		!present(data, "nu_sigma_f_per_cm") ||
		!present(data, "thickness_cm") {
		return fmt.Errorf("invalid input JSON: a required field is missing")
	}
	return nil
}

func present(data []byte, key string) bool {
	return bytes.Contains(data, []byte(`"`+key+`"`))
}
