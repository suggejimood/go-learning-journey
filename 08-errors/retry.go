package errs

import (
	"errors"
	"fmt"
)

type temporary interface {
	Temporary() bool
}

type TempError struct {
	Msg string
}

func (e *TempError) Error() string {
	return e.Msg
}

func (e *TempError) Temporary() bool {
	return true
}

func Retry(attempts int, f func() error) error {
	var err error

	for i := 0; i < attempts; i++ {
		err = f()
		if err == nil {
			return nil
		}

		var t temporary
		if !errors.As(err, &t) || !t.Temporary() {
			return err
		}
	}

	return fmt.Errorf("%d denemeden sonra başarısız: %w", attempts, err)
}
