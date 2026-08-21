package units

func dropT(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func swallowT(err error) error {
	return dropT(err)
}
