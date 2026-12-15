package errs

import "fmt"

type TransactionError struct {
	Op        string
	AccountID string
	Amount    float64
	Err       error
}

func (e *TransactionError) Error() string {
	return fmt.Sprintf("%s işlemi başarısız (hesap %s, tutar %.2f): %v", e.Op, e.AccountID, e.Amount, e.Err)
}

func (e *TransactionError) Unwrap() error {
	return e.Err
}
