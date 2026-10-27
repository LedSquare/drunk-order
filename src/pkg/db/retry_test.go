package db

import (
	"context"
	"errors"
	"testing"
)

func TestRetry(t *testing.T) {
	boom := errors.New("boom")
	always := func(error) bool { return true }

	t.Run("repeats until success", func(t *testing.T) {
		calls := 0

		err := Retry(context.Background(), RetryPolicy{Attempts: 3}, always, func(context.Context) error {
			calls++
			if calls < 3 {
				return boom
			}

			return nil
		})

		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if calls != 3 {
			t.Fatalf("calls = %d, want 3", calls)
		}
	})

	t.Run("stops on non-retryable error", func(t *testing.T) {
		calls := 0

		err := Retry(context.Background(), RetryPolicy{Attempts: 5}, func(error) bool { return false },
			func(context.Context) error {
				calls++
				return boom
			})

		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want boom", err)
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})

	t.Run("exhausts attempts", func(t *testing.T) {
		calls := 0

		err := Retry(context.Background(), RetryPolicy{Attempts: 4}, always, func(context.Context) error {
			calls++
			return boom
		})

		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want boom", err)
		}
		if calls != 4 {
			t.Fatalf("calls = %d, want 4", calls)
		}
	})

	t.Run("gives up when context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		calls := 0
		err := Retry(ctx, RetryPolicy{Attempts: 3, BaseDelay: 50}, always, func(context.Context) error {
			calls++
			return boom
		})

		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want boom", err)
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})

	t.Run("zero Attempts means single try", func(t *testing.T) {
		calls := 0

		_ = Retry(context.Background(), RetryPolicy{}, always, func(context.Context) error {
			calls++
			return boom
		})

		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})
}

func TestJitter(t *testing.T) {
	if got := jitter(0); got != 0 {
		t.Fatalf("jitter(0) = %v, want 0", got)
	}

	const base = 100
	for range 100 {
		got := jitter(base)
		if got < base || got > base+base/2 {
			t.Fatalf("jitter(%d) = %v, want within [%d, %d]", base, got, base, base+base/2)
		}
	}
}
