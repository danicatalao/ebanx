package domain

import "errors"

var ErrAccountNotFound = errors.New("account not found")

type Account struct {
	ID      string
	Balance int
}

func NewAccount(id string) Account {
	return Account{ID: id}
}

func (a *Account) Deposit(amount int) {
	a.Balance += amount
}

func (a *Account) Withdraw(amount int) {
	a.Balance -= amount
}
