package memory

import (
	"sync"

	"ebanx/api/internal/application"
	"ebanx/api/internal/domain"
)

type AccountStore struct {
	mu       sync.Mutex
	accounts map[string]domain.Account
}

func NewAccountStore() *AccountStore {
	return &AccountStore{accounts: make(map[string]domain.Account)}
}

func (s *AccountStore) Atomic(fn func(repo application.AccountRepository) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := &transaction{committed: s.accounts, staged: make(map[string]domain.Account)}
	if err := fn(tx); err != nil {
		return err
	}
	for id, account := range tx.staged {
		s.accounts[id] = account
	}
	return nil
}

func (s *AccountStore) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accounts = make(map[string]domain.Account)
}

type transaction struct {
	committed map[string]domain.Account
	staged    map[string]domain.Account
}

func (t *transaction) Find(id string) (domain.Account, bool) {
	if account, ok := t.staged[id]; ok {
		return account, true
	}
	account, ok := t.committed[id]
	return account, ok
}

func (t *transaction) Save(account domain.Account) {
	t.staged[account.ID] = account
}
