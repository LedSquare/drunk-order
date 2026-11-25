package verifycode

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"drunk-order/internal/domains/identity/usecases/ports/providers/verifycode"
	"drunk-order/pkg/cache"
)

var _ verifycode.Verifier = (*LogAdapter)(nil)

type LogAdapter struct {
	codeLimiter CodeLimiter
	logger      *slog.Logger
	cache       cache.Cache[string, string]
}

func NewLogAdapter() *LogAdapter {
	c, err := cache.NewInMemory[string, string](slog.Default())
	if err != nil {
		panic(fmt.Errorf("new log addapter: %w", err))
	}

	cInt, err := cache.NewInMemory[string, int](slog.Default())
	if err != nil {
		panic(fmt.Errorf("new log addapter: %w", err))
	}

	cl := NewInMemoryLimiter(3, 15*time.Minute, cInt)

	return &LogAdapter{
		logger:      slog.Default(),
		cache:       c,
		codeLimiter: cl,
	}
}

func (a *LogAdapter) Generate() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		panic(fmt.Errorf("%w: %w", ErrGenerate, err))
	}
	return fmt.Sprintf("%06d", n)
}

func (a *LogAdapter) Verify(code string, subject string) error {
	ctx := context.Background()

	if !a.codeLimiter.Try(subject + "_verify") {
		return errors.New("max verify attempts")
	}

	source, ok := a.cache.Get(ctx, SubjectKey+subject)
	if !ok {
		return errors.New("code not found")
	}

	if code != source {
		return errors.New("code is invalid")
	}

	return nil
}

func (a *LogAdapter) Send(code string, subject string) error {
	ctx := context.Background()

	if !a.codeLimiter.Try(subject + "_send") {
		return errors.New("max send attempts")
	}
	if !a.cache.Set(ctx, SubjectKey+subject, code, CodeTTL) {
		return errors.New("error - code cache set")
	}

	a.logger.Info("code verify sended", "code:", code, "subject:", subject)
	return nil
}
