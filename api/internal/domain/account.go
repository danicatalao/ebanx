package domain

import "errors"

var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInvalidAccountID  = errors.New("account id must not be empty")
	ErrInvalidAmount     = errors.New("amount must be greater than zero")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrSameAccount       = errors.New("origin and destination must be different")
)

type Account struct {
	ID      string
	Balance int
}

func NewAccount(id string) Account {
	return Account{ID: id}
}

func ValidateAccountID(id string) error {
	if id == "" {
		return ErrInvalidAccountID
	}
	return nil
}

func ValidateAmount(amount int) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

func (a *Account) Deposit(amount int) {
	a.Balance += amount
}

func (a *Account) Withdraw(amount int) error {
	if amount > a.Balance {
		return ErrInsufficientFunds
	}
	a.Balance -= amount
	return nil
}
