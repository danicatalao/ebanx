package domain_test

import (
	"errors"
	"testing"

	"ebanx/api/internal/domain"
)

func TestValidateAccountID(t *testing.T) {
	if err := domain.ValidateAccountID("100"); err != nil {
		t.Errorf("ValidateAccountID(\"100\") = %v, want nil", err)
	}
	if err := domain.ValidateAccountID(""); !errors.Is(err, domain.ErrInvalidAccountID) {
		t.Errorf("ValidateAccountID(\"\") = %v, want %v", err, domain.ErrInvalidAccountID)
	}
}

func TestValidateAmount(t *testing.T) {
	tests := []struct {
		amount int
		want   error
	}{
		{amount: 1, want: nil},
		{amount: 100, want: nil},
		{amount: 0, want: domain.ErrInvalidAmount},
		{amount: -1, want: domain.ErrInvalidAmount},
	}

	for _, tt := range tests {
		if err := domain.ValidateAmount(tt.amount); !errors.Is(err, tt.want) {
			t.Errorf("ValidateAmount(%d) = %v, want %v", tt.amount, err, tt.want)
		}
	}
}

func TestWithdraw(t *testing.T) {
	tests := []struct {
		name        string
		amount      int
		wantErr     error
		wantBalance int
	}{
		{name: "entire balance", amount: 15, wantErr: nil, wantBalance: 0},
		{name: "more than balance", amount: 16, wantErr: domain.ErrInsufficientFunds, wantBalance: 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := domain.Account{ID: "100", Balance: 15}

			err := account.Withdraw(tt.amount)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if account.Balance != tt.wantBalance {
				t.Fatalf("balance = %d, want %d", account.Balance, tt.wantBalance)
			}
		})
	}
}
