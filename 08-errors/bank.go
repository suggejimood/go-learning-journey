package errs

import "fmt"

type Account struct {
	ID      string
	Balance float64
	Frozen  bool
}

type Bank struct {
	accounts map[string]*Account
}

func NewBank() *Bank {
	return &Bank{accounts: make(map[string]*Account)}
}

func (b *Bank) account(op, id string, amount float64) (*Account, error) {
	acc, ok := b.accounts[id]
	if !ok {
		return nil, &TransactionError{Op: op, AccountID: id, Amount: amount, Err: ErrAccountNotFound}
	}

	if acc.Frozen {
		return nil, &TransactionError{Op: op, AccountID: id, Amount: amount, Err: ErrAccountFrozen}
	}

	return acc, nil
}

func (b *Bank) OpenAccount(id string, initial float64) error {
	if _, exists := b.accounts[id]; exists {
		return fmt.Errorf("hesap zaten var: %s", id)
	}

	if initial < 0 {
		return &TransactionError{Op: "hesap açma", AccountID: id, Amount: initial, Err: ErrInvalidAmount}
	}

	b.accounts[id] = &Account{ID: id, Balance: initial}
	return nil
}

func (b *Bank) Balance(id string) (float64, error) {
	acc, ok := b.accounts[id]
	if !ok {
		return 0, &TransactionError{Op: "bakiye sorgulama", AccountID: id, Err: ErrAccountNotFound}
	}
	return acc.Balance, nil
}

func (b *Bank) Deposit(id string, amount float64) error {
	acc, err := b.account("para yatırma", id, amount)
	if err != nil {
		return err
	}

	if amount <= 0 {
		return &TransactionError{Op: "para yatırma", AccountID: id, Amount: amount, Err: ErrInvalidAmount}
	}

	acc.Balance += amount
	return nil
}

func (b *Bank) Withdraw(id string, amount float64) error {
	acc, err := b.account("para çekme", id, amount)
	if err != nil {
		return err
	}

	newBalance, err := Withdraw(id, acc.Balance, amount)
	if err != nil {
		return err
	}

	acc.Balance = newBalance
	return nil
}

func (b *Bank) Transfer(from, to string, amount float64) (err error) {
	defer func() {
		if err != nil {
			err = &TransactionError{Op: "transfer", AccountID: from, Amount: amount, Err: err}
		}
	}()

	if err = b.Withdraw(from, amount); err != nil {
		return err
	}

	if err = b.Deposit(to, amount); err != nil {
		b.accounts[from].Balance += amount
		return err
	}

	return nil
}

func (b *Bank) Freeze(id string) error {
	acc, ok := b.accounts[id]
	if !ok {
		return &TransactionError{Op: "dondurma", AccountID: id, Err: ErrAccountNotFound}
	}

	acc.Frozen = true
	return nil
}
