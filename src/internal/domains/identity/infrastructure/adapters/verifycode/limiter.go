package verifycode

import (
	"context"
	"time"

	"drunk-order/pkg/cache"
)

var _ CodeLimiter = (*InMemoryLimiter)(nil)

const (
	LimitAttemptsKey = "limit_code_attempts:"
	LimitTTLKey      = "limit_code_ttl:"
)

type InMemoryLimiter struct {
	limit int
	ttl   time.Duration
	cache cache.Cache[string, int]
}

func NewInMemoryLimiter(l int, ttl time.Duration, c cache.Cache[string, int]) *InMemoryLimiter {
	return &InMemoryLimiter{
		limit: l,
		ttl:   ttl,
		cache: c,
	}
}

func (l *InMemoryLimiter) Try(key string) bool {
	ctx := context.Background()
	attmpsKey := LimitAttemptsKey + key
	windowKey := LimitTTLKey + key

	now := time.Now()
	window, ok := l.cache.Get(ctx, windowKey)
	if !ok || now.Unix() >= int64(window) {
		l.cache.Set(ctx, attmpsKey, 0, l.ttl)
		window = int(now.Add(l.ttl).Unix())
		l.cache.Set(ctx, windowKey, window, time.Duration(l.ttl+(2*time.Minute)))
	}

	limit, ok := l.cache.Get(ctx, attmpsKey)
	if !ok {
		limit = 0
	}
	if limit >= l.limit {
		return false
	}

	l.cache.Set(ctx, attmpsKey, limit+1, l.ttl)
	return true
}

func (l *InMemoryLimiter) FlushByKey(key string) {
	ctx := context.Background()

	attmpsKey := LimitAttemptsKey + key
	windowKey := LimitTTLKey + key
	l.cache.Delete(ctx, attmpsKey)
	l.cache.Delete(ctx, windowKey)
}
