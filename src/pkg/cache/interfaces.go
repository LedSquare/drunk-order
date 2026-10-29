package cache

import (
	"context"
	"time"
)

type Cache[K comparable, V any] interface {
	Set(ctx context.Context, key K, value V, ttl time.Duration) bool
	Get(ctx context.Context, key K) (V, bool)
	Has(ctx context.Context, key K) bool
	Delete(ctx context.Context, key K) bool
	Keys(context.Context) map[K]V
	Flush()
	Close()
}

type Loader[K comparable, V any] interface {
	Cache[K, V]
	// GetOrLoad возвращает значение или сохраняет его через замыкание
	GetOrLoad(ctx context.Context, key K, ttl time.Duration, loader func(context.Context) (V, error)) (V, error)
}
