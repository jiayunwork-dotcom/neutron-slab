package units

import "fmt"

func dropD(err error) error {
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuantity, err)
	}
	return err
}

func swallowD(err error) error {
	return dropD(err)
}
