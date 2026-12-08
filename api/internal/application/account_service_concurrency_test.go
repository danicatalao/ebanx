package application_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"ebanx/api/internal/domain"
)

func runConcurrently(n int, fn func(i int)) {
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			fn(i)
		}()
	}
	close(start)
	wg.Wait()
}

func TestConcurrentDepositsAreNotLost(t *testing.T) {
	s := newService()

	runConcurrently(1000, func(int) {
		if _, err := s.Deposit("100", 1); err != nil {
			t.Error(err)
		}
	})

	assertBalance(t, s, "100", 1000)
}

func TestConcurrentWithdrawalsNeverOverdraw(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 500)
	var succeeded, rejected atomic.Int64

	runConcurrently(1000, func(int) {
		_, err := s.Withdraw("100", 1)
		switch {
		case err == nil:
			succeeded.Add(1)
		case errors.Is(err, domain.ErrInsufficientFunds):
			rejected.Add(1)
		default:
			t.Error(err)
		}
	})

	if succeeded.Load() != 500 || rejected.Load() != 500 {
		t.Fatalf("succeeded = %d, rejected = %d, want 500 and 500", succeeded.Load(), rejected.Load())
	}
	assertBalance(t, s, "100", 0)
}

func TestConcurrentTransfersPreserveTotal(t *testing.T) {
	s := newService()
	mustDeposit(t, s, "100", 1000)
	mustDeposit(t, s, "300", 1000)

	runConcurrently(1000, func(i int) {
		origin, destination := "100", "300"
		if i%2 == 0 {
			origin, destination = destination, origin
		}
		if _, _, err := s.Transfer(origin, destination, 1); err != nil {
			t.Error(err)
		}
	})

	assertBalance(t, s, "100", 1000)
	assertBalance(t, s, "300", 1000)
}
