package db

import (
	"context"
	"errors"
	"testing"
)

func TestInTx(t *testing.T) {
	if InTx(context.Background()) {
		t.Fatal("InTx on a plain context must be false")
	}

	if !InTx(MarkInTx(context.Background())) {
		t.Fatal("InTx after MarkInTx must be true")
	}
}

func TestAfterCommit(t *testing.T) {
	t.Run("runs immediately outside a transaction", func(t *testing.T) {
		called := 0

		err := AfterCommit(context.Background(), func(context.Context) error {
			called++
			return nil
		})

		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if called != 1 {
			t.Fatalf("called = %d, want 1", called)
		}
	})

	t.Run("propagates error outside a transaction", func(t *testing.T) {
		boom := errors.New("boom")

		err := AfterCommit(context.Background(), func(context.Context) error { return boom })
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want boom", err)
		}
	})

	t.Run("defers until Run inside a transaction", func(t *testing.T) {
		ctx, hooks := WithHooks(context.Background())

		called := 0
		err := AfterCommit(ctx, func(context.Context) error {
			called++

			return nil
		})
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if called != 0 {
			t.Fatalf("called = %d before Run, want 0", called)
		}

		if err := hooks.Run(ctx); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if called != 1 {
			t.Fatalf("called = %d after Run, want 1", called)
		}
	})

	t.Run("Run joins hook errors", func(t *testing.T) {
		first := errors.New("first")
		second := errors.New("second")

		ctx, hooks := WithHooks(context.Background())
		_ = AfterCommit(ctx, func(context.Context) error { return first })
		_ = AfterCommit(ctx, func(context.Context) error { return second })

		err := hooks.Run(ctx)
		if !errors.Is(err, first) || !errors.Is(err, second) {
			t.Fatalf("err = %v, want both hook errors", err)
		}
	})
}
