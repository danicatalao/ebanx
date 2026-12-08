package application

import "ebanx/api/internal/domain"

type AccountService struct {
	store AccountStore
}

func NewAccountService(store AccountStore) *AccountService {
	return &AccountService{store: store}
}

func (s *AccountService) Reset() {
	s.store.Reset()
}

func (s *AccountService) GetBalance(accountID string) (int, error) {
	var balance int
	err := s.store.Atomic(func(repo AccountRepository) error {
		account, found := repo.Find(accountID)
		if !found {
			return domain.ErrAccountNotFound
		}
		balance = account.Balance
		return nil
	})
	return balance, err
}

func (s *AccountService) Deposit(destinationID string, amount int) (domain.Account, error) {
	var destination domain.Account
	err := s.store.Atomic(func(repo AccountRepository) error {
		destination = findOrCreate(repo, destinationID)
		destination.Deposit(amount)
		repo.Save(destination)
		return nil
	})
	return destination, err
}

func (s *AccountService) Withdraw(originID string, amount int) (domain.Account, error) {
	var origin domain.Account
	err := s.store.Atomic(func(repo AccountRepository) error {
		var found bool
		origin, found = repo.Find(originID)
		if !found {
			return domain.ErrAccountNotFound
		}
		origin.Withdraw(amount)
		repo.Save(origin)
		return nil
	})
	return origin, err
}

func (s *AccountService) Transfer(originID, destinationID string, amount int) (origin, destination domain.Account, err error) {
	err = s.store.Atomic(func(repo AccountRepository) error {
		var found bool
		origin, found = repo.Find(originID)
		if !found {
			return domain.ErrAccountNotFound
		}
		origin.Withdraw(amount)
		repo.Save(origin)

		destination = findOrCreate(repo, destinationID)
		destination.Deposit(amount)
		repo.Save(destination)
		return nil
	})
	return origin, destination, err
}

func findOrCreate(repo AccountRepository, id string) domain.Account {
	if account, found := repo.Find(id); found {
		return account
	}
	return domain.NewAccount(id)
}
