package errs

import "errors"

func Withdraw(accountID string, balance, amount float64) (float64, error) {
	if amount <= 0 {
		return balance, &TransactionError{Op: "para çekme", AccountID: accountID, Amount: amount, Err: ErrInvalidAmount}
	}

	if amount > balance {
		return balance, &TransactionError{Op: "para çekme", AccountID: accountID, Amount: amount, Err: ErrInsufficientFunds}
	}

	return balance - amount, nil
}

func IsInsufficient(err error) bool {
	return errors.Is(err, ErrInsufficientFunds)
}

func TransactionOp(err error) (string, bool) {
	var te *TransactionError
	if errors.As(err, &te) {
		return te.Op, true
	}
	return "", false
}
