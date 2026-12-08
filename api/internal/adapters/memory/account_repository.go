package memory

import "ebanx/api/internal/domain"

type AccountRepository struct {
	accounts map[string]domain.Account
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{accounts: make(map[string]domain.Account)}
}

func (r *AccountRepository) Find(id string) (domain.Account, bool) {
	account, found := r.accounts[id]
	return account, found
}

func (r *AccountRepository) Save(account domain.Account) {
	r.accounts[account.ID] = account
}

func (r *AccountRepository) Reset() {
	r.accounts = make(map[string]domain.Account)
}
