package errs

import (
	"errors"
	"slices"
	"testing"
)

func TestWithdraw(t *testing.T) {
	tests := []struct {
		balance, amount float64
		want            float64
		wantErr         error
	}{
		{100, 30, 70, nil},
		{100, 500, 100, ErrInsufficientFunds},
		{100, -5, 100, ErrInvalidAmount},
	}

	for _, tt := range tests {
		got, err := Withdraw("TR1", tt.balance, tt.amount)
		if got != tt.want || !errors.Is(err, tt.wantErr) {
			t.Errorf("Withdraw(%v, %v) = %v, %v", tt.balance, tt.amount, got, err)
		}
	}

	_, err := Withdraw("TR1", 10, 20)
	if !IsInsufficient(err) {
		t.Error("IsInsufficient true dönmeli")
	}
	if op, ok := TransactionOp(err); !ok || op != "para çekme" {
		t.Errorf("TransactionOp = %q, %v", op, ok)
	}
}

func TestValidateTransfer(t *testing.T) {
	err := ValidateTransfer("", "", 0)
	if !errors.Is(err, ErrAccountNotFound) || !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("Join edilmiş hata iki sentinel'i de içermeli: %v", err)
	}
	if err := ValidateTransfer("A", "B", 5); err != nil {
		t.Errorf("geçerli transferde hata olmamalı: %v", err)
	}
}

func TestDeferAndRecover(t *testing.T) {
	if got := DeferOrder(); !slices.Equal(got, []string{"defer 3", "defer 2", "defer 1"}) {
		t.Errorf("DeferOrder = %v", got)
	}
	if err := LoadConfig("app.env"); err != nil {
		t.Errorf("LoadConfig(app.env) = %v", err)
	}
	if err := LoadConfig("app.json"); err == nil {
		t.Error("desteklenmeyen uzantıda hata bekleniyordu")
	}
	if _, err := SafeDivide(1, 0); err == nil {
		t.Error("SafeDivide(1, 0) panic'i hataya çevirmeli")
	}
}

func TestBankTransfer(t *testing.T) {
	b := NewBank()
	_ = b.OpenAccount("A", 100)
	_ = b.OpenAccount("B", 50)

	if err := b.Transfer("A", "B", 30); err != nil {
		t.Fatalf("Transfer: %v", err)
	}

	err := b.Transfer("A", "B", 500)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("err = %v, want ErrInsufficientFunds", err)
	}

	_ = b.Freeze("B")
	err = b.Transfer("A", "B", 10)
	balance, _ := b.Balance("A")
	if !errors.Is(err, ErrAccountFrozen) || balance != 70 {
		t.Errorf("err = %v, A bakiyesi = %v (70'e geri yüklenmeli)", err, balance)
	}
}

func TestRetry(t *testing.T) {
	calls := 0
	err := Retry(3, func() error {
		calls++
		if calls < 3 {
			return &TempError{Msg: "geçici"}
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Errorf("err = %v, calls = %d", err, calls)
	}

	calls = 0
	_ = Retry(3, func() error { calls++; return errors.New("kalıcı") })
	if calls != 1 {
		t.Errorf("kalıcı hatada tekrar denenmemeli, calls = %d", calls)
	}
}
