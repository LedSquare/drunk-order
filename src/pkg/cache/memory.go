package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

var ErrCacheTypeMismatch = errors.New("cache: type mismatch")

const (
	deleteBatchSize = 128
	expiredKeysSize = 2048
)

type entry[V any] struct {
	value     V
	expiresAt time.Time
}

type InMemory[K comparable, V any] struct {
	data        map[K]entry[V]
	expiredKeys chan K
	rwmu        sync.RWMutex
	done        chan struct{}
	closed      atomic.Bool
	logger      *slog.Logger
}

func NewInMemory[K comparable, V any](l *slog.Logger) (*InMemory[K, V], error) {
	c := &InMemory[K, V]{
		data:        make(map[K]entry[V]),
		expiredKeys: make(chan K, expiredKeysSize),
		done:        make(chan struct{}),
		logger:      l,
	}

	go c.cleaner()

	return c, nil
}

func (c *InMemory[K, V]) Get(ctx context.Context, key K) (V, bool) {
	var zero V
	c.rwmu.RLock()
	defer c.rwmu.RUnlock()

	v, ok := c.data[key]
	if !ok {
		return zero, false
	}

	now := time.Now()
	if !v.expiresAt.IsZero() && now.After(v.expiresAt) {
		select {
		case c.expiredKeys <- key:
		default:
		}
		return zero, false
	}

	return v.value, true
}

func (c *InMemory[K, V]) Keys(ctx context.Context) map[K]entry[V] {
	return c.data
}

func GetTyped[T any](ctx context.Context, c Cache[string, any], key string) (T, bool, error) {
	var zero T

	raw, ok := c.Get(ctx, key)
	if !ok {
		return zero, false, nil // промах — не ошибка
	}

	v, ok := raw.(T)
	if !ok {
		return zero, false, fmt.Errorf("%w: key=%q, want=%T, got=%T",
			ErrCacheTypeMismatch, key, zero, raw)
	}

	return v, true, nil
}

func (c *InMemory[K, V]) Set(ctx context.Context, key K, value V, ttl time.Duration) bool {
	c.rwmu.Lock()
	defer c.rwmu.Unlock()

	if ttl <= 0 {
		slog.Warn("in memory cache error", "err", "ttl is lower than 0")
		return false
	}
	c.data[key] = entry[V]{value: value, expiresAt: time.Now().Add(ttl)}
	return true
}

func (c *InMemory[K, V]) Has(ctx context.Context, key K) bool {
	_, ok := c.Get(ctx, key)
	return ok
}

func (c *InMemory[K, V]) Delete(ctx context.Context, key K) bool {
	c.rwmu.Lock()
	defer c.rwmu.Unlock()

	delete(c.data, key)
	return true
}

func (c *InMemory[K, V]) Flush() {
	c.rwmu.Lock()
	defer c.rwmu.Unlock()
	c.data = make(map[K]entry[V])
}

func (c *InMemory[K, V]) Close() {
	if c.closed.CompareAndSwap(false, true) {
		close(c.done)
	}
}

func (c *InMemory[K, V]) cleaner() {
	batch := make([]K, 0, deleteBatchSize)
	for {
		select {
		case <-c.done:
			return
		case key := <-c.expiredKeys:
			batch = append(batch[:0], key)
		drain:
			for len(batch) < deleteBatchSize {
				select {
				case key := <-c.expiredKeys:
					batch = append(batch, key)
				default:
					break drain
				}
			}
			c.deleteBatch(batch)
		}
	}
}

func (c *InMemory[K, V]) deleteBatch(batch []K) {
	c.rwmu.Lock()
	defer c.rwmu.Unlock()

	for _, k := range batch {
		delete(c.data, k)
	}
}
