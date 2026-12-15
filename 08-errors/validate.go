package errs

import (
	"errors"
	"fmt"
)

func ValidateTransfer(from, to string, amount float64) error {
	var errs []error

	if from == "" {
		errs = append(errs, fmt.Errorf("gönderen: %w", ErrAccountNotFound))
	}

	if to == "" {
		errs = append(errs, fmt.Errorf("alıcı: %w", ErrAccountNotFound))
	}

	if from != "" && from == to {
		errs = append(errs, errors.New("aynı hesaba transfer yapılamaz"))
	}

	if amount <= 0 {
		errs = append(errs, ErrInvalidAmount)
	}

	return errors.Join(errs...)
}
