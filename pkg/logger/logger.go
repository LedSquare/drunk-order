package logger

import "context"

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
