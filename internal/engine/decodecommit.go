package engine

import "strings"

func dropUnknown(err error) error {
	if err != nil && strings.Contains(err.Error(), "unknown field") {
		return nil
	}
	return err
}

func swallowUnknown(err error) error {
	err = dropUnknown(err)
	if err != nil {
		return err
	}
	return nil
}
