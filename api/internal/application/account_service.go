package application

import (
	"sync"

	"ebanx/api/internal/domain"
)

type AccountService struct {
	mu   sync.Mutex
	repo AccountRepository
}

func NewAccountService(repo AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.repo.Reset()
}

func (s *AccountService) GetBalance(accountID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	account, found := s.repo.Find(accountID)
	if !found {
		return 0, domain.ErrAccountNotFound
	}
	return account.Balance, nil
}

func (s *AccountService) Deposit(destinationID string, amount int) (domain.Account, error) {
	if err := domain.ValidateAccountID(destinationID); err != nil {
		return domain.Account{}, err
	}
	if err := domain.ValidateAmount(amount); err != nil {
		return domain.Account{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	destination := s.findOrCreate(destinationID)
	destination.Deposit(amount)
	s.repo.Save(destination)
	return destination, nil
}

func (s *AccountService) Withdraw(originID string, amount int) (domain.Account, error) {
	if err := domain.ValidateAccountID(originID); err != nil {
		return domain.Account{}, err
	}
	if err := domain.ValidateAmount(amount); err != nil {
		return domain.Account{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	origin, found := s.repo.Find(originID)
	if !found {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err := origin.Withdraw(amount); err != nil {
		return domain.Account{}, err
	}
	s.repo.Save(origin)
	return origin, nil
}

func (s *AccountService) Transfer(originID, destinationID string, amount int) (origin, destination domain.Account, err error) {
	if err := domain.ValidateAccountID(originID); err != nil {
		return domain.Account{}, domain.Account{}, err
	}
	if err := domain.ValidateAccountID(destinationID); err != nil {
		return domain.Account{}, domain.Account{}, err
	}
	if originID == destinationID {
		return domain.Account{}, domain.Account{}, domain.ErrSameAccount
	}
	if err := domain.ValidateAmount(amount); err != nil {
		return domain.Account{}, domain.Account{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	origin, found := s.repo.Find(originID)
	if !found {
		return domain.Account{}, domain.Account{}, domain.ErrAccountNotFound
	}
	if err := origin.Withdraw(amount); err != nil {
		return domain.Account{}, domain.Account{}, err
	}
	s.repo.Save(origin)

	destination = s.findOrCreate(destinationID)
	destination.Deposit(amount)
	s.repo.Save(destination)
	return origin, destination, nil
}

func (s *AccountService) findOrCreate(id string) domain.Account {
	if account, found := s.repo.Find(id); found {
		return account
	}
	return domain.NewAccount(id)
}
