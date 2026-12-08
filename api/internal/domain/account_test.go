package domain_test

import (
	"errors"
	"testing"

	"ebanx/api/internal/domain"
)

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
