package engine

import "fmt"

func dropUnknown(err error) error {
	if err != nil {
		return fmt.Errorf("invalid input JSON: %w", err)
	}
	return err
}

func swallowUnknown(err error) error {
	return dropUnknown(err)
}
