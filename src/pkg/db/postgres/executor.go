package postgres

import (
	"context"

	"drunk-order/pkg/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Executor — общий минимум методов у пула и транзакции.
// Репозиторий не принимает его параметром, а получает через Resolve(ctx, pool).
type Executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

var (
	_ Executor = (*pgxpool.Pool)(nil)
	_ Executor = pgx.Tx(nil)
)

type executorKey struct{}

// WithTx кладёт транзакцию в контекст и помечает контекст как «в транзакции».
// Вызывается UoW; прикладному коду это не нужно.
func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return db.MarkInTx(context.WithValue(ctx, executorKey{}, tx))
}

// Resolve отдаёт транзакцию из контекста, если она там есть, иначе fallback.
// Репозиторий вызывает его первой строкой — отдельный метод «...Tx» не нужен.
func Resolve(ctx context.Context, fallback Executor) Executor {
	if tx, ok := ctx.Value(executorKey{}).(Executor); ok {
		return tx
	}

	return fallback
}
