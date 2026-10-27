package db

import (
	"context"
	"math/rand/v2"
	"time"
)

// RetryPolicy описывает повторные попытки выполнения операции.
type RetryPolicy struct {
	// Attempts — общее число попыток, включая первую.
	// Значение <= 1 означает «без повторов».
	Attempts int
	// BaseDelay — задержка перед второй попыткой, далее удваивается.
	BaseDelay time.Duration
	// MaxDelay — потолок задержки.
	MaxDelay time.Duration
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		Attempts:  1,
		BaseDelay: 10 * time.Millisecond,
		MaxDelay:  200 * time.Millisecond,
	}
}

// Retry выполняет fn, повторяя попытку пока isRetryable считает ошибку
// временной и попытки не исчерпаны. Возвращается последняя ошибка fn.
func Retry(
	ctx context.Context,
	policy RetryPolicy,
	isRetryable func(error) bool,
	fn func(ctx context.Context) error,
) error {
	attempts := max(policy.Attempts, 1)
	delay := policy.BaseDelay

	for attempt := 1; ; attempt++ {
		err := fn(ctx)
		if err == nil || attempt == attempts || !isRetryable(err) {
			return err
		}

		if !sleep(ctx, jitter(delay)) {
			// Контекст отменён — дальше повторять бессмысленно.
			return err
		}

		delay = min(delay*2, policy.MaxDelay)
	}
}

// jitter добавляет к задержке случайные 0..50%, чтобы повторы
// не приходили на сервер синхронной волной.
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}

	return d + rand.N(d/2+1)
}

// sleep ждёт d или отмену контекста. Возвращает false при отмене.
func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
