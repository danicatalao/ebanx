package application

import "ebanx/api/internal/domain"

type AccountRepository interface {
	Find(id string) (domain.Account, bool)
	Save(account domain.Account)
}

type AccountStore interface {
	Atomic(fn func(repo AccountRepository) error) error
	Reset()
}
