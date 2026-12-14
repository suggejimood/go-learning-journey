package errs

import "errors"

var (
	ErrInsufficientFunds = errors.New("yetersiz bakiye")
	ErrInvalidAmount     = errors.New("geçersiz tutar")
	ErrAccountNotFound   = errors.New("hesap bulunamadı")
	ErrAccountFrozen     = errors.New("hesap dondurulmuş")
)
