package postgres

import (
	"context"
	"errors"
	"fmt"

	"drunk-order/pkg/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Unit of Work поверх pgx-пула.
type UoW struct {
	pool   *pgxpool.Pool
	policy db.RetryPolicy
}

type Option func(*UoW)

// Задаёт политику повторов при сериализационных ошибках.
func WithRetryPolicy(p db.RetryPolicy) Option {
	return func(u *UoW) { u.policy = p }
}

func NewUoW(pool *pgxpool.Pool, opts ...Option) *UoW {
	u := &UoW{
		pool:   pool,
		policy: db.DefaultRetryPolicy(),
	}

	for _, opt := range opts {
		opt(u)
	}

	return u
}

var _ db.UnitOfWork = (*UoW)(nil)

// Do выполняет fn в транзакции с настройками по умолчанию.
func (u *UoW) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return u.DoWith(ctx, pgx.TxOptions{}, fn)
}

// DoWith выполняет fn в транзакции с заданными опциями (изоляция, read-only).
// Если транзакция уже открыта — переиспользует её, а не открывает вторую.
func (u *UoW) DoWith(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	if db.InTx(ctx) {
		return fn(ctx)
	}

	return db.Retry(ctx, u.policy, IsRetryable, func(ctx context.Context) error {
		return u.runOnce(ctx, opts, fn)
	})
}

func (u *UoW) runOnce(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	tx, err := u.pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("uow: begin: %w", err)
	}

	// Хуки и транзакция живут в контексте: репозитории и AfterCommit
	// находят их сами, без дополнительных параметров.
	fnCtx, hooks := db.WithHooks(WithTx(ctx, tx))

	if err := fn(fnCtx); err != nil {
		// Отмена клиентом не должна мешать откату.
		if rbErr := tx.Rollback(context.WithoutCancel(ctx)); rbErr != nil &&
			!errors.Is(rbErr, pgx.ErrTxClosed) {
			return errors.Join(err, fmt.Errorf("uow: rollback: %w", rbErr))
		}

		return err
	}

	if err := tx.Commit(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("uow: commit: %w", err)
	}

	return hooks.Run(context.WithoutCancel(ctx))
}
