package application

import "ebanx/api/internal/domain"

type AccountRepository interface {
	Find(id string) (domain.Account, bool)
	Save(account domain.Account)
	Reset()
}
