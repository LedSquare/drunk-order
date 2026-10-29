package logger

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
	closers []io.Closer
}

type (
	OutputType string
	Format     string
)

const (
	OutputStdout  OutputType = "stdout"
	OutputStderr  OutputType = "stderr"
	OutputFile    OutputType = "file"
	OutputDiscard OutputType = "discard"

	FormatText Format = "text"
	FormatJSON Format = "json"

	FileOutputPath = "storage/logs/"
)

func NewLogger(cfg config) (*Logger, error) {
	dh, cs, err := NewDualHandler(cfg)
	if err != nil {
		return nil, fmt.Errorf("logger: %w", err)
	}

	l := slog.New(dh)
	return &Logger{Logger: l, closers: cs}, nil
}

func (l *Logger) Close() error {
	errs := make([]error, 0, 2)
	for _, c := range l.closers {
		if c != nil {
			if err := c.Close(); err != nil && errors.Is(err, os.ErrClosed) {
				errs = append(errs, err)
			}
		}
	}

	return errors.Join(errs...)
}

// Добавить контекст
func WithLogCtx(ctx context.Context, lc LogCtx) context.Context {
	return context.WithValue(ctx, ctxKey{}, lc)
}

// Основной способ получить текущий контекст.
func CurrentLogCtx(ctx context.Context) (LogCtx, bool) {
	lc, ok := ctx.Value(ctxKey{}).(LogCtx)
	return lc, ok
}

func LogCtxOrDefault(ctx context.Context) LogCtx {
	if lc, ok := CurrentLogCtx(ctx); ok {
		return lc
	}

	return &BaseCtx{}
}
