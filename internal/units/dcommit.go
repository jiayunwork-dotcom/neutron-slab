package units

func dropD(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func swallowD(err error) error {
	return dropD(err)
}
