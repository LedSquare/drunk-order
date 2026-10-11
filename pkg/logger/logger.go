package logger

import (
	"context"
	"drunk-order/config"
	"log/slog"
)

type Config struct {
	appCfg       config.AppConfig
	Level        slog.Level
	Format       Format
	AddSource    bool
	Channel      OutputType
	ErrorChannel OutputType
}

type ErrLogCreation struct {
	error
}

type OutputType string
type Format string

const (
	OutputStdout  OutputType = "stdout"
	OutputStderr  OutputType = "stderr"
	OutputFile    OutputType = "file"
	OutputDiscard OutputType = "discard"

	FormatText Format = "text"
	FormatJSON Format = "json"

	FileOutputPath = "storage/logs/"
)

func NewLogger() (slog.Logger, ErrLogCreation) {

}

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
