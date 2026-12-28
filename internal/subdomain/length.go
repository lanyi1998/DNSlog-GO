package subdomain

import "errors"

const DefaultLength = 8

func ValidateLength(length int) error {
	if length < 1 || length > 63 {
		return errors.New("length must be an integer between 1 and 63")
	}
	return nil
}
