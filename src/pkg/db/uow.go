package db

import (
	"context"
	"errors"
)

// UnitOfWork выполняет fn в транзакции: новой или уже открытой.
// Реализации живут в пакетах драйверов (pkg/db/postgres).
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// Hook — действие, выполняемое после успешного коммита транзакции.
type Hook func(ctx context.Context) error

type txKey struct{}

// MarkInTx помечает контекст как «мы внутри транзакции».
// Вызывается реализациями UnitOfWork, а не прикладным кодом.
func MarkInTx(ctx context.Context) context.Context {
	return context.WithValue(ctx, txKey{}, true)
}

// InTx сообщает, выполняется ли код внутри транзакции.
func InTx(ctx context.Context) bool {
	_, ok := ctx.Value(txKey{}).(bool)
	return ok
}

type hooksKey struct{}

// Hooks — очередь after-commit хуков, привязанная к транзакции.
// Не потокобезопасна: предполагается один сценарий на транзакцию.
type Hooks struct {
	fns []Hook
}

func (h *Hooks) Add(fn Hook) {
	h.fns = append(h.fns, fn)
}

// Run выполняет накопленные хуки и объединяет их ошибки.
func (h *Hooks) Run(ctx context.Context) error {
	var errs []error
	for _, fn := range h.fns {
		if err := fn(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// WithHooks создаёт в контексте очередь хуков.
// Вызывается реализациями UnitOfWork перед выполнением fn.
func WithHooks(ctx context.Context) (context.Context, *Hooks) {
	h := &Hooks{}

	return context.WithValue(ctx, hooksKey{}, h), h
}

// AfterCommit регистрирует хук, который выполнится после успешного коммита.
// Вне транзакции хук выполняется сразу.
func AfterCommit(ctx context.Context, fn Hook) error {
	if h, ok := ctx.Value(hooksKey{}).(*Hooks); ok {
		h.Add(fn)

		return nil
	}

	return fn(ctx)
}
