package application_test

import (
	"errors"
	"testing"

	"ebanx/api/internal/adapters/memory"
	"ebanx/api/internal/application"
	"ebanx/api/internal/domain"
)

func newService() *application.AccountService {
	return application.NewAccountService(memory.NewAccountRepository())
}

func mustDeposit(t *testing.T, s *application.AccountService, id string, amount int) {
	t.Helper()
	if _, err := s.Deposit(id, amount); err != nil {
		t.Fatalf("deposit %d into %s: %v", amount, id, err)
	}
}

func assertBalance(t *testing.T, s *application.AccountService, id string, want int) {
	t.Helper()
	got, err := s.GetBalance(id)
	if err != nil {
		t.Fatalf("balance of %s: %v", id, err)
	}
	if got != want {
		t.Fatalf("balance of %s = %d, want %d", id, got, want)
	}
}

func assertNotFound(t *testing.T, s *application.AccountService, id string) {
	t.Helper()
	if _, err := s.GetBalance(id); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("balance of %s: err = %v, want ErrAccountNotFound", id, err)
	}
}

func TestGetBalanceDoesNotChangeState(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	assertBalance(t, s, "100", 10)
	assertBalance(t, s, "100", 10)
	assertNotFound(t, s, "200")
	assertNotFound(t, s, "200")
}

func TestDepositCreatesAccount(t *testing.T) {
	s := newService()

	account, err := s.Deposit("100", 10)

	if err != nil {
		t.Fatal(err)
	}
	if account != (domain.Account{ID: "100", Balance: 10}) {
		t.Fatalf("got %+v", account)
	}
	assertBalance(t, s, "100", 10)
}

func TestDepositIntoExistingAccount(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	account, err := s.Deposit("100", 10)

	if err != nil {
		t.Fatal(err)
	}
	if account.Balance != 20 {
		t.Fatalf("balance = %d, want 20", account.Balance)
	}
	assertBalance(t, s, "100", 20)
}

func TestWithdrawFromExistingAccount(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 20)

	account, err := s.Withdraw("100", 5)

	if err != nil {
		t.Fatal(err)
	}
	if account.Balance != 15 {
		t.Fatalf("balance = %d, want 15", account.Balance)
	}
	assertBalance(t, s, "100", 15)
}

func TestWithdrawFromNonExistingAccount(t *testing.T) {
	s := newService()

	_, err := s.Withdraw("200", 10)

	if !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("err = %v, want ErrAccountNotFound", err)
	}
	assertNotFound(t, s, "200")
}

func TestTransferBetweenAccounts(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 15)
	mustDeposit(t, s, "300", 5)

	origin, destination, err := s.Transfer("100", "300", 15)

	if err != nil {
		t.Fatal(err)
	}
	if origin.Balance != 0 || destination.Balance != 20 {
		t.Fatalf("origin = %+v, destination = %+v", origin, destination)
	}
	assertBalance(t, s, "100", 0)
	assertBalance(t, s, "300", 20)
}

func TestTransferCreatesDestination(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 15)

	_, destination, err := s.Transfer("100", "300", 15)

	if err != nil {
		t.Fatal(err)
	}
	if destination != (domain.Account{ID: "300", Balance: 15}) {
		t.Fatalf("got %+v", destination)
	}
	assertBalance(t, s, "300", 15)
}

func TestTransferFromNonExistingAccount(t *testing.T) {
	s := newService()

	_, _, err := s.Transfer("200", "300", 15)

	if !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("err = %v, want ErrAccountNotFound", err)
	}
	assertNotFound(t, s, "200")
	assertNotFound(t, s, "300")
}

func TestTransferToSameAccount(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 15)

	_, _, err := s.Transfer("100", "100", 10)

	if !errors.Is(err, domain.ErrSameAccount) {
		t.Fatalf("err = %v, want ErrSameAccount", err)
	}
	assertBalance(t, s, "100", 15)
}

func TestDepositWithInvalidAmount(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	if _, err := s.Deposit("100", 0); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("deposit into existing account: err = %v, want ErrInvalidAmount", err)
	}
	if _, err := s.Deposit("200", 0); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("deposit into new account: err = %v, want ErrInvalidAmount", err)
	}

	assertBalance(t, s, "100", 10)
	assertNotFound(t, s, "200")
}

func TestWithdrawWithInvalidAmount(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	_, err := s.Withdraw("100", 0)

	if !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("err = %v, want ErrInvalidAmount", err)
	}

	assertBalance(t, s, "100", 10)
}

func TestTransferWithInvalidAmount(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	_, _, err := s.Transfer("100", "300", 0)

	if !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("err = %v, want ErrInvalidAmount", err)
	}

	assertBalance(t, s, "100", 10)
	assertNotFound(t, s, "300")
}

func TestDepositWithEmptyAccountID(t *testing.T) {
	s := newService()

	_, err := s.Deposit("", 10)

	if !errors.Is(err, domain.ErrInvalidAccountID) {
		t.Fatalf("err = %v, want ErrInvalidAccountID", err)
	}
	assertNotFound(t, s, "")
}

func TestWithdrawWithEmptyAccountID(t *testing.T) {
	s := newService()

	_, err := s.Withdraw("", 10)

	if !errors.Is(err, domain.ErrInvalidAccountID) {
		t.Fatalf("err = %v, want ErrInvalidAccountID", err)
	}
}

func TestTransferWithEmptyAccountID(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	if _, _, err := s.Transfer("", "100", 5); !errors.Is(err, domain.ErrInvalidAccountID) {
		t.Fatalf("empty origin: err = %v, want ErrInvalidAccountID", err)
	}
	if _, _, err := s.Transfer("100", "", 5); !errors.Is(err, domain.ErrInvalidAccountID) {
		t.Fatalf("empty destination: err = %v, want ErrInvalidAccountID", err)
	}

	assertBalance(t, s, "100", 10)
	assertNotFound(t, s, "")
}

func TestWithdrawWithInsufficientFunds(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)

	_, err := s.Withdraw("100", 11)

	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("err = %v, want ErrInsufficientFunds", err)
	}
	assertBalance(t, s, "100", 10)
}

func TestTransferWithInsufficientFunds(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)
	mustDeposit(t, s, "300", 5)

	if _, _, err := s.Transfer("100", "300", 11); !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("transfer to existing account: err = %v, want ErrInsufficientFunds", err)
	}
	if _, _, err := s.Transfer("100", "400", 11); !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("transfer to new account: err = %v, want ErrInsufficientFunds", err)
	}

	assertBalance(t, s, "100", 10)
	assertBalance(t, s, "300", 5)
	assertNotFound(t, s, "400")
}

func TestResetRemovesAllAccounts(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 10)
	mustDeposit(t, s, "300", 10)

	s.Reset()

	assertNotFound(t, s, "100")
	assertNotFound(t, s, "300")
}
